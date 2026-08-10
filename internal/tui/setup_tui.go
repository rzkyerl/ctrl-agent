package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
	"github.com/rzkyerl/ctrl-agent/internal/setup"
)

// ── Setup wizard steps ────────────────────────────────────────────────────────
// Flow A (standard providers):  stepProvider → stepAPIKey → stepDone
// Flow B (9router / custom):    stepProvider → stepBaseURL → stepAPIKey
//                                 → stepFetchingModels → stepModelSelect → stepDone

type setupStep int

const (
	stepProvider       setupStep = iota
	stepBaseURL                  // only for NeedsBaseURL providers
	stepAPIKey
	stepFetchingModels           // transient — shows spinner while fetching
	stepModelSelect              // pick from fetched model list
	stepDone
)

// msgModelsFetched is sent back to bubbletea after async model fetch completes.
type msgModelsFetched struct {
	models []setup.FetchedModel
	err    error
}

// SetupModel is the bubbletea model for the first-run setup wizard.
type SetupModel struct {
	step      setupStep
	width     int
	height    int
	providers []setup.ProviderOption

	providerIdx int

	// Base URL input (for NeedsBaseURL providers)
	baseURL       string
	baseURLCursor int

	// API key input
	apiKey       string
	apiKeyCursor int
	apiKeyMasked bool

	// Model selection (after fetch)
	fetchedModels []setup.FetchedModel
	modelIdx      int

	errMsg    string
	cancelled bool
}

func NewSetupModel() SetupModel {
	return SetupModel{
		providers:    setup.Providers(),
		apiKeyMasked: true,
	}
}

// ── Init ──────────────────────────────────────────────────────────────────────

func (m SetupModel) Init() tea.Cmd { return nil }

// ── Update ────────────────────────────────────────────────────────────────────

func (m SetupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case msgModelsFetched:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			m.step = stepAPIKey // go back, show error
			return m, nil
		}
		m.fetchedModels = msg.models
		m.modelIdx = 0
		m.errMsg = ""
		m.step = stepModelSelect

	case tea.KeyMsg:
		switch m.step {
		case stepProvider:
			return m.updateProviderStep(msg)
		case stepBaseURL:
			return m.updateBaseURLStep(msg)
		case stepAPIKey:
			return m.updateAPIKeyStep(msg)
		case stepFetchingModels:
			// only allow cancel while fetching
			if msg.Type == tea.KeyCtrlC {
				m.cancelled = true
				return m, tea.Quit
			}
		case stepModelSelect:
			return m.updateModelSelectStep(msg)
		case stepDone:
			return m, tea.Quit
		}
	}
	return m, nil
}

// ── Step handlers ─────────────────────────────────────────────────────────────

func (m SetupModel) updateProviderStep(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		m.cancelled = true
		return m, tea.Quit
	case tea.KeyUp:
		if m.providerIdx > 0 {
			m.providerIdx--
		}
	case tea.KeyDown:
		if m.providerIdx < len(m.providers)-1 {
			m.providerIdx++
		}
	case tea.KeyEnter:
		return m.advanceFromProvider()
	case tea.KeyRunes:
		r := string(msg.Runes)
		for i := range m.providers {
			if r == fmt.Sprintf("%d", i+1) {
				m.providerIdx = i
				return m.advanceFromProvider()
			}
		}
	}
	return m, nil
}

func (m SetupModel) advanceFromProvider() (SetupModel, tea.Cmd) {
	p := m.providers[m.providerIdx]
	// Copilot: try auto-detect token first
	if p.IsFree && !p.AllowEmptyKey {
		if token, err := config.LoadGitHubToken(); err == nil && token != "" {
			m.apiKey = token
			m.step = stepDone
			return m, m.cmdPersistCopilot()
		}
	}
	// Ollama (and any AllowEmptyKey provider): skip API key step, go straight to fetch
	if p.AllowEmptyKey && p.FetchModels {
		m.baseURL = p.DefaultBaseURL
		m.apiKey = ""
		m.apiKeyCursor = 0
		m.errMsg = ""
		m.step = stepFetchingModels
		return m, m.cmdFetchModels()
	}
	if p.NeedsBaseURL {
		m.baseURL = p.DefaultBaseURL          // empty for Custom, pre-filled for others
		m.baseURL = strings.TrimSpace(m.baseURL) // extra safety
		m.baseURLCursor = len([]rune(m.baseURL)) // rune-safe cursor
		m.step = stepBaseURL
	} else {
		// Standard provider (known base URL) — go straight to API key
		m.baseURL = p.DefaultBaseURL
		m.step = stepAPIKey
		m.apiKey = ""
		m.apiKeyCursor = 0
	}
	m.errMsg = ""
	return m, nil
}

