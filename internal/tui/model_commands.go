package tui

// model_commands.go — /model and /provider slash-commands.
//
// Commands:
//   /model                   — show current model + quick list
//   /model list [provider]   — list all models, optionally filtered by provider
//   /model <id>              — switch coder agent to model ID
//   /model info <id>         — show pricing/context details
//
//   /provider                — show current provider + configured providers
//   /provider list           — list all providers with env var status
//   /provider <name>         — show models for that provider

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
)

// msgModelChanged is sent after a successful model switch to refresh the header/sidebar.
type msgModelChanged struct{ modelID models.ModelID }

// ── /model ────────────────────────────────────────────────────────────────────

func handleModelCommand(m ChatModel, args string) (ChatModel, tea.Cmd) {
	parts := strings.Fields(args)

	// bare /model — show current + list
	if len(parts) == 0 {
		return appendCmdOutput(m, renderCurrentModel(m)), nil
	}

	sub := parts[0]
	rest := parts[1:]

	switch sub {
	case "list", "ls":
		filter := ""
		if len(rest) > 0 {
			filter = strings.ToLower(rest[0])
		}
		list, items, itemLines := renderModelList(filter)
		return appendCmdOutputSelectable(m, list, items, itemLines), nil

	case "info":
		if len(rest) == 0 {
			return appendCmdOutput(m, styleError.Render("Usage: /model info <model-id>")), nil
		}
		return appendCmdOutput(m, renderModelInfo(models.ModelID(rest[0]))), nil

	default:
		// treat it as a model ID to switch to
		modelID := models.ModelID(sub)
		return m, cmdSwitchModel(m, modelID)
	}
}

func cmdSwitchModel(m ChatModel, modelID models.ModelID) tea.Cmd {
	return func() tea.Msg {
		if m.application == nil {
			return msgSystemInfo{content: styleError.Render("Application not ready.")}
		}
		if m.busy {
			return msgSystemInfo{content: styleError.Render("Cannot switch model while agent is running.")}
		}

		newModel, err := m.application.CoderAgent.Update(config.AgentCoder, modelID)
		if err != nil {
			return msgSystemInfo{content: styleError.Render("Failed to switch model: " + err.Error())}
		}

		var sb strings.Builder
		sb.WriteString(styleSuccess.Render("✓ Model switched") + "\n")
		sb.WriteString(styleOnSurface.Bold(true).Render(newModel.Name) + "\n")
		sb.WriteString(styleTertiary.Render("via "+string(newModel.Provider)) + "\n")
		if newModel.ContextWindow > 0 {
			sb.WriteString(styleDim.Render(fmt.Sprintf("context: %s  |  ", fmtTokens(newModel.ContextWindow))))
		}
		if newModel.CostPer1MIn > 0 {
			sb.WriteString(styleDim.Render(fmt.Sprintf("in: $%.2f/1M  out: $%.2f/1M",
				newModel.CostPer1MIn, newModel.CostPer1MOut)))
		}
		return msgModelChanged{modelID: modelID}
	}
}

// Update handles msgModelChanged — refresh sidebar display.
func handleModelChangedMsg(m ChatModel, msg msgModelChanged) ChatModel {
	_ = msg // sidebar re-reads from application.CoderAgent.Model() on every render
	m = m.redraw()
	return m
}

// ── Renderers ─────────────────────────────────────────────────────────────────

