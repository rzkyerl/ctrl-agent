package tui

// mcp_commands.go — handles /mcp slash-commands inspired by mcp-cli's
// /server management interface.
//
// Commands:
//   /mcp list            — show all configured MCP servers + status
//   /mcp add <name> stdio <cmd> [args...]
//   /mcp add <name> sse  <url>
//   /mcp remove <name>   — remove a user-added server
//   /mcp enable <name>   — enable a disabled server
//   /mcp disable <name>  — disable a server (keeps config)
//   /mcp ping [name]     — ping one or all servers
//   /mcp tools [name]    — list tools from one or all servers
//   /mcp preset          — show preset catalog
//   /mcp preset <name>   — install a preset MCP server

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/mcpman"
)

// handleMCPCommand parses "/mcp <subcommand> [args...]" and returns the
// updated model + a tea.Cmd to run asynchronously.
func handleMCPCommand(m ChatModel, args string) (ChatModel, tea.Cmd) {
	parts := strings.Fields(args)
	if len(parts) == 0 {
		return appendCmdOutput(m, mcpHelp()), nil
	}

	sub := parts[0]
	rest := parts[1:]

	switch sub {
	case "list", "ls":
		return m, cmdMCPList()
	case "add":
		return handleMCPAdd(m, rest)
	case "remove", "rm":
		return handleMCPRemove(m, rest)
	case "enable":
		return handleMCPEnable(m, rest)
	case "disable":
		return handleMCPDisable(m, rest)
	case "ping":
		return m, cmdMCPPing(rest)
	case "tools":
		return m, cmdMCPTools(rest)
	case "preset", "presets":
		return m, cmdMCPPreset(rest)
	default:
		return appendCmdOutput(m, styleError.Render("Unknown /mcp subcommand: ")+sub+"\n\n"+mcpHelp()), nil
	}
}

// ── /mcp list ─────────────────────────────────────────────────────────────────

func cmdMCPList() tea.Cmd {
	return func() tea.Msg {
		mgr := mcpman.Default()
		entries := mgr.All()

		if len(entries) == 0 {
			return msgSystemInfo{content: styleDim.Render("No MCP servers configured.\n\nAdd one with: /mcp add <name> stdio <command> [args...]")}
		}

		var sb strings.Builder
		var items []string
		var itemLines []int
		lineIdx := 0
		sb.WriteString(styleTertiary.Bold(true).Render("MCP Servers") + "\n")
		lineIdx++
		sb.WriteString(styleDim.Render(strings.Repeat("─", 48)) + "\n")
		lineIdx++

		for _, e := range entries {
			statusDot := statusIcon(e.Status, e.Enabled)
			srcTag := styleDim.Render(fmt.Sprintf("[%s]", e.Source))

			toolsStr := ""
			if e.ToolsN >= 0 {
				toolsStr = styleDim.Render(fmt.Sprintf(" • %d tools", e.ToolsN))
			}

			serverType := string(e.Config.Type)
			if serverType == "" {
				serverType = "stdio"
			}

			addr := e.Config.Command
			if e.Config.Type == config.MCPSse {
				addr = e.Config.URL
			}
			if len(addr) > 40 {
				addr = addr[:37] + "…"
			}

			line := fmt.Sprintf("%s %s %s  %s%s",
				statusDot,
				styleOnSurface.Render(e.Name),
				srcTag,
				styleMuted.Render(fmt.Sprintf("(%s) %s", serverType, addr)),
				toolsStr,
			)
			sb.WriteString(line + "\n")
			items = append(items, "mcp tools:"+e.Name)
			itemLines = append(itemLines, lineIdx)
			lineIdx++
		}

		sb.WriteString("\n" + styleDim.Render("Use /mcp ping [name] to check status, /mcp tools [name] to list tools."))
		return msgSystemInfo{content: sb.String(), items: items, itemLines: itemLines}
	}
}

// ── /mcp add ──────────────────────────────────────────────────────────────────