func (m SetupModel) updateBaseURLStep(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.cancelled = true
		return m, tea.Quit
	case tea.KeyEsc:
		m.step = stepProvider
	case tea.KeyEnter:
		if strings.TrimSpace(m.baseURL) == "" {
			m.errMsg = "Base URL cannot be empty"
			return m, nil
		}
		m.errMsg = ""
		m.step = stepAPIKey
		m.apiKey = ""
		m.apiKeyCursor = 0
	case tea.KeyBackspace:
		if m.baseURLCursor > 0 {
			runes := []rune(m.baseURL)
			runes = append(runes[:m.baseURLCursor-1], runes[m.baseURLCursor:]...)
			m.baseURL = string(runes)
			m.baseURLCursor--
		}
	case tea.KeyLeft:
		if m.baseURLCursor > 0 {
			m.baseURLCursor--
		}
	case tea.KeyRight:
		if m.baseURLCursor < len([]rune(m.baseURL)) {
			m.baseURLCursor++
		}
	case tea.KeyCtrlU:
		m.baseURL = ""
		m.baseURLCursor = 0
	case tea.KeyRunes:
		typed := filterRunes(msg.Runes)
		if typed == "" {
			break
		}
		m.baseURL = m.baseURL[:m.baseURLCursor] + typed + m.baseURL[m.baseURLCursor:]
		m.baseURLCursor += len(typed)
	}
	return m, nil
}

func (m SetupModel) updateAPIKeyStep(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.cancelled = true
		return m, tea.Quit
	case tea.KeyEsc:
		p := m.providers[m.providerIdx]
		if p.NeedsBaseURL {
			m.step = stepBaseURL
		} else {
			m.step = stepProvider
		}
	case tea.KeyEnter:
		p := m.providers[m.providerIdx]
		if strings.TrimSpace(m.apiKey) == "" && !p.IsFree && !p.FetchModels && !p.AllowEmptyKey {
			// FetchModels providers (custom/localhost) allow empty API key
			m.errMsg = "API key cannot be empty"
			return m, nil
		}
		// Standard providers also require a key
		if strings.TrimSpace(m.apiKey) == "" && !p.IsFree && !p.NeedsBaseURL && !p.AllowEmptyKey {
			m.errMsg = "API key cannot be empty"
			return m, nil
		}
		m.errMsg = ""
		if p.FetchModels {
			m.step = stepFetchingModels
			return m, m.cmdFetchModels()
		}
		m.step = stepDone
		return m, m.cmdPersistCopilot()
	case tea.KeyBackspace:
		if m.apiKeyCursor > 0 {
			runes := []rune(m.apiKey)
			runes = append(runes[:m.apiKeyCursor-1], runes[m.apiKeyCursor:]...)
			m.apiKey = string(runes)
			m.apiKeyCursor--
		}
	case tea.KeyLeft:
		if m.apiKeyCursor > 0 {
			m.apiKeyCursor--
		}
	case tea.KeyRight:
		if m.apiKeyCursor < len([]rune(m.apiKey)) {
			m.apiKeyCursor++
		}
	case tea.KeyCtrlU:
		m.apiKey = ""
		m.apiKeyCursor = 0
	case tea.KeyCtrlR:
		m.apiKeyMasked = !m.apiKeyMasked
	case tea.KeyRunes:
		typed := filterRunes(msg.Runes)
		if typed == "" {
			break
		}
		m.apiKey = m.apiKey[:m.apiKeyCursor] + typed + m.apiKey[m.apiKeyCursor:]
		m.apiKeyCursor += len(typed)
	}
	return m, nil
}