func renderCurrentModel(m ChatModel) string {
	var sb strings.Builder

	sb.WriteString(styleTertiary.Bold(true).Render("Current Model") + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 48)) + "\n")

	if m.application == nil {
		sb.WriteString(styleDim.Render("No application loaded"))
		return sb.String()
	}

	cur := m.application.CoderAgent.Model()
	sb.WriteString(styleOnSurface.Bold(true).Render(cur.Name) + "\n")
	sb.WriteString(styleTertiary.Render("via "+string(cur.Provider)) + "  ")
	sb.WriteString(styleDim.Render(string(cur.ID)) + "\n")

	if cur.ContextWindow > 0 {
		sb.WriteString(styleMuted.Render("Context:  ") + styleVariant.Render(fmtTokens(cur.ContextWindow)) + "\n")
	}
	if cur.DefaultMaxTokens > 0 {
		sb.WriteString(styleMuted.Render("Max out:  ") + styleVariant.Render(fmtTokens(cur.DefaultMaxTokens)) + "\n")
	}
	if cur.CostPer1MIn > 0 {
		sb.WriteString(styleMuted.Render("Cost in:  ") + styleVariant.Render(fmt.Sprintf("$%.3f/1M tokens", cur.CostPer1MIn)) + "\n")
		sb.WriteString(styleMuted.Render("Cost out: ") + styleVariant.Render(fmt.Sprintf("$%.3f/1M tokens", cur.CostPer1MOut)) + "\n")
	}
	if cur.CanReason {
		sb.WriteString(styleSuccess.Render("✓ supports extended thinking") + "\n")
	}
	if cur.SupportsAttachments {
		sb.WriteString(styleSuccess.Render("✓ supports image attachments") + "\n")
	}

	sb.WriteString("\n" + styleDim.Render("Switch with: /model <id>  ·  List all: /model list"))
	return sb.String()
}

func renderModelList(providerFilter string) (string, []string, []int) {
	var sb strings.Builder
	var items []string
	var itemLines []int
	lineIdx := 0

	// Group models by provider
	type group struct {
		provider string
		mods     []models.Model
	}
	provMap := make(map[string][]models.Model)
	for _, m := range models.SupportedModels {
		prov := string(m.Provider)
		provMap[prov] = append(provMap[prov], m)
	}

	// Sort providers by popularity then alphabetical
	provNames := make([]string, 0, len(provMap))
	for p := range provMap {
		provNames = append(provNames, p)
	}
	sort.Slice(provNames, func(i, j int) bool {
		pi := models.ProviderPopularity[models.ModelProvider(provNames[i])]
		pj := models.ProviderPopularity[models.ModelProvider(provNames[j])]
		if pi != pj {
			// lower = higher priority; 0 means not in map → push to back
			if pi == 0 {
				return false
			}
			if pj == 0 {
				return true
			}
			return pi < pj
		}
		return provNames[i] < provNames[j]
	})

	title := "All Models"
	if providerFilter != "" {
		title = "Models — " + providerFilter
	}
	sb.WriteString(styleTertiary.Bold(true).Render(title) + "\n")
	lineIdx++
	sb.WriteString(styleDim.Render(strings.Repeat("─", 56)) + "\n\n")
	lineIdx += 2

	shown := 0
	for _, prov := range provNames {
		if providerFilter != "" && !strings.Contains(strings.ToLower(prov), providerFilter) {
			continue
		}
		mods := provMap[prov]
		// Sort models within provider: by cost descending (most capable first)
		sort.Slice(mods, func(i, j int) bool {
			return mods[i].CostPer1MIn > mods[j].CostPer1MIn
		})

		// Check if provider is configured
		cfg := config.Get()
		hasKey := false
		if cfg != nil {
			if p, ok := cfg.Providers[models.ModelProvider(prov)]; ok && p.APIKey != "" {
				hasKey = true
			}
		}
		keyIcon := styleDim.Render("○")
		if hasKey {
			keyIcon = styleSuccess.Render("●")
		}

		sb.WriteString(keyIcon + " " + styleSectionLabel.Render(strings.ToUpper(prov)) + "\n")
		lineIdx++

		for _, mod := range mods {
			flags := ""
			if mod.CanReason {
				flags += stylePrimary.Render(" 🧠")
			}
			if mod.SupportsAttachments {
				flags += styleTertiary.Render(" 👁")
			}

			ctxStr := ""
			if mod.ContextWindow > 0 {
				ctxStr = styleDim.Render(fmt.Sprintf("  %s ctx", fmtTokens(mod.ContextWindow)))
			}
			costStr := ""
			if mod.CostPer1MIn > 0 {
				costStr = styleDim.Render(fmt.Sprintf("  $%.2f/$%.2f", mod.CostPer1MIn, mod.CostPer1MOut))
			} else if mod.CostPer1MIn == 0 && mod.CostPer1MOut == 0 {
				costStr = styleSuccess.Render("  free")
			}

			line := fmt.Sprintf("  %-38s%s%s%s",
				styleOnSurface.Render(string(mod.ID)),
				ctxStr,
				costStr,
				flags,
			)
			sb.WriteString(line + "\n")
			items = append(items, string(mod.ID))
			itemLines = append(itemLines, lineIdx)
			lineIdx++
			shown++
		}
		sb.WriteString("\n")
		lineIdx++
	}

	sb.WriteString(styleDim.Render(fmt.Sprintf("Total: %d models  ·  Switch: /model <id>  ·  Filter: /model list <provider>", shown)))
	return sb.String(), items, itemLines
}

