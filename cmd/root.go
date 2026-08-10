package cmd

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/rzkyerl/ctrl-agent/internal/app"
	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/db"
	"github.com/rzkyerl/ctrl-agent/internal/llm/agent"
	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
	"github.com/rzkyerl/ctrl-agent/internal/setup"
	"github.com/rzkyerl/ctrl-agent/internal/tui"
	"github.com/rzkyerl/ctrl-agent/internal/tui/theme"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ctrl",
	Short: "ctrl-agent: personal AI coding agent for the terminal",
	RunE:  runRoot,
}

func runRoot(cmd *cobra.Command, args []string) error {
	if cmd.Flag("version").Changed {
		fmt.Println(config.Version)
		return nil
	}

	debug, _ := cmd.Flags().GetBool("debug")
	cwd, _ := cmd.Flags().GetString("cwd")
	prompt, _ := cmd.Flags().GetString("prompt")
	quiet, _ := cmd.Flags().GetBool("quiet")

	// ── Silence slog in interactive (TUI) mode ───────────────────────────────
	// slog's default handler writes to stderr, which bleeds into the terminal
	// before AltScreen activates. Redirect to discard for TUI sessions.
	// Debug mode keeps logging enabled so developers can inspect output.
	if prompt == "" && !debug {
		slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	}

	if cwd != "" {
		if err := os.Chdir(cwd); err != nil {
			return fmt.Errorf("failed to change directory: %w", err)
		}
	}
	if cwd == "" {
		c, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get cwd: %w", err)
		}
		cwd = c
	}

	if _, err := config.Load(cwd, debug); err != nil {
		return err
	}

	// ── First-run setup wizard ────────────────────────────────────────────────
	// Only runs when no provider is configured. Skipped in non-interactive mode
	// (--prompt flag) so scripts / CI are never blocked.
	if prompt == "" && !setup.IsConfigured() {
		ok, err := tui.RunSetupWizard()
		if err != nil || !ok {
			return fmt.Errorf("setup cancelled or failed: %w", err)
		}
		// Clear terminal so setup wizard output doesn't bleed into the chat TUI
		fmt.Print("\033[H\033[2J")
		// Reload config so the persisted keys take effect for this session
		config.Reset()
		if _, err := config.Load(cwd, debug); err != nil {
			return err
		}
	}

	conn, err := db.Connect()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ── Gateway health check ──────────────────────────────────────────────────
	// Probe the configured provider before launching the TUI so the user gets
	// a clear diagnostic instead of a cryptic streaming error mid-session.
	if prompt == "" {
		if diagErr := checkGateway(cwd); diagErr != nil {
			fmt.Fprintf(os.Stderr, "\n%s\n\n", diagErr.Error())
			fmt.Fprintln(os.Stderr, "Run `ctrl` again to re-run setup, or edit ~/.ctrl.json directly.")
			return fmt.Errorf("provider check failed")
		}
	}

	application, err := app.New(ctx, conn)
	if err != nil {
		return err
	}
	defer application.Shutdown()

	go func() {
		ctxT, cancelT := context.WithTimeout(ctx, 30*time.Second)
		defer cancelT()
		agent.GetMcpTools(ctxT, application.Permissions)
	}()

	if prompt != "" {
		return application.RunNonInteractive(ctx, prompt, quiet)
	}

	// Activate the persisted theme (if any) before launching the TUI so
	// the very first frame already uses the user's chosen palette.
	// Fall back to the built-in "ctrl" theme (black & pink) if nothing is set.
	themeName := "ctrl"
	if cfg := config.Get(); cfg != nil && cfg.Theme != "" {
		themeName = cfg.Theme
	}
	if err := theme.SetTheme(themeName); err != nil {
		// "ctrl" should always exist — log but don't fail
		fmt.Fprintf(os.Stderr, "warning: theme %q not found: %v\n", themeName, err)
	}

	return runInteractive(ctx, application)
}

func runInteractive(ctx context.Context, application *app.App) error {
	sess, err := application.Sessions.Create(ctx, "New Session")
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	application.Permissions.AutoApproveSession(sess.ID)

	return tui.RunChat(ctx, application, sess)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("version", "v", false, "Print version")
	rootCmd.Flags().BoolP("debug", "d", false, "Enable debug logging")
	rootCmd.Flags().StringP("cwd", "c", "", "Working directory")
	rootCmd.Flags().StringP("prompt", "p", "", "Single prompt (non-interactive)")
	rootCmd.Flags().BoolP("quiet", "q", false, "Suppress output in non-interactive mode")
}