func handleMCPAdd(m ChatModel, args []string) (ChatModel, tea.Cmd) {
	// Usage: add <name> stdio <command> [args...]
	//        add <name> sse  <url>
	if len(args) < 3 {
		return appendCmdOutput(m, styleError.Render("Usage:")+
			"\n  /mcp add <name> stdio <command> [args...]"+
			"\n  /mcp add <name> sse <url>"), nil
	}

	name := args[0]
	transport := strings.ToLower(args[1])
	target := args[2]
	extraArgs := args[3:]

	var us mcpman.UserServer
	us.Name = name

	switch transport {
	case "stdio":
		us.Type = config.MCPStdio
		us.Command = target
		us.Args = extraArgs
	case "sse", "http":
		us.Type = config.MCPSse
		us.URL = target
	default:
		return appendCmdOutput(m, styleError.Render(fmt.Sprintf("Unknown transport %q — use stdio or sse.", transport))), nil
	}

	return m, func() tea.Msg {
		if err := mcpman.Default().Add(us); err != nil {
			return msgSystemInfo{content: styleError.Render("Failed to add server: " + err.Error())}
		}
		// Refresh the agent's tool list so the new server's tools are
		// available immediately without a restart.
		if m.application != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := m.application.CoderAgent.RefreshTools(ctx); err != nil {
				return msgSystemInfo{content: styleSuccess.Render(fmt.Sprintf("✓ Server %q added.", name)) +
					"\n" + styleWarning.Render("⚠ Could not refresh tools: "+err.Error())}
			}
		}
		return msgSystemInfo{content: styleSuccess.Render(fmt.Sprintf("✓ Server %q added.", name)) +
			"\n" + styleDim.Render("Use /mcp ping "+name+" to verify connectivity.")}
	}
}

// ── /mcp remove ───────────────────────────────────────────────────────────────

func handleMCPRemove(m ChatModel, args []string) (ChatModel, tea.Cmd) {
	if len(args) == 0 {
		return appendCmdOutput(m, styleError.Render("Usage: /mcp remove <name>")), nil
	}
	name := args[0]
	return m, func() tea.Msg {
		if err := mcpman.Default().Remove(name); err != nil {
			return msgSystemInfo{content: styleError.Render("Failed to remove: " + err.Error())}
		}
		// Refresh the agent's tool list so the removed server's tools
		// disappear immediately without a restart.
		if m.application != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			_ = m.application.CoderAgent.RefreshTools(ctx)
		}
		return msgSystemInfo{content: styleSuccess.Render(fmt.Sprintf("✓ Server %q removed.", name))}
	}
}

// ── /mcp enable / disable ─────────────────────────────────────────────────────

func handleMCPEnable(m ChatModel, args []string) (ChatModel, tea.Cmd) {
	if len(args) == 0 {
		return appendCmdOutput(m, styleError.Render("Usage: /mcp enable <name>")), nil
	}
	name := args[0]
	return m, func() tea.Msg {
		if err := mcpman.Default().Enable(name); err != nil {
			return msgSystemInfo{content: styleError.Render("Failed: " + err.Error())}
		}
		if m.application != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			_ = m.application.CoderAgent.RefreshTools(ctx)
		}
		return msgSystemInfo{content: styleSuccess.Render(fmt.Sprintf("✓ Server %q enabled.", name))}
	}
}

func handleMCPDisable(m ChatModel, args []string) (ChatModel, tea.Cmd) {
	if len(args) == 0 {
		return appendCmdOutput(m, styleError.Render("Usage: /mcp disable <name>")), nil
	}
	name := args[0]
	return m, func() tea.Msg {
		if err := mcpman.Default().Disable(name); err != nil {
			return msgSystemInfo{content: styleError.Render("Failed: " + err.Error())}
		}
		if m.application != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			_ = m.application.CoderAgent.RefreshTools(ctx)
		}
		return msgSystemInfo{content: styleWarning.Render(fmt.Sprintf("⊘ Server %q disabled.", name))}
	}
}

// ── /mcp ping ─────────────────────────────────────────────────────────────────

func cmdMCPPing(args []string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		mgr := mcpman.Default()

		var sb strings.Builder

		if len(args) == 0 {
			// Ping all
			sb.WriteString(styleTertiary.Bold(true).Render("Pinging all MCP servers…") + "\n")
			results := mgr.PingAll(ctx)
			for name, err := range results {
				if err == nil {
					sb.WriteString(styleSuccess.Render("●") + " " + styleOnSurface.Render(name) + " " + styleDim.Render("online") + "\n")
				} else {
					sb.WriteString(styleError.Render("●") + " " + styleOnSurface.Render(name) + " " + styleError.Render(err.Error()) + "\n")
				}
			}
		} else {
			name := args[0]
			sb.WriteString(styleTertiary.Render(fmt.Sprintf("Pinging %q…", name)) + "\n")
			elapsed, err := mgr.Ping(ctx, name)
			if err != nil {
				sb.WriteString(styleError.Render("✗ " + err.Error()))
			} else {
				sb.WriteString(styleSuccess.Render(fmt.Sprintf("✓ online  %dms", elapsed.Milliseconds())))
			}
		}

		return msgSystemInfo{content: sb.String()}
	}
}

