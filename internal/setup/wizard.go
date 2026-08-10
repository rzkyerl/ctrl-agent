package setup

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
)

// ─── Styles ──────────────────────────────────────────────────────────────────

var (
	colorPrimary = lipgloss.Color("6") // cyan
	colorMuted   = lipgloss.Color("8") // dark gray
	colorAccent  = lipgloss.Color("2") // green
	colorWarn    = lipgloss.Color("3") // yellow
	colorError   = lipgloss.Color("1") // red
	colorDim     = lipgloss.Color("7") // light gray

	styleLogo = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	styleSection = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	styleMutedW = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleAccentW = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	styleWarn = lipgloss.NewStyle().
			Foreground(colorWarn)

	styleErrorW = lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true)

	styleDimW = lipgloss.NewStyle().
			Foreground(colorDim)

	stylePrompt = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	styleTag = lipgloss.NewStyle().
			Foreground(colorAccent).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent).
			Padding(0, 1)

	styleTagMuted = lipgloss.NewStyle().
			Foreground(colorMuted).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorMuted).
			Padding(0, 1)

	styleBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(1, 3).
			MarginTop(1).
			MarginBottom(1)

	styleSelected = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	styleNumber = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)
)

// ─── Wizard Result ────────────────────────────────────────────────────────────

// WizardResult holds what the user chose during setup.
type WizardResult struct {
	Provider models.ModelProvider
	ModelID  models.ModelID
	BaseURL  string
	APIKey   string
	EnvVar   string
}

// ─── Entry Point ─────────────────────────────────────────────────────────────

// Run displays the first-run setup wizard (CLI fallback, no TUI).
// Fetches the model list live from the provider's API.
func Run() error {
	printLogo()
	printWelcome()

	providers := Providers()
	provider, _ := pickProvider(providers)

	// Copilot: uses gh CLI / GITHUB_TOKEN — no model fetch needed
	if provider.IsFree {
		apiKey := resolveGitHubToken()
		result := WizardResult{
			Provider: provider.Provider,
			ModelID:  "copilot.claude-sonnet-4",
			APIKey:   apiKey,
			EnvVar:   provider.EnvVar,
		}
		if err := persist(result); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}
		printSuccess(result, provider)
		return nil
	}

	// For custom provider: ask for base URL first
	baseURL := provider.DefaultBaseURL
	if provider.NeedsBaseURL {
		baseURL = promptBaseURL(provider)
	}

	// Get API key
	apiKey := promptAPIKey(provider)

	// Fetch model list from the provider's API
	fmt.Println(styleWarn.Render("  Fetching model list from API…"))
	fetched, err := FetchModelsForProvider(provider.Provider, baseURL, apiKey)
	if err != nil {
		return fmt.Errorf("failed to fetch models: %w", err)
	}
	fmt.Printf(styleAccentW.Render("  ✓ %d models available\n\n"), len(fetched))

	// Let the user pick a model
	chosenModel := pickModel(fetched)

	result := WizardResult{
		Provider: provider.Provider,
		ModelID:  models.ModelID(chosenModel),
		BaseURL:  baseURL,
		APIKey:   apiKey,
		EnvVar:   provider.EnvVar,
	}

	if err := persist(result); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	printSuccess(result, provider)
	return nil
}

// ─── Steps ────────────────────────────────────────────────────────────────────

func printLogo() {
	logo := `
 ██████╗████████╗██████╗ ██╗      ██████╗  ██████╗███████╗███╗  ██╗████████╗
██╔════╝╚══██╔══╝██╔══██╗██║     ██╔══██╗██╔════╝██╔════╝████╗ ██║╚══██╔══╝
██║        ██║   ██████╔╝██║     ███████║██║  ███╗█████╗  ██╔██╗██║   ██║   
██║        ██║   ██╔══██╗██║     ██╔══██║██║   ██║██╔══╝  ██║╚████║   ██║   
╚██████╗   ██║   ██║  ██║███████╗██║  ██║╚██████╔╝███████╗██║ ╚███║   ██║   
 ╚═════╝   ╚═╝   ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝  ╚══╝   ╚═╝`
	fmt.Println(styleLogo.Render(logo))
	fmt.Println(styleMutedW.Render("  S P E E D   U P   Y O U R   C O D I N G   W I T H   Y O U R   A I   A S S I S T A N T\n"))
}

func printWelcome() {
	msg := styleBox.Render(
		styleSection.Render("Welcome!") + "\n\n" +
			styleDimW.Render("Looks like this is your first time running ctrl-agent.\n") +
			styleDimW.Render("Let's get you set up in under a minute."),
	)
	fmt.Println(msg)
}

func pickProvider(providers []ProviderOption) (ProviderOption, int) {
	fmt.Println(styleSection.Render("  Step 1 — Choose your AI provider"))
	fmt.Println(styleMutedW.Render("  Model list will be fetched live from the provider's API.\n"))

	for i, p := range providers {
		num  := styleNumber.Render(fmt.Sprintf("  %d.", i+1))
		name := styleSelected.Render(p.Label)

		var tag string
		if p.IsFree {
			tag = " " + styleTag.Render("free tier")
		} else {
			tag = " " + styleTagMuted.Render("pay-per-use")
		}

		fetchNote := styleDimW.Render("     ↳ model list fetched from API")
		if p.IsFree {
			fetchNote = styleDimW.Render("     ↳ uses GitHub Copilot subscription")
		}
		desc := styleMutedW.Render("     " + p.Description)
		fmt.Printf("%s %s%s\n%s\n%s\n\n", num, name, tag, desc, fetchNote)
	}

	for {
		fmt.Print(stylePrompt.Render("  Enter number › "))
		input := readLine()
		n, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || n < 1 || n > len(providers) {
			fmt.Println(styleErrorW.Render(fmt.Sprintf("  Please enter a number between 1 and %d", len(providers))))
			continue
		}
		fmt.Println()
		return providers[n-1], n - 1
	}
}