func renderModelInfo(id models.ModelID) string {
	m, ok := models.SupportedModels[id]
	if !ok {
		// Try partial match
		idLower := strings.ToLower(string(id))
		for mid, mod := range models.SupportedModels {
			if strings.Contains(strings.ToLower(string(mid)), idLower) {
				m = mod
				ok = true
				break
			}
		}
		if !ok {
			return styleError.Render(fmt.Sprintf("Model %q not found.\n\nRun /model list to see all available models.", id))
		}
	}

	var sb strings.Builder
	sb.WriteString(styleTertiary.Bold(true).Render(m.Name) + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 48)) + "\n")
	sb.WriteString(styleMuted.Render("ID:        ") + styleOnSurface.Render(string(m.ID)) + "\n")
	sb.WriteString(styleMuted.Render("Provider:  ") + styleTertiary.Render(string(m.Provider)) + "\n")
	sb.WriteString(styleMuted.Render("API model: ") + styleDim.Render(m.APIModel) + "\n")

	if m.ContextWindow > 0 {
		sb.WriteString(styleMuted.Render("Context:   ") + styleVariant.Render(fmtTokens(m.ContextWindow)+" tokens") + "\n")
	}
	if m.DefaultMaxTokens > 0 {
		sb.WriteString(styleMuted.Render("Max out:   ") + styleVariant.Render(fmtTokens(m.DefaultMaxTokens)+" tokens") + "\n")
	}

	sb.WriteString("\n" + styleSectionLabel.Render("PRICING") + "\n")
	if m.CostPer1MIn > 0 || m.CostPer1MOut > 0 {
		sb.WriteString(styleMuted.Render("Input:     ") + styleOnSurface.Render(fmt.Sprintf("$%.4f / 1M tokens", m.CostPer1MIn)) + "\n")
		sb.WriteString(styleMuted.Render("Output:    ") + styleOnSurface.Render(fmt.Sprintf("$%.4f / 1M tokens", m.CostPer1MOut)) + "\n")
		if m.CostPer1MInCached > 0 {
			sb.WriteString(styleMuted.Render("Cached in: ") + styleDim.Render(fmt.Sprintf("$%.4f / 1M tokens", m.CostPer1MInCached)) + "\n")
		}
		if m.CostPer1MOutCached > 0 {
			sb.WriteString(styleMuted.Render("Cache rd:  ") + styleDim.Render(fmt.Sprintf("$%.4f / 1M tokens", m.CostPer1MOutCached)) + "\n")
		}
	} else {
		sb.WriteString(styleSuccess.Render("  free") + "\n")
	}

	sb.WriteString("\n" + styleSectionLabel.Render("CAPABILITIES") + "\n")
	if m.CanReason {
		sb.WriteString(styleSuccess.Render("  ✓ Extended thinking / reasoning") + "\n")
	} else {
		sb.WriteString(styleDim.Render("  ✗ Extended thinking") + "\n")
	}
	if m.SupportsAttachments {
		sb.WriteString(styleSuccess.Render("  ✓ Image attachments") + "\n")
	} else {
		sb.WriteString(styleDim.Render("  ✗ Image attachments") + "\n")
	}

	sb.WriteString("\n" + styleDim.Render("Switch to this model: /model "+string(m.ID)))
	return sb.String()
}