// ── /mcp tools ────────────────────────────────────────────────────────────────

func cmdMCPTools(args []string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		mgr := mcpman.Default()

		var sb strings.Builder
		var items []string
		var itemLines []int
		lineIdx := 0

		if len(args) == 0 {
			// All servers
			allTools := mgr.ListAllTools(ctx)
			if len(allTools) == 0 {
				return msgSystemInfo{content: styleDim.Render("No tools found. Check server connectivity with /mcp ping.")}
			}
			total := 0
			for serverName, tools := range allTools {
				sb.WriteString("\n" + styleTertiary.Bold(true).Render(serverName) + " " +
					styleDim.Render(fmt.Sprintf("(%d tools)", len(tools))) + "\n")
				lineIdx += 2 // leading blank + header
				for _, t := range tools {
					desc := t.Description
					if len(desc) > 60 {
						desc = desc[:57] + "…"
					}
					sb.WriteString(fmt.Sprintf("  %s  %s\n",
						styleOnSurface.Render(t.Name),
						styleDim.Render(desc),
					))
					items = append(items, "tools info:"+t.Name)
					itemLines = append(itemLines, lineIdx)
					lineIdx++
				}
				total += len(tools)
			}
			sb.WriteString("\n" + styleVariant.Render(fmt.Sprintf("Total: %d tools across %d server(s)", total, len(allTools))))
		} else {
			name := args[0]
			tools, err := mgr.ListTools(ctx, name)
			if err != nil {
				return msgSystemInfo{content: styleError.Render("✗ " + err.Error())}
			}
			sb.WriteString(styleTertiary.Bold(true).Render(name) + " " +
				styleDim.Render(fmt.Sprintf("(%d tools)", len(tools))) + "\n")
			lineIdx++
			sb.WriteString(styleDim.Render(strings.Repeat("─", 48)) + "\n")
			lineIdx++
			for _, t := range tools {
				sb.WriteString(styleOnSurface.Render(t.Name) + "\n")
				if t.Description != "" {
					sb.WriteString("  " + styleDim.Render(t.Description) + "\n")
				}
				items = append(items, "tools info:"+t.Name)
				itemLines = append(itemLines, lineIdx)
				lineIdx += 2 // tool line + description
			}
		}

		return msgSystemInfo{content: sb.String(), items: items, itemLines: itemLines}
	}
}

// ── /mcp preset ───────────────────────────────────────────────────────────────

func cmdMCPPreset(args []string) tea.Cmd {
	return func() tea.Msg {
		// /mcp preset          → list all presets grouped by category
		// /mcp preset <name>   → install that preset
		if len(args) == 0 {
			return msgSystemInfo{content: renderPresetCatalog()}
		}

		name := args[0]
		preset, ok := mcpman.PresetByName(name)
		if !ok {
			var sb strings.Builder
			var items []string
			var itemLines []int
			lineIdx := 0
			sb.WriteString(styleError.Render(fmt.Sprintf("Preset %q not found.", name)) + "\n")
			lineIdx++
			sb.WriteString("\n")
			lineIdx++
			sb.WriteString(styleDim.Render("Available presets:") + "\n")
			lineIdx++
			for _, p := range mcpman.PresetCatalog {
				sb.WriteString(fmt.Sprintf("  %-22s %s\n",
					styleTertiary.Render(p.Name),
					styleDim.Render(p.Description[:min(60, len(p.Description))]),
				))
				items = append(items, "mcp preset:"+p.Name)
				itemLines = append(itemLines, lineIdx)
				lineIdx++
			}
			return msgSystemInfo{content: sb.String(), items: items, itemLines: itemLines}
		}

		if err := mcpman.Default().Add(preset.Server); err != nil {
			return msgSystemInfo{content: styleError.Render("Failed to install preset: " + err.Error())}
		}

		var sb strings.Builder
		sb.WriteString(styleSuccess.Render(fmt.Sprintf("✓ Preset %q installed.", preset.Name)) + "\n")
		sb.WriteString(styleVariant.Render(preset.DisplayName) + " — " + styleDim.Render(preset.Description) + "\n")
		if preset.Notes != "" {
			sb.WriteString("\n" + styleDim.Render("ℹ ") + styleVariant.Render(preset.Notes) + "\n")
		}
		if len(preset.EnvVars) > 0 {
			sb.WriteString("\n" + styleWarning.Render("⚠ Required env vars:") + "\n")
			for _, v := range preset.EnvVars {
				sb.WriteString("  " + styleSecondary.Render(v) + "\n")
			}
		}
		sb.WriteString("\n" + styleDim.Render("Run /mcp ping "+preset.Name+" to verify connectivity."))
		return msgSystemInfo{content: sb.String()}
	}
}

