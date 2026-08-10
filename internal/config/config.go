package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
	"github.com/spf13/viper"
)

const (
	Version              = "0.1.0"
	AppName              = "ctrl"
	defaultDataDirectory = ".ctrl-agent"
)

type MCPType string

const (
	MCPStdio MCPType = "stdio"
	MCPSse   MCPType = "sse"
)

type MCPServer struct {
	Command string            `json:"command"`
	Env     []string          `json:"env"`
	Args    []string          `json:"args"`
	Type    MCPType           `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

type AgentName string

const (
	AgentCoder      AgentName = "coder"
	AgentSummarizer AgentName = "summarizer"
	AgentTask       AgentName = "task"
	AgentTitle      AgentName = "title"
)

type Agent struct {
	Model           models.ModelID `json:"model"`
	MaxTokens       int64          `json:"maxTokens"`
	ReasoningEffort string         `json:"reasoningEffort"`
}

type Provider struct {
	APIKey             string `json:"apiKey"`
	Disabled           bool   `json:"disabled"`
	BaseURL            string `json:"baseURL,omitempty"`            // custom base URL
	DisableStreamUsage bool   `json:"disableStreamUsage,omitempty"` // set true for servers that don't support stream_options (Hermes, LM Studio, Ollama, etc.)
}

type Data struct {
	Directory string `json:"directory,omitempty"`
}

type LSPConfig struct {
	Disabled bool     `json:"disabled"`
	Command  string   `json:"command"`
	Args     []string `json:"args"`
	Options  any      `json:"options"`
}

type ShellConfig struct {
	Path string   `json:"path,omitempty"`
	Args []string `json:"args,omitempty"`
}

type Config struct {
	Data         Data                              `json:"data"`
	WorkingDir   string                            `json:"wd,omitempty"`
	MCPServers   map[string]MCPServer              `json:"mcpServers,omitempty"`
	Providers    map[models.ModelProvider]Provider `json:"providers,omitempty"`
	LSP          map[string]LSPConfig              `json:"lsp,omitempty"`
	Agents       map[AgentName]Agent               `json:"agents,omitempty"`
	Debug        bool                              `json:"debug,omitempty"`
	DebugLSP     bool                              `json:"debugLSP,omitempty"`
	ContextPaths []string                          `json:"contextPaths,omitempty"`
	Shell        ShellConfig                       `json:"shell,omitempty"`
	AutoCompact  bool                              `json:"autoCompact,omitempty"`
	Theme        string                            `json:"theme,omitempty"`
}

var defaultContextPaths = []string{
	".github/copilot-instructions.md",
	".cursorrules",
	".cursor/rules/",
	"CLAUDE.md",
	"CLAUDE.local.md",
	"ctrl-agent.md",
	"ctrl-agent.local.md",
}

const MaxTokensFallbackDefault = 4096

var cfg *Config

func Load(workingDir string, debug bool) (*Config, error) {
	if cfg != nil {
		return cfg, nil
	}

	cfg = &Config{
		WorkingDir: workingDir,
		MCPServers: make(map[string]MCPServer),
		Providers:  make(map[models.ModelProvider]Provider),
		LSP:        make(map[string]LSPConfig),
	}

	viper.SetConfigName(fmt.Sprintf(".%s", AppName))
	viper.SetConfigType("json")
	viper.AddConfigPath("$HOME")
	viper.AddConfigPath(fmt.Sprintf("$XDG_CONFIG_HOME/%s", AppName))
	viper.AddConfigPath(fmt.Sprintf("$HOME/.config/%s", AppName))
	viper.SetEnvPrefix(strings.ToUpper(AppName))
	viper.AutomaticEnv()

	viper.SetDefault("data.directory", defaultDataDirectory)
	viper.SetDefault("contextPaths", defaultContextPaths)
	viper.SetDefault("autoCompact", true)

	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		if runtime.GOOS == "windows" {
			shellPath = "cmd.exe"
		} else {
			shellPath = "/bin/bash"
		}
	}
	viper.SetDefault("shell.path", shellPath)
	if runtime.GOOS == "windows" {
		viper.SetDefault("shell.args", []string{"/c"})
	} else {
		viper.SetDefault("shell.args", []string{"-l"})
	}

	if debug {
		viper.SetDefault("debug", true)
	}

	// Read global config (ignore not found)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return cfg, fmt.Errorf("failed to read config: %w", err)
		}
	}

	// Merge local config
	local := viper.New()
	local.SetConfigName(fmt.Sprintf(".%s", AppName))
	local.SetConfigType("json")
	local.AddConfigPath(workingDir)
	if err := local.ReadInConfig(); err == nil {
		viper.MergeConfigMap(local.AllSettings())
	}

	setProviderDefaults()

	if err := viper.Unmarshal(cfg); err != nil {
		return cfg, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	applyDefaults()

	if cfg.Agents == nil {
		cfg.Agents = make(map[AgentName]Agent)
	}
	// Title agent always gets small token limit
	cfg.Agents[AgentTitle] = Agent{
		Model:     cfg.Agents[AgentTitle].Model,
		MaxTokens: 80,
	}

	return cfg, nil
}

func setProviderDefaults() {
	if apiKey := os.Getenv("OPENCODEZEN_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.opencodezen.apiKey", apiKey)
		viper.SetDefault("agents.coder.model", string(models.OpenCodeZenBigPickle))
		viper.SetDefault("agents.summarizer.model", string(models.OpenCodeZenBigPickle))
		viper.SetDefault("agents.task.model", string(models.OpenCodeZenBigPickle))
		viper.SetDefault("agents.title.model", string(models.OpenCodeZenBigPickle))
		return
	}
	if apiKey := os.Getenv("ANTHROPIC_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.anthropic.apiKey", apiKey)
		viper.SetDefault("agents.coder.model", string(models.Claude4Sonnet))
		viper.SetDefault("agents.summarizer.model", string(models.Claude4Sonnet))
		viper.SetDefault("agents.task.model", string(models.Claude4Sonnet))
		viper.SetDefault("agents.title.model", string(models.Claude4Sonnet))
		return
	}
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.openai.apiKey", apiKey)
		viper.SetDefault("agents.coder.model", string(models.GPT41))
		viper.SetDefault("agents.summarizer.model", string(models.GPT41))
		viper.SetDefault("agents.task.model", string(models.GPT41Mini))
		viper.SetDefault("agents.title.model", string(models.GPT41Mini))
		return
	}
	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.gemini.apiKey", apiKey)
		viper.SetDefault("agents.coder.model", string(models.Gemini25))
		viper.SetDefault("agents.summarizer.model", string(models.Gemini25))
		viper.SetDefault("agents.task.model", string(models.Gemini25Flash))
		viper.SetDefault("agents.title.model", string(models.Gemini25Flash))
		return
	}
	if apiKey := os.Getenv("OPENROUTER_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.openrouter.apiKey", apiKey)
		viper.SetDefault("agents.coder.model", string(models.OpenRouterClaude37Sonnet))
		viper.SetDefault("agents.summarizer.model", string(models.OpenRouterClaude37Sonnet))
		viper.SetDefault("agents.task.model", string(models.OpenRouterClaude37Sonnet))
		viper.SetDefault("agents.title.model", string(models.OpenRouterClaude35Haiku))
		return
	}
	if apiKey := os.Getenv("NINEROUTER_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.9router.apiKey", apiKey)
		viper.SetDefault("agents.coder.model", string(models.NineRouterClaude4Sonnet))
		viper.SetDefault("agents.summarizer.model", string(models.NineRouterClaude4Sonnet))
		viper.SetDefault("agents.task.model", string(models.NineRouterClaude35Sonnet))
		viper.SetDefault("agents.title.model", string(models.NineRouterClaude35Sonnet))
		return
	}
	if apiKey := os.Getenv("NVIDIA_NIM_API_KEY"); apiKey != "" {
		viper.SetDefault("providers.nim.apiKey", apiKey)
		viper.SetDefault("providers.nim.baseURL", "https://integrate.api.nvidia.com/v1")
		// No preset model — user picks during setup or sets manually in config
		return
	}
}

func applyDefaults() {
	for k, v := range cfg.MCPServers {
		if v.Type == "" {
			v.Type = MCPStdio
			cfg.MCPServers[k] = v
		}
	}
}

func Get() *Config {
	return cfg
}

// Reset clears the in-memory config singleton so Load() can be called again.
// Used by the setup wizard to reload after persisting new credentials.
func Reset() {
	cfg = nil
}

func WorkingDirectory() string {
	if cfg == nil {
		panic("config not loaded")
	}
	return cfg.WorkingDir
}

func UpdateAgentModel(agentName AgentName, modelID models.ModelID) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}

	model, ok := models.SupportedModels[modelID]
	if !ok {
		return fmt.Errorf("model %s not supported", modelID)
	}

	maxTokens := model.DefaultMaxTokens
	if maxTokens == 0 {
		maxTokens = MaxTokensFallbackDefault
	}

	cfg.Agents[agentName] = Agent{
		Model:     modelID,
		MaxTokens: maxTokens,
	}

	return updateCfgFile(func(c *Config) {
		if c.Agents == nil {
			c.Agents = make(map[AgentName]Agent)
		}
		c.Agents[agentName] = cfg.Agents[agentName]
	})
}

func updateCfgFile(update func(c *Config)) error {
	configFile := viper.ConfigFileUsed()
	var raw []byte
	if configFile == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		configFile = filepath.Join(home, fmt.Sprintf(".%s.json", AppName))
		raw = []byte(`{}`)
	} else {
		var err error
		raw, err = os.ReadFile(configFile)
		if err != nil {
			return err
		}
	}

	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return err
	}
	update(&c)

	out, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configFile, out, 0o644)
}

// UpdateTheme updates the active theme name in config and persists it.
// Returns an error if the requested theme is not registered.
func UpdateTheme(themeName string) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	cfg.Theme = themeName
	return updateCfgFile(func(c *Config) {
		c.Theme = themeName
	})
}

// SetProviderAPIKey saves a provider API key to the global config file
// and updates the in-memory config.
func SetProviderAPIKey(providerName models.ModelProvider, apiKey string) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	if cfg.Providers == nil {
		cfg.Providers = make(map[models.ModelProvider]Provider)
	}
	cfg.Providers[providerName] = Provider{APIKey: apiKey}

	return updateCfgFile(func(c *Config) {
		if c.Providers == nil {
			c.Providers = make(map[models.ModelProvider]Provider)
		}
		c.Providers[providerName] = Provider{APIKey: apiKey}
	})
}

// SetDefaultModels sets all four agents to use the given model and persists
// the selection. This is called by the setup wizard after provider selection.
func SetDefaultModels(providerName models.ModelProvider, coderModelID models.ModelID) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}

	// Pick sensible defaults for the helper agents based on provider
	type agentDefaults struct {
		coder      models.ModelID
		summarizer models.ModelID
		task       models.ModelID
		title      models.ModelID
	}

	// Fall back: use coder model for everything, the title agent cap is already
	// enforced in Load() via the MaxTokens override.
	defaults := agentDefaults{
		coder:      coderModelID,
		summarizer: coderModelID,
		task:       coderModelID,
		title:      coderModelID,
	}

	// For providers where we know a cheaper/faster model for helper agents, use it.
	switch providerName {
	case models.ProviderAnthropic:
		defaults.task = models.Claude35Haiku
		defaults.title = models.Claude35Haiku
	case models.ProviderOpenAI:
		defaults.task = models.GPT41Mini
		defaults.title = models.GPT41Mini
	case models.Provider9Router:
		defaults.task = models.NineRouterClaude35Sonnet
		defaults.title = models.NineRouterClaude35Sonnet
	case models.ProviderOpenRouter:
		defaults.task = models.OpenRouterClaude35Haiku
		defaults.title = models.OpenRouterClaude35Haiku
	case models.ProviderOpenCodeZen:
		defaults.task = models.OpenCodeZenMiniMaxM25Free
		defaults.title = models.OpenCodeZenMiniMaxM25Free
	}

	if cfg.Agents == nil {
		cfg.Agents = make(map[AgentName]Agent)
	}
	cfg.Agents[AgentCoder] = Agent{Model: defaults.coder}
	cfg.Agents[AgentSummarizer] = Agent{Model: defaults.summarizer}
	cfg.Agents[AgentTask] = Agent{Model: defaults.task}
	cfg.Agents[AgentTitle] = Agent{Model: defaults.title, MaxTokens: 80}

	return updateCfgFile(func(c *Config) {
		if c.Agents == nil {
			c.Agents = make(map[AgentName]Agent)
		}
		c.Agents[AgentCoder] = cfg.Agents[AgentCoder]
		c.Agents[AgentSummarizer] = cfg.Agents[AgentSummarizer]
		c.Agents[AgentTask] = cfg.Agents[AgentTask]
		c.Agents[AgentTitle] = cfg.Agents[AgentTitle]
	})
}

// Tries to load Github token from all possible locations

// SetCustomProvider saves a provider config with a dynamically chosen model ID.
// For standard providers (Anthropic, OpenAI, etc.) that don't need a custom
// baseURL, pass an empty string for baseURL and the provider's own routing will
// be used. For truly custom providers (Custom Base URL, localhost), pass the
// full base URL.
// disableStreamUsage is auto-detected for local URLs.
func SetCustomProvider(providerName models.ModelProvider, baseURL, apiKey, modelID string) error {
	if cfg == nil {
		return fmt.Errorf("config not loaded")
	}
	if cfg.Providers == nil {
		cfg.Providers = make(map[models.ModelProvider]Provider)
	}

	// Auto-detect: local servers get DisableStreamUsage=true by default.
	disableStreamUsage := baseURL != "" && isLocalURL(baseURL)

	// For standard providers we only need to store the API key, not the base URL
	// (the provider package already knows the correct endpoint).
	existing := cfg.Providers[providerName]
	providerCfg := Provider{
		APIKey:             apiKey,
		DisableStreamUsage: disableStreamUsage,
	}
	// Only persist baseURL if it's truly custom (not the provider's own default).
	if baseURL != "" {
		providerCfg.BaseURL = baseURL
	} else {
		// Preserve any existing base URL setting
		providerCfg.BaseURL = existing.BaseURL
	}

	cfg.Providers[providerName] = providerCfg

	mid := models.ModelID(modelID)
	// If the model ID doesn't already have a provider prefix, add it so
	// splitDynamicModelID in the agent can resolve it correctly.
	if !hasProviderPrefix(mid) {
		mid = models.ModelID(string(providerName) + "." + modelID)
	}

	if cfg.Agents == nil {
		cfg.Agents = make(map[AgentName]Agent)
	}
	cfg.Agents[AgentCoder] = Agent{Model: mid}
	cfg.Agents[AgentSummarizer] = Agent{Model: mid}
	cfg.Agents[AgentTask] = Agent{Model: mid}
	cfg.Agents[AgentTitle] = Agent{Model: mid, MaxTokens: 80}

	return updateCfgFile(func(c *Config) {
		if c.Providers == nil {
			c.Providers = make(map[models.ModelProvider]Provider)
		}
		c.Providers[providerName] = cfg.Providers[providerName]
		if c.Agents == nil {
			c.Agents = make(map[AgentName]Agent)
		}
		c.Agents[AgentCoder] = cfg.Agents[AgentCoder]
		c.Agents[AgentSummarizer] = cfg.Agents[AgentSummarizer]
		c.Agents[AgentTask] = cfg.Agents[AgentTask]
		c.Agents[AgentTitle] = cfg.Agents[AgentTitle]
	})
}

// hasProviderPrefix returns true if the model ID already starts with a known
// provider prefix (e.g. "anthropic.", "openai.", "openrouter.", etc.).
func hasProviderPrefix(id models.ModelID) bool {
	s := string(id)
	knownPrefixes := []string{
		"anthropic.", "openai.", "gemini.", "groq.", "openrouter.",
		"9router.", "custom.", "xai.", "copilot.", "bedrock.", "azure.",
		"vertexai.", "local.", "mock.", "nim.", "ollama.", "opencodezen.",
	}
	for _, p := range knownPrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// ProviderDisablesStreamUsage returns true when the given provider has
// disableStreamUsage set — used by the OpenAI client to skip stream_options.
func ProviderDisablesStreamUsage(providerName models.ModelProvider) bool {
	if cfg == nil {
		return false
	}
	if p, ok := cfg.Providers[providerName]; ok {
		return p.DisableStreamUsage
	}
	// Auto-detect for custom providers with a local base URL
	if p, ok := cfg.Providers[providerName]; ok && p.BaseURL != "" {
		return isLocalURL(p.BaseURL)
	}
	return false
}

// isLocalURL returns true when the URL points to a local server.
func isLocalURL(u string) bool {
	localHints := []string{"localhost", "127.0.0.1", "0.0.0.0", "::1"}
	lower := strings.ToLower(u)
	for _, h := range localHints {
		if strings.Contains(lower, h) {
			return true
		}
	}
	return false
}