// ── /provider ─────────────────────────────────────────────────────────────────

func handleProviderCommand(m ChatModel, args string) (ChatModel, tea.Cmd) {
	parts := strings.Fields(args)

	if len(parts) == 0 {
		return appendCmdOutput(m, renderProviderStatus(m)), nil
	}

	sub := parts[0]

	switch sub {
	case "list", "ls":
		list, items, itemLines := renderProviderList()
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	default:
		// show models for this provider
		list, items, itemLines := renderModelList(strings.ToLower(sub))
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	}
}

func renderProviderStatus(m ChatModel) string {
	var sb strings.Builder
	sb.WriteString(styleTertiary.Bold(true).Render("Provider Status") + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 48)) + "\n\n")

	if m.application != nil {
		cur := m.application.CoderAgent.Model()
		sb.WriteString(styleMuted.Render("Active:  ") + styleTertiary.Render(string(cur.Provider)) + "\n")
		sb.WriteString(styleMuted.Render("Model:   ") + styleOnSurface.Render(string(cur.ID)) + "\n\n")
	}

	list, _, _ := renderProviderList()
	sb.WriteString(list)
	return sb.String()
}

func renderProviderList() (string, []string, []int) {
	var items []string
	var itemLines []int
	lineIdx := 0
	cfg := config.Get()

	type provInfo struct {
		name    models.ModelProvider
		envVar  string
		count   int
		hasKey  bool
	}

	// All known providers with their env var names
	knownProviders := []provInfo{
		{models.ProviderOpenCodeZen, "OPENCODEZEN_API_KEY",  0, false},
		{models.ProviderAnthropic,   "ANTHROPIC_API_KEY",    0, false},
		{models.ProviderOpenAI,      "OPENAI_API_KEY",       0, false},
		{models.ProviderGemini,      "GEMINI_API_KEY",       0, false},
		{models.ProviderGROQ,        "GROQ_API_KEY",         0, false},
		{models.ProviderOpenRouter,  "OPENROUTER_API_KEY",   0, false},
		{models.Provider9Router,     "NINEROUTER_API_KEY",   0, false},
		{models.ProviderBedrock,     "(AWS credentials)",    0, false},
		{models.ProviderAzure,       "AZURE_OPENAI_API_KEY", 0, false},
		{models.ProviderVertexAI,    "(gcloud auth)",        0, false},
		{models.ProviderCopilot,     "(GitHub auth)",        0, false},
	}

	// Count models per provider
	modelCounts := make(map[models.ModelProvider]int)
	for _, mod := range models.SupportedModels {
		modelCounts[mod.Provider]++
	}

	// Check which providers have keys configured
	for i, p := range knownProviders {
		knownProviders[i].count = modelCounts[p.name]
		if cfg != nil {
			if pCfg, ok := cfg.Providers[p.name]; ok && pCfg.APIKey != "" {
				knownProviders[i].hasKey = true
			}
		}
	}

	var sb strings.Builder
	sb.WriteString(styleSectionLabel.Render("PROVIDERS") + "\n")
	lineIdx++
	sb.WriteString(styleDim.Render(strings.Repeat("─", 52)) + "\n")
	lineIdx++

	nameW := 14
	for _, p := range knownProviders {
		icon := styleDim.Render("○")
		status := styleDim.Render("not configured")
		if p.hasKey {
			icon = styleSuccess.Render("●")
			status = styleSuccess.Render("configured")
		}

		countStr := styleDim.Render(fmt.Sprintf("%2d models", p.count))
		nameStr := styleOnSurface.Render(fmt.Sprintf("%-*s", nameW, string(p.name)))
		line := fmt.Sprintf("%s %s  %s  %s  %s",
			icon, nameStr, countStr,
			status, styleDim.Render(p.envVar),
		)
		sb.WriteString(line + "\n")
		items = append(items, "provider:"+string(p.name))
		itemLines = append(itemLines, lineIdx)
		lineIdx++
	}

	sb.WriteString("\n")
	lineIdx++
	sb.WriteString(styleDim.Render("View models: /provider <name>") + "\n")
	sb.WriteString(styleDim.Render("All models:  /model list") + "\n")
	sb.WriteString(styleDim.Render("Switch:      /model <model-id>"))
	return sb.String(), items, itemLines
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// fmtTokens formats a token count as "128k", "1M", "200k" etc.
func fmtTokens(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.0fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%dk", n/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

// renderHelp shows all available slash-commands.
func renderHelp() string {
	type section struct {
		title string
		rows  []struct{ cmd, desc string }
	}

	sections := []section{
		{
			title: "SESSIONS",
			rows: []struct{ cmd, desc string }{
				{"/new", "start a new session"},
				{"/sessions", "list all sessions"},
			},
		},
		{
			title: "MODEL",
			rows: []struct{ cmd, desc string }{
				{"/model", "show current model"},
				{"/model list [provider]", "list all models, optionally filtered"},
				{"/model <id>", "switch to model by ID"},
				{"/model info <id>", "show model pricing & capabilities"},
			},
		},
		{
			title: "PROVIDER",
			rows: []struct{ cmd, desc string }{
				{"/provider", "show provider status"},
				{"/provider list", "list all providers & API key status"},
				{"/provider <name>", "list models for a provider"},
			},
		},
		{
			title: "MCP SERVERS",
			rows: []struct{ cmd, desc string }{
				{"/mcp list", "show configured MCP servers"},
				{"/mcp preset", "browse preset catalog"},
				{"/mcp preset <name>", "install a preset server"},
				{"/mcp add <n> stdio <cmd>", "add a stdio server"},
				{"/mcp add <n> sse <url>", "add an SSE server"},
				{"/mcp remove <name>", "remove a user server"},
				{"/mcp enable/disable <name>", "toggle a server"},
				{"/mcp ping [name]", "check server connectivity"},
				{"/mcp tools [name]", "list tools from server(s)"},
			},
		},
		{
			title: "TOOLS ECOSYSTEM",
			rows: []struct{ cmd, desc string }{
				{"/tools", "AI coding tools ecosystem overview"},
				{"/tools cli", "terminal & CLI agents"},
				{"/tools ide", "AI IDEs & extensions"},
				{"/tools agents", "autonomous agents"},
				{"/tools builders", "web & app builders"},
				{"/tools frameworks", "orchestration frameworks"},
				{"/tools testing", "testing & security tools"},
				{"/tools info <name>", "show tool details"},
				{"/tools mcp", "browse MCP presets"},
				{"/tools skills", "tools with SKILL.md guides"},
			},
		},
		{
			title: "OTHER",
			rows: []struct{ cmd, desc string }{
				{"/theme", "list available themes"},
				{"/theme <name>", "switch active theme (persisted)"},
				{"/compact", "summarize the current session"},
				{"/session", "list sessions"},
				{"/session <num|id>", "switch to a previous session"},
				{"/help", "show this help"},
				{"/exit", "quit ctrl-agent"},
			},
		},
	}

	var sb strings.Builder
	sb.WriteString(styleTertiary.Bold(true).Render("ctrl-agent Commands") + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 56)) + "\n\n")

	cmdStyle := strings.NewReplacer() // just for alignment
	_ = cmdStyle
	for _, sec := range sections {
		sb.WriteString(styleSectionLabel.Render(sec.title) + "\n")
		for _, r := range sec.rows {
			sb.WriteString(fmt.Sprintf("  %-34s %s\n",
				styleSecondary.Render(r.cmd),
				styleDim.Render(r.desc),
			))
		}
		sb.WriteString("\n")
	}

	sb.WriteString(styleDim.Render("Keyboard: tab=focus chat  ctrl+l=new session  ctrl+c=quit  ctrl+g=cancel agent"))
	return sb.String()
}