func (m SetupModel) updateModelSelectStep(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.cancelled = true
		return m, tea.Quit
	case tea.KeyEsc:
		m.step = stepAPIKey
	case tea.KeyUp:
		if m.modelIdx > 0 {
			m.modelIdx--
		}
	case tea.KeyDown:
		if m.modelIdx < len(m.fetchedModels)-1 {
			m.modelIdx++
		}
	case tea.KeyEnter:
		m.step = stepDone
		return m, m.cmdPersistDynamic()
	case tea.KeyRunes:
		r := string(msg.Runes)
		for i := range m.fetchedModels {
			if r == fmt.Sprintf("%d", i+1) {
				m.modelIdx = i
				m.step = stepDone
				return m, m.cmdPersistDynamic()
			}
		}
	}
	return m, nil
}

// ── Commands ──────────────────────────────────────────────────────────────────

// cmdFetchModels fetches the model list from the provider's /models endpoint.
func (m SetupModel) cmdFetchModels() tea.Cmd {
	baseURL := m.baseURL
	apiKey := m.apiKey
	p := m.providers[m.providerIdx]
	return func() tea.Msg {
		fetched, err := setup.FetchModelsForProvider(p.Provider, baseURL, apiKey)
		return msgModelsFetched{models: fetched, err: err}
	}
}

// cmdPersistCopilot saves Copilot config (GitHub token, no model fetch).
func (m SetupModel) cmdPersistCopilot() tea.Cmd {
	return func() tea.Msg {
		p := m.providers[m.providerIdx]
		if m.apiKey != "" {
			if err := config.SetProviderAPIKey(p.Provider, m.apiKey); err != nil {
				return msgStatusUpdate{text: "failed to save API key: " + err.Error()}
			}
		}
		// Use a known default model for Copilot
		if err := config.SetDefaultModels(p.Provider, "copilot.claude-sonnet-4"); err != nil {
			return msgStatusUpdate{text: "failed to save models: " + err.Error()}
		}
		return nil
	}
}

// cmdPersistDynamic saves config with a user-chosen dynamically fetched model.
// Works for all providers that use FetchModels=true (Custom, standard providers).
func (m SetupModel) cmdPersistDynamic() tea.Cmd {
	return func() tea.Msg {
		p := m.providers[m.providerIdx]
		chosenModel := m.fetchedModels[m.modelIdx].ID
		if err := config.SetCustomProvider(p.Provider, m.baseURL, m.apiKey, chosenModel); err != nil {
			return msgStatusUpdate{text: "failed to save config: " + err.Error()}
		}
		return nil
	}
}

// selectedModel returns the display name of the chosen model (for done screen).
func (m SetupModel) selectedModelID() string {
	if len(m.fetchedModels) > 0 {
		return m.fetchedModels[m.modelIdx].ID
	}
	// Copilot fallback
	return "claude-sonnet-4"
}

// selectedProvider returns the provider stored under the dynamic model prefix.
func (m SetupModel) selectedProviderModel() models.ModelID {
	p := m.providers[m.providerIdx]
	if len(m.fetchedModels) > 0 {
		return models.ModelID(string(p.Provider) + "." + m.fetchedModels[m.modelIdx].ID)
	}
	return models.ModelID("copilot.claude-sonnet-4")
}

// ── View ──────────────────────────────────────────────────────────────────────

func (m SetupModel) View() string {
	if m.width == 0 {
		return ""
	}
	var sections []string
	sections = append(sections, m.renderLogo())

	title := m.stepTitleText()
	if title != "" {
		sections = append(sections, title)
	}

	switch m.step {
	case stepProvider:
		sections = append(sections, m.renderProviderStep())
	case stepBaseURL:
		sections = append(sections, m.renderBaseURLStep())
	case stepAPIKey:
		sections = append(sections, m.renderAPIKeyStep())
	case stepFetchingModels:
		sections = append(sections, m.renderFetching())
	case stepModelSelect:
		sections = append(sections, m.renderModelSelectStep())
	case stepDone:
		sections = append(sections, m.renderDone())
	}

	content := strings.Join(sections, "\n")
	nav := m.renderNavHint()
	full := content + "\n\n" + nav
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, full)
}

