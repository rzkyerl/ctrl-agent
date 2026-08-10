package setup

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
)

// FetchedModel is one entry from GET {baseURL}/models
type FetchedModel struct {
	ID      string `json:"id"`
	OwnedBy string `json:"owned_by"`
}

// sanitizeURL strips non-printable / control characters that can sneak in
// from terminal input on Windows (e.g. leading \x00 null bytes).
func sanitizeURL(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r != '\x00' && !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// normalizeBaseURL cleans and validates the base URL:
//   - strips control chars / null bytes
//   - trims trailing slash
//   - ensures scheme is http:// or https://
//   - validates it can be parsed as a URL
func normalizeBaseURL(raw string) (string, error) {
	clean := sanitizeURL(raw)
	if clean == "" {
		return "", fmt.Errorf("base URL is empty")
	}

	// Add https:// if no scheme given
	if !strings.HasPrefix(clean, "http://") && !strings.HasPrefix(clean, "https://") {
		clean = "https://" + clean
	}

	// Validate URL structure
	u, err := url.ParseRequestURI(clean)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid URL: missing host")
	}

	return strings.TrimRight(clean, "/"), nil
}

// FetchModels calls the provider's models endpoint using the given API key.
// For Anthropic it uses the native Anthropic API; for all others it uses the
// OpenAI-compatible GET /models endpoint.
// Supports http:// for localhost and any OpenAI-compatible endpoint.
func FetchModels(baseURL, apiKey string) ([]FetchedModel, error) {
	return FetchModelsForProvider(models.ProviderCustom, baseURL, apiKey)
}

// FetchModelsForProvider fetches models from the appropriate endpoint for the
// given provider. Anthropic and Gemini have non-standard /models responses.
func FetchModelsForProvider(provider models.ModelProvider, baseURL, apiKey string) ([]FetchedModel, error) {
	switch provider {
	case models.ProviderAnthropic:
		return fetchAnthropicModels(apiKey)
	default:
		return fetchOpenAICompatibleModels(baseURL, apiKey)
	}
}

// fetchOpenAICompatibleModels calls GET {baseURL}/models (OpenAI-compatible).
func fetchOpenAICompatibleModels(baseURL, apiKey string) ([]FetchedModel, error) {
	normalized, err := normalizeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}

	endpoint := normalized + "/models"

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("invalid API key (HTTP %d)", resp.StatusCode)
	case http.StatusNotFound:
		return nil, fmt.Errorf("endpoint not found — check base URL (HTTP 404)")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response: HTTP %d", resp.StatusCode)
	}

	// OpenAI-compatible: {"object":"list","data":[{"id":"...","owned_by":"..."},...]}
	var body struct {
		Data []FetchedModel `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	if len(body.Data) == 0 {
		return nil, fmt.Errorf("no models returned from %s", endpoint)
	}
	return body.Data, nil
}

// fetchAnthropicModels calls the Anthropic-native GET /v1/models endpoint.
// Response format: {"data":[{"id":"claude-...","display_name":"...","type":"model"},...]}
func fetchAnthropicModels(apiKey string) ([]FetchedModel, error) {
	req, err := http.NewRequest("GET", "https://api.anthropic.com/v1/models", nil)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connection failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("invalid API key (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response: HTTP %d", resp.StatusCode)
	}

	// Anthropic response: {"data":[{"id":"...","display_name":"...","type":"model"},...]}
	var body struct {
		Data []struct {
			ID          string `json:"id"`
			DisplayName string `json:"display_name"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	if len(body.Data) == 0 {
		return nil, fmt.Errorf("no models returned from Anthropic API")
	}

	result := make([]FetchedModel, len(body.Data))
	for i, m := range body.Data {
		name := m.DisplayName
		if name == "" {
			name = m.ID
		}
		result[i] = FetchedModel{ID: m.ID, OwnedBy: name}
	}
	return result, nil
}