func promptBaseURL(provider ProviderOption) string {
	fmt.Println(styleSection.Render("  Step 2 — Enter the base URL"))
	fmt.Println(styleMutedW.Render("  Enter the OpenAI-compatible API base URL.\n"))
	fmt.Println(styleDimW.Render("  Examples:"))
	fmt.Println(styleDimW.Render("    http://localhost:11434/v1   (Ollama)"))
	fmt.Println(styleDimW.Render("    http://localhost:1234/v1    (LM Studio)"))
	fmt.Println(styleDimW.Render("    https://openrouter.ai/api/v1\n"))

	for {
		fmt.Print(stylePrompt.Render("  Base URL › "))
		u := strings.TrimSpace(readLine())
		if u == "" {
			fmt.Println(styleErrorW.Render("  Base URL cannot be empty."))
			continue
		}
		fmt.Println()
		return u
	}
}

func promptAPIKey(provider ProviderOption) string {
	stepNum := "2"
	if provider.NeedsBaseURL {
		stepNum = "3"
	}
	fmt.Println(styleSection.Render(fmt.Sprintf("  Step %s — Enter your API key", stepNum)))
	if provider.SetupURL != "" {
		fmt.Println(styleMutedW.Render(fmt.Sprintf("  Get your key at: %s", provider.SetupURL)))
	}
	fmt.Println(styleMutedW.Render("  The key is saved to ~/.ctrl.json and never sent anywhere except the provider.\n"))
	if provider.EnvVar != "" {
		fmt.Println(styleWarn.Render("  Tip: you can also set the env var " + provider.EnvVar + " instead.\n"))
	}

	label := "API Key"
	if provider.EnvVar != "" {
		label = provider.EnvVar
	}

	for {
		fmt.Print(stylePrompt.Render("  " + label + " › "))
		key := strings.TrimSpace(readLine())
		if key == "" && !provider.NeedsBaseURL {
			// Custom/localhost providers can have empty keys
			fmt.Println(styleErrorW.Render("  API key cannot be empty. Press Ctrl+C to cancel."))
			continue
		}
		fmt.Println()
		return key
	}
}

func pickModel(fetched []FetchedModel) string {
	fmt.Println(styleSection.Render(fmt.Sprintf("  Step 3 — Choose a model  (%d available)", len(fetched))))
	fmt.Println()

	// Show up to 20
	limit := len(fetched)
	if limit > 20 {
		limit = 20
	}
	for i := 0; i < limit; i++ {
		fm := fetched[i]
		owner := ""
		if fm.OwnedBy != "" && fm.OwnedBy != fm.ID {
			owner = "  " + styleDimW.Render(fm.OwnedBy)
		}
		fmt.Printf("%s %s%s\n",
			styleNumber.Render(fmt.Sprintf("  %d.", i+1)),
			styleSelected.Render(fm.ID),
			owner,
		)
	}
	if len(fetched) > 20 {
		fmt.Println(styleDimW.Render(fmt.Sprintf("\n  … %d more available", len(fetched)-20)))
	}
	fmt.Println()

	for {
		fmt.Print(stylePrompt.Render("  Enter number › "))
		input := readLine()
		n, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || n < 1 || n > len(fetched) {
			fmt.Println(styleErrorW.Render(fmt.Sprintf("  Please enter a number between 1 and %d", len(fetched))))
			continue
		}
		fmt.Println()
		return fetched[n-1].ID
	}
}

func resolveGitHubToken() string {
	token, err := config.LoadGitHubToken()
	if err == nil && token != "" {
		fmt.Println(styleAccentW.Render("  ✓ GitHub token detected automatically (gh CLI)\n"))
		return token
	}

	fmt.Println(styleSection.Render("  Step 2 — GitHub token"))
	fmt.Println(styleMutedW.Render("  GitHub Copilot needs a token to authenticate."))
	fmt.Println(styleMutedW.Render("  Options:"))
	fmt.Println(styleMutedW.Render("    a) Run: gh auth login   (recommended)"))
	fmt.Println(styleMutedW.Render("    b) Create a token at: https://github.com/settings/tokens"))
	fmt.Println(styleMutedW.Render("    c) Set the GITHUB_TOKEN env var\n"))
	fmt.Println(styleWarn.Render("  You can press Enter to skip and configure it later via GITHUB_TOKEN.\n"))

	fmt.Print(stylePrompt.Render("  GITHUB_TOKEN › "))
	key := strings.TrimSpace(readLine())
	fmt.Println()
	return key
}

func persist(result WizardResult) error {
	return config.SetCustomProvider(result.Provider, result.BaseURL, result.APIKey, string(result.ModelID))
}

func printSuccess(result WizardResult, provider ProviderOption) {
	box := styleBox.Render(
		styleAccentW.Render("✓ All set!\n\n") +
			styleDimW.Render("Provider : ") + styleSelected.Render(provider.Label) + "\n" +
			styleDimW.Render("Model    : ") + styleSelected.Render(string(result.ModelID)) + "\n\n" +
			styleDimW.Render("You can change this anytime by editing ") +
			styleWarn.Render("~/.ctrl.json") +
			styleDimW.Render(" or setting env vars."),
	)
	fmt.Println(box)
	fmt.Println(styleMutedW.Render("  Starting ctrl-agent...\n"))
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func readLine() string {
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return scanner.Text()
	}
	return ""
}
