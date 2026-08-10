package setup

import (
	"os"

	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
)

// IsConfigured returns true if at least one provider is already configured.
func IsConfigured() bool {
	envKeys := []string{
		"OPENCODEZEN_API_KEY",
		"ANTHROPIC_API_KEY",
		"OPENAI_API_KEY",
		"GEMINI_API_KEY",
		"OPENROUTER_API_KEY",
		"GROQ_API_KEY",
		"XAI_API_KEY",
		"GITHUB_TOKEN",
		"NVIDIA_NIM_API_KEY",
	}
	for _, key := range envKeys {
		if v := os.Getenv(key); v != "" {
			return true
		}
	}

	cfg := config.Get()
	if cfg == nil {
		return false
	}
	for _, p := range cfg.Providers {
		if p.APIKey != "" && !p.Disabled {
			return true
		}
	}
	if len(cfg.Agents) > 0 {
		if a, ok := cfg.Agents[config.AgentCoder]; ok && a.Model != "" {
			return true
		}
	}
	return false
}

// ProviderOption represents one provider choice in the setup wizard.
type ProviderOption struct {
	Label           string
	Provider        models.ModelProvider
	EnvVar          string
	IsFree          bool
	Description     string
	SetupURL        string
	DefaultBaseURL  string // pre-filled base URL (empty for standard providers)
	NeedsBaseURL    bool   // true → wizard shows base URL input step
	FetchModels     bool   // true → wizard fetches /models and lets user pick
	AllowEmptyKey   bool   // true → API key is optional (e.g. Ollama local)
}

// Providers returns the ordered provider list for the setup wizard.
// All providers use FetchModels=true — model lists are fetched live from the API.
func Providers() []ProviderOption {
	return []ProviderOption{
		{
			Label:          "OpenCode Zen",
			Provider:       models.ProviderOpenCodeZen,
			EnvVar:         "OPENCODEZEN_API_KEY",
			IsFree:         true,
			Description:    "Free models (Big Pickle, MiniMax, Ring, Nemotron) — sign in at opencode.ai/auth",
			SetupURL:       "https://opencode.ai/auth",
			DefaultBaseURL: models.OpenCodeZenBaseURL,
			FetchModels:    true,
		},
		{
			Label:       "GitHub Copilot",
			Provider:    models.ProviderCopilot,
			EnvVar:      "GITHUB_TOKEN",
			IsFree:      true,
			Description: "Use your existing GitHub Copilot subscription — no extra cost",
			SetupURL:    "https://github.com/settings/tokens",
			// Copilot uses its own auth flow, no model fetch needed
			FetchModels: false,
		},
		{
			Label:          "Ollama (local)",
			Provider:       models.ProviderOllama,
			EnvVar:         "",
			IsFree:         true,
			Description:    "Run models locally — no API key needed, no internet required",
			SetupURL:       "https://ollama.com/download",
			DefaultBaseURL: "http://localhost:11434/v1",
			NeedsBaseURL:   false,
			FetchModels:    true,
			AllowEmptyKey:  true,
		},
		{
			Label:          "Custom Base URL",
			Provider:       models.ProviderCustom,
			EnvVar:         "",
			IsFree:         false,
			Description:    "Any OpenAI-compatible API — LM Studio, Ollama, vLLM, Hermes, JCode, localhost…",
			SetupURL:       "",
			NeedsBaseURL:   true,
			FetchModels:    true,
		},
		{
			Label:          "Anthropic",
			Provider:       models.ProviderAnthropic,
			EnvVar:         "ANTHROPIC_API_KEY",
			IsFree:         false,
			Description:    "Claude models — best-in-class for coding tasks",
			SetupURL:       "https://console.anthropic.com/settings/keys",
			DefaultBaseURL: "https://api.anthropic.com",
			FetchModels:    true,
		},
		{
			Label:          "OpenAI",
			Provider:       models.ProviderOpenAI,
			EnvVar:         "OPENAI_API_KEY",
			IsFree:         false,
			Description:    "GPT-4.1, o4-mini and more — fetched live from OpenAI",
			SetupURL:       "https://platform.openai.com/api-keys",
			DefaultBaseURL: "https://api.openai.com/v1",
			FetchModels:    true,
		},
		{
			Label:          "Google Gemini",
			Provider:       models.ProviderGemini,
			EnvVar:         "GEMINI_API_KEY",
			IsFree:         false,
			Description:    "Gemini models with large context windows",
			SetupURL:       "https://aistudio.google.com/apikey",
			DefaultBaseURL: "https://generativelanguage.googleapis.com/v1beta/openai",
			FetchModels:    true,
		},
		{
			Label:          "OpenRouter",
			Provider:       models.ProviderOpenRouter,
			EnvVar:         "OPENROUTER_API_KEY",
			IsFree:         false,
			Description:    "Access 200+ models through one API key",
			SetupURL:       "https://openrouter.ai/keys",
			DefaultBaseURL: "https://openrouter.ai/api/v1",
			FetchModels:    true,
		},
		{
			Label:          "Groq",
			Provider:       models.ProviderGROQ,
			EnvVar:         "GROQ_API_KEY",
			IsFree:         false,
			Description:    "Fastest inference, free tier available",
			SetupURL:       "https://console.groq.com/keys",
			DefaultBaseURL: "https://api.groq.com/openai/v1",
			FetchModels:    true,
		},
		{
			Label:          "NVIDIA NIM",
			Provider:       models.ProviderNIM,
			EnvVar:         "NVIDIA_NIM_API_KEY",
			IsFree:         false,
			Description:    "NVIDIA-hosted models — Llama, Mistral, DeepSeek and more (free credits on sign-up)",
			SetupURL:       "https://build.nvidia.com/nim",
			DefaultBaseURL: "https://integrate.api.nvidia.com/v1",
			FetchModels:    true,
		},
		{
			Label:          "xAI (Grok)",
			Provider:       models.ProviderXAI,
			EnvVar:         "XAI_API_KEY",
			IsFree:         false,
			Description:    "Grok models from xAI",
			SetupURL:       "https://console.x.ai/",
			DefaultBaseURL: "https://api.x.ai/v1",
			FetchModels:    true,
		},
	}
}
