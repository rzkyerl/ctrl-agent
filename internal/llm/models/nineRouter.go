package models

// 9router — OpenAI-compatible API that routes to multiple providers.
// Base URL: https://api.nineai.app/v1  (adjust if different)
const (
	Provider9Router  ModelProvider = "9router"
	ProviderCustom   ModelProvider = "custom"  // fully user-defined base URL
	ProviderNIM      ModelProvider = "nim"     // NVIDIA NIM — OpenAI-compatible
	ProviderOllama   ModelProvider = "ollama"  // Ollama local inference

	NineRouterClaude4Sonnet  ModelID = "9router.claude-sonnet-4-5"
	NineRouterClaude37Sonnet ModelID = "9router.claude-3.7-sonnet"
	NineRouterClaude35Sonnet ModelID = "9router.claude-3.5-sonnet"
	NineRouterGPT41          ModelID = "9router.gpt-4.1"
	NineRouterGPT4o          ModelID = "9router.gpt-4o"
	NineRouterGemini25Pro    ModelID = "9router.gemini-2.5-pro"
	NineRouterGemini25Flash  ModelID = "9router.gemini-2.5-flash"
	NineRouterDeepSeekR1     ModelID = "9router.deepseek-r1"
	NineRouterDeepSeekV3     ModelID = "9router.deepseek-v3"
)

var NineRouterModels = map[ModelID]Model{
	NineRouterClaude4Sonnet: {
		ID:               NineRouterClaude4Sonnet,
		Name:             "9router — Claude Sonnet 4.5",
		Provider:         Provider9Router,
		APIModel:         "claude-sonnet-4-5",
		CostPer1MIn:      3.0,
		CostPer1MOut:     15.0,
		ContextWindow:    200_000,
		DefaultMaxTokens: 16_000,
	},
	NineRouterClaude37Sonnet: {
		ID:               NineRouterClaude37Sonnet,
		Name:             "9router — Claude 3.7 Sonnet",
		Provider:         Provider9Router,
		APIModel:         "claude-3-7-sonnet-20250219",
		CostPer1MIn:      3.0,
		CostPer1MOut:     15.0,
		ContextWindow:    200_000,
		DefaultMaxTokens: 16_000,
		CanReason:        true,
	},
	NineRouterClaude35Sonnet: {
		ID:               NineRouterClaude35Sonnet,
		Name:             "9router — Claude 3.5 Sonnet",
		Provider:         Provider9Router,
		APIModel:         "claude-3-5-sonnet-20241022",
		CostPer1MIn:      3.0,
		CostPer1MOut:     15.0,
		ContextWindow:    200_000,
		DefaultMaxTokens: 8_096,
	},
	NineRouterGPT41: {
		ID:               NineRouterGPT41,
		Name:             "9router — GPT-4.1",
		Provider:         Provider9Router,
		APIModel:         "gpt-4.1",
		CostPer1MIn:      2.0,
		CostPer1MOut:     8.0,
		ContextWindow:    1_047_576,
		DefaultMaxTokens: 32_768,
	},
	NineRouterGPT4o: {
		ID:               NineRouterGPT4o,
		Name:             "9router — GPT-4o",
		Provider:         Provider9Router,
		APIModel:         "gpt-4o",
		CostPer1MIn:      2.5,
		CostPer1MOut:     10.0,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	NineRouterGemini25Pro: {
		ID:               NineRouterGemini25Pro,
		Name:             "9router — Gemini 2.5 Pro",
		Provider:         Provider9Router,
		APIModel:         "gemini-2.5-pro",
		CostPer1MIn:      1.25,
		CostPer1MOut:     10.0,
		ContextWindow:    1_048_576,
		DefaultMaxTokens: 65_536,
	},
	NineRouterGemini25Flash: {
		ID:               NineRouterGemini25Flash,
		Name:             "9router — Gemini 2.5 Flash",
		Provider:         Provider9Router,
		APIModel:         "gemini-2.5-flash",
		CostPer1MIn:      0.15,
		CostPer1MOut:     0.60,
		ContextWindow:    1_048_576,
		DefaultMaxTokens: 65_536,
	},
	NineRouterDeepSeekR1: {
		ID:               NineRouterDeepSeekR1,
		Name:             "9router — DeepSeek R1",
		Provider:         Provider9Router,
		APIModel:         "deepseek-r1",
		CostPer1MIn:      0.55,
		CostPer1MOut:     2.19,
		ContextWindow:    163_840,
		DefaultMaxTokens: 32_768,
		CanReason:        true,
	},
	NineRouterDeepSeekV3: {
		ID:               NineRouterDeepSeekV3,
		Name:             "9router — DeepSeek V3",
		Provider:         Provider9Router,
		APIModel:         "deepseek-v3",
		CostPer1MIn:      0.27,
		CostPer1MOut:     1.10,
		ContextWindow:    163_840,
		DefaultMaxTokens: 32_768,
	},
}

// DynamicModel builds a Model on-the-fly for a user-supplied model ID
// that is not in SupportedModels (e.g. fetched from /models endpoint).
// provider is the ModelProvider (9router or custom), apiModelID is the
// raw model ID to send in API requests.
func DynamicModel(provider ModelProvider, apiModelID string) Model {
	id := ModelID(string(provider) + "." + apiModelID)
	return Model{
		ID:               id,
		Name:             apiModelID,
		Provider:         provider,
		APIModel:         apiModelID,
		DefaultMaxTokens: 8192,
		ContextWindow:    128_000,
	}
}
