package models

const (
	ProviderOpenCodeZen ModelProvider = "opencodezen"

	// Free models
	OpenCodeZenBigPickle          ModelID = "opencodezen.big-pickle"
	OpenCodeZenMiniMaxM25Free     ModelID = "opencodezen.minimax-m2.5-free"
	OpenCodeZenRing26Free         ModelID = "opencodezen.ring-2.6-1t-free"
	OpenCodeZenNemotron3SuperFree ModelID = "opencodezen.nemotron-3-super-free"

	// Paid models
	OpenCodeZenMiniMaxM27    ModelID = "opencodezen.minimax-m2.7"
	OpenCodeZenMiniMaxM25    ModelID = "opencodezen.minimax-m2.5"
	OpenCodeZenGLM51         ModelID = "opencodezen.glm-5.1"
	OpenCodeZenKimiK25       ModelID = "opencodezen.kimi-k2.5"
	OpenCodeZenKimiK26       ModelID = "opencodezen.kimi-k2.6"
	OpenCodeZenQwen36Plus    ModelID = "opencodezen.qwen3.6-plus"
	OpenCodeZenQwen35Plus    ModelID = "opencodezen.qwen3.5-plus"
	OpenCodeZenGemini31Pro   ModelID = "opencodezen.gemini-3.1-pro"
	OpenCodeZenGemini3Flash  ModelID = "opencodezen.gemini-3-flash"
	OpenCodeZenClaudeSonnet4 ModelID = "opencodezen.claude-sonnet-4"
	OpenCodeZenClaudeHaiku45 ModelID = "opencodezen.claude-haiku-4.5"
)

// OpenCodeZenBaseURL is the OpenAI-compatible base URL for OpenCode Zen.
const OpenCodeZenBaseURL = "https://opencode.ai/zen/v1"

var OpenCodeZenModels = map[ModelID]Model{
	// ── Free models ──────────────────────────────────────────────────────────

	OpenCodeZenBigPickle: {
		ID:               OpenCodeZenBigPickle,
		Name:             "OpenCode Zen — Big Pickle (Free)",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "big-pickle",
		CostPer1MIn:      0,
		CostPer1MOut:     0,
		ContextWindow:    200_000,
		DefaultMaxTokens: 32_000,
		CanReason:        true,
	},
	OpenCodeZenMiniMaxM25Free: {
		ID:               OpenCodeZenMiniMaxM25Free,
		Name:             "OpenCode Zen — MiniMax M2.5 (Free)",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "minimax-m2.5-free",
		CostPer1MIn:      0,
		CostPer1MOut:     0,
		ContextWindow:    1_000_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenRing26Free: {
		ID:               OpenCodeZenRing26Free,
		Name:             "OpenCode Zen — Ring 2.6 1T (Free)",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "ring-2.6-1t-free",
		CostPer1MIn:      0,
		CostPer1MOut:     0,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenNemotron3SuperFree: {
		ID:               OpenCodeZenNemotron3SuperFree,
		Name:             "OpenCode Zen — Nemotron 3 Super (Free)",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "nemotron-3-super-free",
		CostPer1MIn:      0,
		CostPer1MOut:     0,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},

	// ── Paid models ──────────────────────────────────────────────────────────

	OpenCodeZenMiniMaxM27: {
		ID:               OpenCodeZenMiniMaxM27,
		Name:             "OpenCode Zen — MiniMax M2.7",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "minimax-m2.7",
		CostPer1MIn:      0.30,
		CostPer1MOut:     1.20,
		ContextWindow:    1_000_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenMiniMaxM25: {
		ID:               OpenCodeZenMiniMaxM25,
		Name:             "OpenCode Zen — MiniMax M2.5",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "minimax-m2.5",
		CostPer1MIn:      0.30,
		CostPer1MOut:     1.20,
		ContextWindow:    1_000_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenGLM51: {
		ID:               OpenCodeZenGLM51,
		Name:             "OpenCode Zen — GLM 5.1",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "glm-5.1",
		CostPer1MIn:      1.40,
		CostPer1MOut:     4.40,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenKimiK25: {
		ID:               OpenCodeZenKimiK25,
		Name:             "OpenCode Zen — Kimi K2.5",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "kimi-k2.5",
		CostPer1MIn:      0.60,
		CostPer1MOut:     3.00,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenKimiK26: {
		ID:               OpenCodeZenKimiK26,
		Name:             "OpenCode Zen — Kimi K2.6",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "kimi-k2.6",
		CostPer1MIn:      0.95,
		CostPer1MOut:     4.00,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenQwen36Plus: {
		ID:               OpenCodeZenQwen36Plus,
		Name:             "OpenCode Zen — Qwen 3.6 Plus",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "qwen3.6-plus",
		CostPer1MIn:      0.50,
		CostPer1MOut:     3.00,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenQwen35Plus: {
		ID:               OpenCodeZenQwen35Plus,
		Name:             "OpenCode Zen — Qwen 3.5 Plus",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "qwen3.5-plus",
		CostPer1MIn:      0.20,
		CostPer1MOut:     1.20,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenGemini31Pro: {
		ID:               OpenCodeZenGemini31Pro,
		Name:             "OpenCode Zen — Gemini 3.1 Pro",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "gemini-3.1-pro",
		CostPer1MIn:      2.00,
		CostPer1MOut:     12.00,
		ContextWindow:    1_048_576,
		DefaultMaxTokens: 65_536,
	},
	OpenCodeZenGemini3Flash: {
		ID:               OpenCodeZenGemini3Flash,
		Name:             "OpenCode Zen — Gemini 3 Flash",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "gemini-3-flash",
		CostPer1MIn:      0.50,
		CostPer1MOut:     3.00,
		ContextWindow:    1_048_576,
		DefaultMaxTokens: 65_536,
	},
	OpenCodeZenClaudeSonnet4: {
		ID:               OpenCodeZenClaudeSonnet4,
		Name:             "OpenCode Zen — Claude Sonnet 4",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "claude-sonnet-4",
		CostPer1MIn:      3.00,
		CostPer1MOut:     15.00,
		ContextWindow:    200_000,
		DefaultMaxTokens: 16_384,
	},
	OpenCodeZenClaudeHaiku45: {
		ID:               OpenCodeZenClaudeHaiku45,
		Name:             "OpenCode Zen — Claude Haiku 4.5",
		Provider:         ProviderOpenCodeZen,
		APIModel:         "claude-haiku-4.5",
		CostPer1MIn:      1.00,
		CostPer1MOut:     5.00,
		ContextWindow:    200_000,
		DefaultMaxTokens: 16_384,
	},
}