func (m SetupModel) stepTitleText() string {
	switch m.step {
	case stepProvider:
		return stepTitle("1", "CHOOSE YOUR AI PROVIDER")
	case stepBaseURL:
		return stepTitle("2", "SET BASE URL")
	case stepAPIKey:
		p := m.providers[m.providerIdx]
		num := "2"
		if p.NeedsBaseURL {
			num = "3"
		}
		return stepTitle(num, "ENTER YOUR API KEY")
	case stepFetchingModels:
		return stepTitle("3", "FETCHING MODELS")
	case stepModelSelect:
		return stepTitle("4", "CHOOSE A MODEL")
	case stepDone:
		return ""
	default:
		return ""
	}
}

func (m SetupModel) renderNavHint() string {
	var hint string
	switch m.step {
	case stepProvider:
		hint = fmt.Sprintf("↑/↓ Navigate    Enter Select    1-%d Shortcut    Esc Quit", len(m.providers))
	case stepBaseURL:
		hint = "Enter Confirm    Ctrl+U Clear    Esc Back"
	case stepAPIKey:
		hint = "Enter Confirm    Ctrl+R Toggle Mask    Ctrl+U Clear    Esc Back"
	case stepFetchingModels:
		hint = "Ctrl+C Cancel"
	case stepModelSelect:
		hint = "↑/↓ Navigate    Enter Select    Esc Back"
	case stepDone:
		hint = "Press any key to continue"
	default:
		return ""
	}
	return styleDim.Render(hint)
}

// ── Logo ──────────────────────────────────────────────────────────────────────

func (m SetupModel) renderLogo() string {
	art := `
 ██████╗████████╗██████╗ ██╗      ██████╗  ██████╗███████╗███╗  ██╗████████╗
██╔════╝╚══██╔══╝██╔══██╗██║     ██╔══██╗██╔════╝██╔════╝████╗ ██║╚══██╔══╝
██║        ██║   ██████╔╝██║     ███████║██║  ███╗█████╗  ██╔██╗██║   ██║   
██║        ██║   ██╔══██╗██║     ██╔══██║██║   ██║██╔══╝  ██║╚████║   ██║   
╚██████╗   ██║   ██║  ██║███████╗██║  ██║╚██████╝███████╗██║ ╚███║   ██║   
 ╚═════╝   ╚═╝   ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝  ╚══╝   ╚═╝   `

	logo    := stylePrimary.Bold(true).Render(art)
	sep     := styleDim.Render(strings.Repeat("─", 74))
	tagline := styleMuted.Render("  S P E E D   U P   Y O U R   C O D I N G   W I T H   Y O U R   A I   A S S I S T A N T")
	ver     := styleDim.Render("  v" + config.Version)
	return logo + "\n" + sep + "\n" + tagline + "  " + ver + "\n"
}

// ── Step 1 — Provider ─────────────────────────────────────────────────────────

func (m SetupModel) renderProviderStep() string {
	const boxW = 80
	innerW := boxW - 8

	var listSB strings.Builder
	for i, p := range m.providers {
		selected := i == m.providerIdx
		cursor := "  "
		if selected {
			cursor = stylePrimary.Render("▶ ")
		}
		nameStyle := styleMuted
		if selected {
			nameStyle = lipgloss.NewStyle().Bold(true).Foreground(colTertiary)
		}
		name := nameStyle.Render(p.Label)

		var tag string
		if p.IsFree {
			tag = styleDim.Render("[ Free Tier ]")
		} else {
			tag = styleDim.Render("[ Pay-per-use ]")
		}

		num := styleSecondary.Render(fmt.Sprintf("%d.", i+1))
		leftPart := cursor + num + " " + name
		gap := innerW - lipgloss.Width(leftPart) - lipgloss.Width(tag)
		if gap < 1 {
			gap = 1
		}
		listSB.WriteString(leftPart + strings.Repeat(" ", gap) + tag + "\n")
	}

	listBox := boxedFixed(colOutlineVariant, strings.TrimSuffix(listSB.String(), "\n"), boxW)

	p := m.providers[m.providerIdx]
	maxDescW := innerW - 6 - 13
	desc := p.Description
	if len([]rune(desc)) > maxDescW {
		desc = string([]rune(desc)[:maxDescW-1]) + "…"
	}
	var detSB strings.Builder
	detSB.WriteString(lipgloss.NewStyle().Bold(true).Foreground(colOnSurface).Render("Description: ") + styleDim.Render(desc) + "\n")
	var status string
	if p.AllowEmptyKey && p.FetchModels {
		status = "fetches model list from local Ollama server"
	} else if p.FetchModels {
		status = "model list fetched from API"
	} else {
		status = "using GitHub Copilot subscription"
	}
	detSB.WriteString(lipgloss.NewStyle().Bold(true).Foreground(colOnSurface).Render("Status: ") + styleTertiary.Render(status))

	detailsBox := titledBox(colOutlineVariant, "Provider Details", detSB.String(), boxW)

	return listBox + "\n\n" + detailsBox
}