func renderPresetCatalog() string {
	var sb strings.Builder
	sb.WriteString(styleTertiary.Bold(true).Render("MCP Preset Catalog") + "\n")
	sb.WriteString(styleDim.Render("Curated servers from hermes-agent, opencode/jcode, context7") + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 52)) + "\n\n")

	// Group by category in order
	type catGroup struct {
		name    string
		presets []mcpman.Preset
	}
	var groups []catGroup
	seen := make(map[string]bool)
	for _, p := range mcpman.PresetCatalog {
		if !seen[p.Category] {
			seen[p.Category] = true
			groups = append(groups, catGroup{name: p.Category})
		}
		for i := range groups {
			if groups[i].name == p.Category {
				groups[i].presets = append(groups[i].presets, p)
				break
			}
		}
	}

	for _, g := range groups {
		catLabel := strings.ToUpper(g.name)
		sb.WriteString(styleSectionLabel.Render(catLabel) + "\n")
		for _, p := range g.presets {
			authTag := ""
			if len(p.EnvVars) > 0 {
				authTag = " " + styleWarning.Render("[needs auth]")
			}
			line := fmt.Sprintf("  %-20s %s%s",
				styleOnSurface.Render(p.Name),
				styleDim.Render(p.Description[:min(48, len(p.Description))]),
				authTag,
			)
			sb.WriteString(line + "\n")
		}
		sb.WriteString("\n")
	}

	sb.WriteString(styleDim.Render("Install with: /mcp preset <name>"))
	return sb.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}



// appendSystemMsg pushes a system message to the chat history.
func appendSystemMsg(m ChatModel, content string) ChatModel {
	m.messages = append(m.messages, ChatMessage{Role: "assistant", Content: content})
	m = m.redraw()
	m.viewport.GotoBottom()
	return m
}

// statusIcon returns a coloured dot for the server status.
func statusIcon(s mcpman.ServerStatus, enabled bool) string {
	if !enabled {
		return styleMuted.Render("○")
	}
	switch s {
	case mcpman.StatusOnline:
		return styleSuccess.Render("●")
	case mcpman.StatusOffline:
		return styleError.Render("●")
	case mcpman.StatusDisabled:
		return styleMuted.Render("○")
	default:
		return styleWarning.Render("◌")
	}
}

func mcpHelp() string {
	type row struct{ cmd, desc string }
	rows := []row{
		{"/mcp list", "show all configured MCP servers"},
		{"/mcp preset", "browse preset catalog (hermes/opencode/context7)"},
		{"/mcp preset <name>", "install a preset server"},
		{"/mcp add <name> stdio <cmd> [args…]", "add a stdio server"},
		{"/mcp add <name> sse <url>", "add an SSE/HTTP server"},
		{"/mcp remove <name>", "remove a user-added server"},
		{"/mcp enable <name>", "enable a disabled server"},
		{"/mcp disable <name>", "disable a server"},
		{"/mcp ping [name]", "ping one or all servers"},
		{"/mcp tools [name]", "list tools from one or all servers"},
	}

	var sb strings.Builder
	sb.WriteString(styleTertiary.Bold(true).Render("MCP Commands") + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 52)) + "\n")
	cmdStyle := lipgloss.NewStyle().Foreground(colSecondary).Width(40)
	for _, r := range rows {
		sb.WriteString(cmdStyle.Render(r.cmd) + " " + styleDim.Render(r.desc) + "\n")
	}
	return sb.String()
}