// checkGateway performs a lightweight probe against the configured provider
// to catch bad API keys / unreachable endpoints before the TUI launches.
// Returns nil if the provider appears reachable and the key looks valid.
func checkGateway(_ string) error {
	cfg := config.Get()
	if cfg == nil {
		return nil
	}

	coderAgent, ok := cfg.Agents[config.AgentCoder]
	if !ok || coderAgent.Model == "" {
		return nil // no model configured yet — setup wizard handles this
	}

	// Determine provider + base URL
	m, knownModel := models.SupportedModels[coderAgent.Model]
	var providerName models.ModelProvider
	var baseURL string
	var apiKey string

	if knownModel {
		providerName = m.Provider
	} else {
		// Dynamic model (custom/unknown)
		providerName, _ = splitDynamicModelID(coderAgent.Model)
	}

	// Resolve API key
	if p, ok := cfg.Providers[providerName]; ok {
		apiKey = p.APIKey
		baseURL = p.BaseURL
	}
	if apiKey == "" {
		apiKey = providerEnvKeyGateway(providerName)
	}

	// Providers that use non-HTTP auth (Copilot OAuth, AWS SigV4, GCP ADC) —
	// skip HTTP probe, trust them to fail gracefully at runtime.
	// Ollama is also skipped — it's a local server and may not be running yet.
	skipProbe := map[models.ModelProvider]bool{
		models.ProviderCopilot:  true,
		models.ProviderBedrock:  true,
		models.ProviderVertexAI: true,
		models.ProviderGemini:   true, // uses its own SDK auth
		models.ProviderOllama:   true, // local server — not always running at startup
	}
	if skipProbe[providerName] {
		return nil
	}

	// Determine the models endpoint to probe
	if baseURL == "" {
		baseURL = defaultBaseURL(providerName)
	}
	if baseURL == "" {
		return nil // unknown provider, skip
	}

	modelsURL := strings.TrimRight(baseURL, "/") + "/models"
	req, err := http.NewRequestWithContext(
		context.Background(), "GET", modelsURL, nil,
	)
	if err != nil {
		return fmt.Errorf("⚠  provider check: invalid base URL %q: %w", baseURL, err)
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf(
			"⚠  Cannot reach %s (%s)\n   %w\n   Check your network or base URL in ~/.ctrl.json",
			providerName, modelsURL, err,
		)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf(
			"⚠  Invalid API key for provider %q (HTTP %d)\n   Run setup again or update ~/.ctrl.json",
			providerName, resp.StatusCode,
		)
	case http.StatusOK, http.StatusNoContent:
		return nil // all good
	default:
		// Non-fatal — provider returned something unexpected but reachable.
		// Let the session start; the first real request will surface the error.
		return nil
	}
}

// defaultBaseURL returns the well-known /v1 base URL for standard providers.
func defaultBaseURL(p models.ModelProvider) string {
	switch p {
	case models.ProviderOpenAI:
		return "https://api.openai.com/v1"
	case models.ProviderAnthropic:
		return "https://api.anthropic.com/v1"
	case models.ProviderOpenRouter:
		return "https://openrouter.ai/api/v1"
	case models.ProviderGROQ:
		return "https://api.groq.com/openai/v1"
	case models.ProviderXAI:
		return "https://api.x.ai/v1"
	case models.ProviderNIM:
		return "https://integrate.api.nvidia.com/v1"
	}
	return ""
}

// providerEnvKeyGateway mirrors agent.providerEnvKey for use in cmd package.
func providerEnvKeyGateway(p models.ModelProvider) string {
	envVars := map[models.ModelProvider]string{
		models.ProviderAnthropic:   "ANTHROPIC_API_KEY",
		models.ProviderOpenAI:      "OPENAI_API_KEY",
		models.ProviderGemini:      "GEMINI_API_KEY",
		models.ProviderOpenRouter:  "OPENROUTER_API_KEY",
		models.ProviderGROQ:        "GROQ_API_KEY",
		models.ProviderXAI:         "XAI_API_KEY",
		models.ProviderNIM:         "NVIDIA_NIM_API_KEY",
		models.ProviderOpenCodeZen: "OPENCODEZEN_API_KEY",
	}
	if e, ok := envVars[p]; ok {
		return os.Getenv(e)
	}
	return ""
}

// splitDynamicModelID is duplicated here to avoid a circular import with agent pkg.
func splitDynamicModelID(id models.ModelID) (models.ModelProvider, string) {
	s := string(id)
	known := map[string]models.ModelProvider{
		"custom":      models.ProviderCustom,
		"9router":     models.Provider9Router,
		"anthropic":   models.ProviderAnthropic,
		"openai":      models.ProviderOpenAI,
		"gemini":      models.ProviderGemini,
		"groq":        models.ProviderGROQ,
		"openrouter":  models.ProviderOpenRouter,
		"xai":         models.ProviderXAI,
		"copilot":     models.ProviderCopilot,
		"bedrock":     models.ProviderBedrock,
		"azure":       models.ProviderAzure,
		"vertexai":    models.ProviderVertexAI,
		"nim":         models.ProviderNIM,
		"ollama":      models.ProviderOllama,
		"opencodezen": models.ProviderOpenCodeZen,
	}
	for prefix, prov := range known {
		if len(s) > len(prefix)+1 && s[:len(prefix)] == prefix && s[len(prefix)] == '.' {
			return prov, s[len(prefix)+1:]
		}
	}
	return models.ProviderCustom, s
}