// ── Step 1b — Base URL ────────────────────────────────────────────────────────

func (m SetupModel) renderBaseURLStep() string {
	const boxW = 80
	innerW := boxW - 8

	var inputSB strings.Builder
	inputSB.WriteString(lipgloss.NewStyle().Bold(true).Foreground(colTertiary).Render("Enter API Endpoint:") + "\n")
	inputSB.WriteString(styleDim.Render("Supports http:// for localhost and local network services.") + "\n\n")

	runes := []rune(m.baseURL)
	cur := m.baseURLCursor
	if cur > len(runes) {
		cur = len(runes)
	}
	before := string(runes[:cur])
	after := string(runes[cur:])

	var line string
	if m.baseURL == "" {
		line = styleMuted.Render("URL: ") + styleDim.Render("http://localhost:11434") + stylePrimary.Render("█")
	} else {
		line = styleMuted.Render("URL: ") + before + stylePrimary.Render("█") + after
	}
	inputSB.WriteString(line + "\n")
	inputSB.WriteString(styleDim.Render(strings.Repeat("─", innerW)))

	if m.errMsg != "" {
		inputSB.WriteString("\n" + styleError.Render("✗ "+m.errMsg))
	}

	inputBox := boxedFixed(colOutlineVariant, inputSB.String(), boxW)

	var exSB strings.Builder
	exSB.WriteString(kvRow("Ollama:", "http://localhost:11434", innerW) + "\n")
	exSB.WriteString(kvRow("LM Studio:", "http://localhost:1234/v1", innerW) + "\n")
	exSB.WriteString(kvRow("OpenRouter:", "https://openrouter.ai/api/v1", innerW) + "\n\n")
	exSB.WriteString(styleDim.Italic(true).Render("* Ensure your local provider is running and accepting connections."))

	examplesBox := titledBox(colOutlineVariant, "Examples", exSB.String(), boxW)

	return inputBox + "\n\n" + examplesBox
}

// ── Step 2 — API Key ──────────────────────────────────────────────────────────

func (m SetupModel) renderAPIKeyStep() string {
	p := m.providers[m.providerIdx]

	var sb strings.Builder
	sb.WriteString(styleMuted.Render("Provider: "+p.Label) + "\n")
	if p.SetupURL != "" {
		sb.WriteString(styleDim.Render("Get your key at: ") + styleTertiary.Render(p.SetupURL) + "\n")
	}
	if p.NeedsBaseURL {
		sb.WriteString(styleDim.Render("Base URL: ") + styleMuted.Render(m.baseURL) + "\n")
	}
	sb.WriteString("\n")
	if p.EnvVar != "" {
		sb.WriteString(styleDim.Render("Or set env var: "+p.EnvVar+"\n\n"))
	}
	if p.FetchModels {
		sb.WriteString(styleDim.Render("↳ Model list will be fetched after key validation\n\n"))
	} else {
		sb.WriteString(styleDim.Render("↳ Using your GitHub Copilot subscription\n\n"))
	}

	// Ollama hint: key is optional
	if p.AllowEmptyKey {
		sb.WriteString(styleDim.Render("↳ API key is optional for local servers — press Enter to skip\n\n"))
	}

	displayKey := m.apiKey
	if m.apiKeyMasked && len(displayKey) > 4 {
		displayKey = strings.Repeat("●", len([]rune(m.apiKey))-4) + string([]rune(m.apiKey)[len([]rune(m.apiKey))-4:])
	}
	keyRunes := []rune(displayKey)
	keyCur := m.apiKeyCursor
	if keyCur > len(keyRunes) {
		keyCur = len(keyRunes)
	}
	before := string(keyRunes[:keyCur])
	after := string(keyRunes[keyCur:])
	label := ""
	if p.EnvVar != "" {
		label = p.EnvVar + ": "
	} else {
		label = "API Key: "
	}
	line := styleMuted.Render(label) + before + stylePrimary.Render("█") + after
	sb.WriteString(styleDim.Render(strings.Repeat("─", 60)) + "\n")
	sb.WriteString("  " + line + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 60)) + "\n\n")

	if m.errMsg != "" {
		sb.WriteString(styleError.Render("✗ "+m.errMsg) + "\n\n")
	}
	return boxedFixed(colOutlineVariant, sb.String(), 80)
}

// ── Step 3 — Fetching ─────────────────────────────────────────────────────────

func (m SetupModel) renderFetching() string {
	p := m.providers[m.providerIdx]
	var fetchMsg string
	if p.AllowEmptyKey {
		fetchMsg = styleWarning.Render("⋯ Connecting to local Ollama server…\n\n") +
			styleDim.Render("URL: ") + styleMuted.Render(m.baseURL) + "\n\n" +
			styleWarning.Render("Make sure Ollama is running: ") + stylePrimary.Render("ollama serve") + "\n" +
			styleDim.Render("Get models at: https://ollama.com/library\n\n") +
			styleDim.Render("ctrl+c to cancel")
	} else {
		fetchMsg = styleWarning.Render("⋯ Fetching model list from API…\n\n") +
			styleDim.Render("Base URL: ") + styleMuted.Render(m.baseURL) + "\n" +
			styleDim.Render("Provider: ") + styleMuted.Render(p.Label) + "\n\n" +
			styleDim.Render("ctrl+c to cancel")
	}
	return boxedFixed(colOutlineVariant, fetchMsg, 80)
}

// ── Step 4 — Model Select ────────────────────────────────────────────────────

func (m SetupModel) renderModelSelectStep() string {
	p := m.providers[m.providerIdx]
	var sb strings.Builder
	sb.WriteString(styleMuted.Render("Provider: "+p.Label) + "  ")
	sb.WriteString(styleDim.Render(fmt.Sprintf("%d models available", len(m.fetchedModels))) + "\n\n")

	// show up to 12 models, scroll window around selection
	const visibleCount = 12
	start := 0
	if m.modelIdx >= visibleCount {
		start = m.modelIdx - visibleCount + 1
	}
	end := start + visibleCount
	if end > len(m.fetchedModels) {
		end = len(m.fetchedModels)
	}

	for i := start; i < end; i++ {
		fm := m.fetchedModels[i]
		selected := i == m.modelIdx
		cursor := "  "
		if selected {
			cursor = stylePrimary.Render("▶ ")
		}
		nameStyle := styleMuted
		if selected {
			nameStyle = lipgloss.NewStyle().Bold(true).Foreground(colTertiary)
		}
		owner := ""
		if fm.OwnedBy != "" {
			owner = "  " + styleDim.Render(fm.OwnedBy)
		}
		sb.WriteString(cursor + styleSecondary.Render(fmt.Sprintf("%d.", i+1)) + " " +
			nameStyle.Render(fm.ID) + owner + "\n")
	}
	if len(m.fetchedModels) > visibleCount {
		sb.WriteString(styleDim.Render(fmt.Sprintf("\n  … %d more", len(m.fetchedModels)-visibleCount)))
	}
	sb.WriteString("\n\n")
	return boxedFixed(colOutlineVariant, sb.String(), 80)
}

// ── Step Done ─────────────────────────────────────────────────────────────────

func (m SetupModel) renderDone() string {
	p := m.providers[m.providerIdx]
	modelStr := m.selectedModelID()

	var sb strings.Builder
	sb.WriteString(styleSuccess.Bold(true).Render("✓ All set!") + "\n\n")
	
	labelWidth := 10
	sb.WriteString(styleDim.Render(fmt.Sprintf("%-*s", labelWidth, "Provider")) + ": " + stylePrimary.Render(p.Label) + "\n")
	sb.WriteString(styleDim.Render(fmt.Sprintf("%-*s", labelWidth, "Model")) + ": " + stylePrimary.Render(modelStr) + "\n")
	if p.NeedsBaseURL {
		sb.WriteString(styleDim.Render(fmt.Sprintf("%-*s", labelWidth, "Base URL")) + ": " + styleMuted.Render(m.baseURL) + "\n")
	}
	
	sb.WriteString("\n" + styleMuted.Render("Config saved to ") + styleWarning.Render("~/.ctrl.json") + "\n\n")
	sb.WriteString(styleDim.Render("Press any key to continue…"))
	
	return boxedFixed(colSuccess, sb.String(), 60)
}

// ── Shared render helpers ─────────────────────────────────────────────────────

func boxed(borderColor lipgloss.Color, content string) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(1, 3).
		Render(content)
}

func boxedFixed(borderColor lipgloss.Color, content string, width int) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(1, 3).
		Width(width).
		AlignHorizontal(lipgloss.Left).
		Render(content)
}

func titledBox(borderColor lipgloss.Color, title, content string, width int) string {
	titleStyled := stylePrimary.Render(" " + title + " ")
	border := lipgloss.RoundedBorder()
	topLeft := string(border.TopLeft)
	topRight := string(border.TopRight)
	horiz := string(border.Top)
	botLeft := string(border.BottomLeft)
	botRight := string(border.BottomRight)
	dimStyle := lipgloss.NewStyle().Foreground(borderColor)

	innerW := width - 2
	textW := innerW - 6

	var wrappedLines []string
	for _, rawLine := range strings.Split(content, "\n") {
		lw := lipgloss.Width(rawLine)
		if lw <= textW {
			wrappedLines = append(wrappedLines, rawLine)
			continue
		}
		for lipgloss.Width(rawLine) > textW {
			cutAt := textW
			for cutAt > 0 && lipgloss.Width(rawLine[:cutAt]) > textW {
				cutAt--
			}
			if cutAt <= 0 {
				cutAt = 1
			}
			wrappedLines = append(wrappedLines, rawLine[:cutAt])
			rawLine = rawLine[cutAt:]
		}
		if rawLine != "" {
			wrappedLines = append(wrappedLines, rawLine)
		}
	}

	var paddedLines []string
	for _, ln := range wrappedLines {
		w := lipgloss.Width(ln)
		pad := textW - w
		if pad < 0 {
			pad = 0
		}
		paddedLines = append(paddedLines, "   "+ln+strings.Repeat(" ", pad)+"   ")
	}

	titleW := lipgloss.Width(titleStyled)
	dashAfter := innerW - 2 - titleW - 1
	if dashAfter < 0 {
		dashAfter = 0
	}
	topLine := dimStyle.Render(topLeft + horiz + " " + titleStyled + " " + strings.Repeat(horiz, dashAfter) + topRight)

	var bodyLines []string
	for _, ln := range paddedLines {
		bodyLines = append(bodyLines, dimStyle.Render(string(border.Left))+ln+dimStyle.Render(string(border.Right)))
	}

	bottomLine := dimStyle.Render(botLeft + strings.Repeat(horiz, innerW) + botRight)

	return topLine + "\n" + strings.Join(bodyLines, "\n") + "\n" + bottomLine
}

func kvRow(key, val string, width int) string {
	k := lipgloss.NewStyle().Bold(true).Foreground(colOnSurface).Render(key)
	v := styleTertiary.Render(val)
	gap := width - lipgloss.Width(k) - lipgloss.Width(v)
	if gap < 1 {
		gap = 1
	}
	return k + strings.Repeat(" ", gap) + v
}

func inputBox(line string) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colTertiary).
		Padding(0, 1).
		Render(line)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// filterRunes strips null bytes and control characters from user input.
// This is needed on Windows where bubbletea can emit \x00 runes.
func filterRunes(runes []rune) string {
	var b strings.Builder
	for _, r := range runes {
		if r != '\x00' && !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func stepTitle(num, text string) string {
	n := lipgloss.NewStyle().
		Foreground(colBackground).Background(colPrimary).
		Bold(true).Padding(0, 1).Render(num)
	t := lipgloss.NewStyle().Bold(true).Foreground(colOnSurface).Render(text)
	return n + "  " + t
}

// RunSetupWizard runs the bubbletea setup wizard and returns whether it completed.
func RunSetupWizard() (bool, error) {
	m := NewSetupModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return false, err
	}
	if finalModel, ok := final.(SetupModel); ok {
		if finalModel.cancelled {
			return false, fmt.Errorf("setup cancelled")
		}
		return true, nil
	}
	return false, nil
}
