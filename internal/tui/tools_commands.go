package tui

// tools_commands.go — /tools command for browsing the AI coding tools ecosystem.
//
// Commands:
//   /tools                  — show full ecosystem overview
//   /tools <category>       — filter by category (cli, ide, agents, builders, frameworks, testing)
//   /tools mcp              — show MCP preset catalog (shorthand for /mcp preset)
//   /tools skills           — show installed skills catalog
//   /tools info <name>      — show detail for a specific tool

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rzkyerl/ctrl-agent/internal/mcpman"
)

// ecosystemTool is a static entry in the AI coding ecosystem catalog.
type ecosystemTool struct {
	Name         string
	Category     string // cli | ide | agents | builders | frameworks | testing | mcp
	Short        string // one-line description
	Homepage     string
	HasMCPPreset bool   // if true, can install via /mcp preset <Name>
	MCPPreset    string // preset name in mcpman catalog
	SkillPath    string // relative path to SKILL.md if available
	OpenSource   bool
	Free         bool
}

// ecosystemCatalog is the full list — sourced from the AI coding tools directory.
var ecosystemCatalog = []ecosystemTool{

	// ── 1. Terminal & CLI AI Agents ───────────────────────────────────────

	{Name: "Claude Code", Category: "cli", Short: "Anthropic's terminal agent — MCP-native, deep codebase mapping, RTK",
		Homepage: "https://claude.ai/code", OpenSource: false, Free: false},
	{Name: "OpenCode", Category: "cli", Short: "Open-source TUI/WebUI agent — 75+ providers, local models",
		Homepage: "https://opencode.ai", OpenSource: true, Free: true, SkillPath: "ai-coding-tools/terminal-cli/opencode"},
	{Name: "Aider", Category: "cli", Short: "Git-integrated coding agent — auto git commits per change",
		Homepage: "https://aider.chat", OpenSource: true, Free: true, SkillPath: "ai-coding-tools/terminal-cli/aider"},
	{Name: "Hermes Agent", Category: "cli", Short: "Self-improving agent — writes skills, 15+ chat integrations",
		Homepage: "https://github.com/NousResearch/hermes-agent", OpenSource: true, Free: true, SkillPath: "ai-coding-tools/terminal-cli/hermes-agent"},
	{Name: "JCode", Category: "cli", Short: "Fast local execution, sandbox, automatic error recovery",
		Homepage: "https://github.com/jcode-ai/jcode", OpenSource: true, Free: true},
	{Name: "Goose", Category: "cli", Short: "Block/Square local machine automation — DevOps & scripting",
		Homepage: "https://github.com/block/goose", OpenSource: true, Free: true, SkillPath: "ai-coding-tools/terminal-cli/goose"},
	{Name: "ShellGPT (sgpt)", Category: "cli", Short: "LLM in your terminal — text to bash, one-liners",
		Homepage: "https://github.com/TheR1D/shell_gpt", OpenSource: true, Free: true},
	{Name: "Mentat", Category: "cli", Short: "Terminal repo modifier — coordinated multi-file edits",
		Homepage: "https://github.com/AbanteAI/mentat", OpenSource: true, Free: true, SkillPath: "ai-coding-tools/terminal-cli/mentat"},

	// ── 2. AI-Native IDEs & Extensions ────────────────────────────────────

	{Name: "Cursor", Category: "ide", Short: "VS Code fork — Composer agent, Tab autocomplete, codebase indexing",
		Homepage: "https://cursor.com", OpenSource: false, Free: false, SkillPath: "ai-coding-tools/ai-ide/cursor"},
	{Name: "Windsurf", Category: "ide", Short: "Cascade agent, Codemaps visual architecture, flow state",
		Homepage: "https://codeium.com/windsurf", OpenSource: false, Free: false, SkillPath: "ai-coding-tools/ai-ide/windsurf"},
	{Name: "PearAI", Category: "ide", Short: "Open-source VS Code fork — privacy-first, transparent",
		Homepage: "https://trypear.ai", OpenSource: true, Free: true},
	{Name: "Zed AI", Category: "ide", Short: "Rust-based editor — ultra-fast, Anthropic & OpenAI native",
		Homepage: "https://zed.dev", OpenSource: true, Free: true},
	{Name: "GitHub Copilot", Category: "ide", Short: "Most popular autocomplete — VS Code, JetBrains, Neovim",
		Homepage: "https://github.com/features/copilot", OpenSource: false, Free: false,
		HasMCPPreset: true, MCPPreset: "github-copilot"},
	{Name: "Continue.dev", Category: "ide", Short: "Open-source IDE ext — connect to any LLM incl. local Ollama",
		Homepage: "https://continue.dev", OpenSource: true, Free: true, SkillPath: "ai-coding-tools/ai-ide/continue-dev"},
	{Name: "Cody (Sourcegraph)", Category: "ide", Short: "Enterprise codebase search — handles gigabyte repos",
		Homepage: "https://sourcegraph.com/cody", OpenSource: false, Free: false},
	{Name: "Amazon Q Developer", Category: "ide", Short: "AWS ecosystem — Terraform/IaC, compliance, security",
		Homepage: "https://aws.amazon.com/q/developer/", OpenSource: false, Free: false},
	{Name: "Tabnine", Category: "ide", Short: "Enterprise privacy — on-premise, no-data-retention",
		Homepage: "https://tabnine.com", OpenSource: false, Free: false},
	{Name: "Codeium", Category: "ide", Short: "Free/pro autocomplete and chat — 40+ IDE support",
		Homepage: "https://codeium.com", OpenSource: false, Free: true},

	// ── 3. Autonomous Cloud & SWE Agents ──────────────────────────────────

	{Name: "Devin", Category: "agents", Short: "AI SWE — full VM workspace (browser, shell, editor), Slack integration",
		Homepage: "https://devin.ai", OpenSource: false, Free: false, SkillPath: "ai-coding-tools/autonomous-agents/devin"},
	{Name: "OpenHands", Category: "agents", Short: "Open-source Devin alternative — Docker sandbox, community-built",
		Homepage: "https://github.com/All-Hands-AI/OpenHands", OpenSource: true, Free: true, SkillPath: "ai-coding-tools/autonomous-agents/openhands"},
	{Name: "OpenAI Codex", Category: "agents", Short: "Cloud sandbox agent — 1M+ context, parallel worktrees",
		Homepage: "https://openai.com/codex", OpenSource: false, Free: false},
	{Name: "SWE-agent", Category: "agents", Short: "Princeton research — open-source SWE-bench framework",
		Homepage: "https://github.com/princeton-nlp/SWE-agent", OpenSource: true, Free: true},
	{Name: "Factory.ai", Category: "agents", Short: "Multi-agent — code review, linting, Jira/GitHub ticket automation",
		Homepage: "https://factory.ai", OpenSource: false, Free: false},
	{Name: "AutoCodeRover", Category: "agents", Short: "AST + call graph analysis — automated debugging",
		Homepage: "https://github.com/nus-apr/auto-code-rover", OpenSource: true, Free: true},
	{Name: "CodeRabbit", Category: "agents", Short: "Automated PR code review — GitHub/GitLab, line-by-line",
		Homepage: "https://coderabbit.ai", OpenSource: false, Free: true, SkillPath: "ai-coding-tools/autonomous-agents/coderabbit"},

	// ── 4. Full-Stack Web & App Builders ──────────────────────────────────

	{Name: "Bolt.new", Category: "builders", Short: "Node.js WebContainer in browser — build & deploy instantly",
		Homepage: "https://bolt.new", OpenSource: false, Free: false, SkillPath: "ai-coding-tools/web-builders/boltdev"},
	{Name: "v0 (Vercel)", Category: "builders", Short: "React/Tailwind/Shadcn UI generator — production-ready components",
		Homepage: "https://v0.dev", OpenSource: false, Free: false, SkillPath: "ai-coding-tools/web-builders/v0-vercel"},
	{Name: "Replit Agent", Category: "builders", Short: "Full-stack cloud — auto DB setup, backend, one-click hosting",
		Homepage: "https://replit.com", OpenSource: false, Free: false},
	{Name: "Lovable.dev", Category: "builders", Short: "Vite+React+Supabase app builder — fast modern web apps",
		Homepage: "https://lovable.dev", OpenSource: false, Free: false},
	{Name: "Create.xyz", Category: "builders", Short: "No-code/low-code — visual+functional prompt to web component",
		Homepage: "https://create.xyz", OpenSource: false, Free: false},

	// ── 5. Agent Frameworks & Orchestrators ───────────────────────────────

	{Name: "MCP (Model Context Protocol)", Category: "frameworks", Short: "Anthropic open standard — connect LLMs to any data/API",
		Homepage: "https://modelcontextprotocol.io", OpenSource: true, Free: true},
	{Name: "LangGraph / LangChain", Category: "frameworks", Short: "Graph-based multi-step agent orchestration",
		Homepage: "https://langchain.com", OpenSource: true, Free: true},
	{Name: "CrewAI", Category: "frameworks", Short: "Multi-agent teams — PM, Coder, QA roles per task",
		Homepage: "https://crewai.com", OpenSource: true, Free: true},
	{Name: "AutoGen (Microsoft)", Category: "frameworks", Short: "Multi-agent conversation — agents discuss to solve code",
		Homepage: "https://github.com/microsoft/autogen", OpenSource: true, Free: true},
	{Name: "MetaGPT", Category: "frameworks", Short: "SOP-based roles — ties company software dev workflow to agents",
		Homepage: "https://github.com/geekan/MetaGPT", OpenSource: true, Free: true},

	// ── 6. AI Testing, Refactoring & Security ─────────────────────────────

	{Name: "CodiumAI / Qodo", Category: "testing", Short: "Auto unit test generation — logic verification",
		Homepage: "https://qodo.ai", OpenSource: false, Free: true},
	{Name: "Snyk Code", Category: "testing", Short: "Real-time AI security vulnerability detection",
		Homepage: "https://snyk.io", OpenSource: false, Free: true},
	{Name: "CodeScene", Category: "testing", Short: "AI codebase health + technical debt analysis",
		Homepage: "https://codescene.com", OpenSource: false, Free: false},
	{Name: "Grit.io", Category: "testing", Short: "Automated framework migration — Vue2→3, Python2→3",
		Homepage: "https://grit.io", OpenSource: false, Free: false},
}

// handleToolsCommand handles "/tools [category|info <name>|mcp|skills]"
func handleToolsCommand(m ChatModel, args string) (ChatModel, tea.Cmd) {
	parts := strings.Fields(args)

	if len(parts) == 0 {
		list, items, itemLines := renderEcosystemOverview()
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	}

	sub := parts[0]
	rest := parts[1:]

	switch sub {
	case "cli":
		list, items, itemLines := renderToolsByCategory("cli", "Terminal & CLI Agents")
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	case "ide":
		list, items, itemLines := renderToolsByCategory("ide", "AI-Native IDEs & Extensions")
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	case "agents":
		list, items, itemLines := renderToolsByCategory("agents", "Autonomous Cloud & SWE Agents")
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	case "builders":
		list, items, itemLines := renderToolsByCategory("builders", "Full-Stack Web & App Builders")
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	case "frameworks":
		list, items, itemLines := renderToolsByCategory("frameworks", "Agent Frameworks & Orchestrators")
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	case "testing":
		list, items, itemLines := renderToolsByCategory("testing", "AI Testing, Refactoring & Security")
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	case "mcp":
		return m, cmdMCPPreset(rest)
	case "skills":
		list, items, itemLines := renderSkillsFromEcosystem()
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	case "info":
		if len(rest) == 0 {
			return appendCmdOutput(m, styleError.Render("Usage: /tools info <tool-name>")), nil
		}
		return appendCmdOutput(m, renderToolInfo(strings.Join(rest, " "))), nil
	default:
		// Try it as a partial name search
		list, items, itemLines := renderToolSearch(sub)
		return appendCmdOutputSelectable(m, list, items, itemLines), nil
	}
}

// ── Renderers ─────────────────────────────────────────────────────────────────

func renderEcosystemOverview() (string, []string, []int) {
	var sb strings.Builder
	var items []string
	var itemLines []int
	lineIdx := 0

	sb.WriteString(styleTertiary.Bold(true).Render("AI Coding Tools Ecosystem") + "\n")
	lineIdx++
	sb.WriteString(styleDim.Render("Complete directory of AI coding tools, agents & platforms") + "\n")
	lineIdx++
	sb.WriteString(styleDim.Render(strings.Repeat("─", 56)) + "\n\n")
	lineIdx += 2

	categories := []struct {
		key, label string
	}{
		{"cli", "Terminal & CLI Agents"},
		{"ide", "AI IDEs & Extensions"},
		{"agents", "Autonomous Agents"},
		{"builders", "Web & App Builders"},
		{"frameworks", "Frameworks & Orchestrators"},
		{"testing", "Testing & Security"},
	}

	for _, cat := range categories {
		var tools []ecosystemTool
		for _, t := range ecosystemCatalog {
			if t.Category == cat.key {
				tools = append(tools, t)
			}
		}
		count := fmt.Sprintf("(%d)", len(tools))
		sb.WriteString(styleSectionLabel.Render(cat.label) + " " + styleDim.Render(count) + "\n")
		lineIdx++

		for _, t := range tools {
			tags := ""
			if t.OpenSource {
				tags += styleTertiary.Render(" [OSS]")
			}
			if t.Free {
				tags += styleSuccess.Render(" [free]")
			}
			if t.HasMCPPreset {
				tags += stylePrimary.Render(" [MCP]")
			}
			line := fmt.Sprintf("  %-22s %s%s",
				styleOnSurface.Render(t.Name),
				styleDim.Render(t.Short[:min(42, len(t.Short))]),
				tags,
			)
			sb.WriteString(line + "\n")
			items = append(items, "tools info:"+t.Name)
			itemLines = append(itemLines, lineIdx)
			lineIdx++
		}
		sb.WriteString("\n")
		lineIdx++
	}

	sb.WriteString(styleDim.Render(strings.Repeat("─", 56)) + "\n")
	sb.WriteString(styleDim.Render("/tools <category>  ") + styleVariant.Render("filter by category") + "\n")
	sb.WriteString(styleDim.Render("/tools info <name> ") + styleVariant.Render("show details") + "\n")
	sb.WriteString(styleDim.Render("/tools mcp         ") + styleVariant.Render("browse installable MCP presets") + "\n")
	sb.WriteString(styleDim.Render("/mcp preset <name> ") + styleVariant.Render("install an MCP server") + "\n")

	// Show MCP preset count from catalog
	sb.WriteString("\n" + styleDim.Render(fmt.Sprintf(
		"%d MCP presets available — run /mcp preset to browse",
		len(mcpman.PresetCatalog),
	)))

	return sb.String(), items, itemLines
}

func renderToolsByCategory(category, label string) (string, []string, []int) {
	var sb strings.Builder
	var items []string
	var itemLines []int
	lineIdx := 0
	sb.WriteString(styleTertiary.Bold(true).Render(label) + "\n")
	lineIdx++
	sb.WriteString(styleDim.Render(strings.Repeat("─", 56)) + "\n\n")
	lineIdx += 2

	for _, t := range ecosystemCatalog {
		if t.Category != category {
			continue
		}
		sb.WriteString(styleOnSurface.Bold(true).Render(t.Name) + "\n")
		sb.WriteString("  " + styleDim.Render(t.Short) + "\n")
		sb.WriteString("  " + styleMuted.Render(t.Homepage) + "\n")

		flags := []string{}
		if t.OpenSource {
			flags = append(flags, styleTertiary.Render("open-source"))
		}
		if t.Free {
			flags = append(flags, styleSuccess.Render("free tier"))
		}
		if t.HasMCPPreset {
			flags = append(flags, stylePrimary.Render("MCP: /mcp preset "+t.MCPPreset))
		}
		if t.SkillPath != "" {
			flags = append(flags, styleSecondary.Render("skill: "+t.SkillPath))
		}
		if len(flags) > 0 {
			sb.WriteString("  " + strings.Join(flags, " · ") + "\n")
		}
		sb.WriteString("\n")
		items = append(items, "tools info:"+t.Name)
		itemLines = append(itemLines, lineIdx)
		lineIdx += 4 // 3 lines + 1 blank between entries
	}
	return sb.String(), items, itemLines
}

func renderToolInfo(name string) string {
	nameLower := strings.ToLower(name)
	for _, t := range ecosystemCatalog {
		if strings.ToLower(t.Name) == nameLower ||
			strings.Contains(strings.ToLower(t.Name), nameLower) {
			var sb strings.Builder
			sb.WriteString(styleTertiary.Bold(true).Render(t.Name) + "\n")
			sb.WriteString(styleDim.Render(strings.Repeat("─", 48)) + "\n")
			sb.WriteString(styleOnSurface.Render(t.Short) + "\n\n")
			sb.WriteString(styleMuted.Render("Category:  ") + styleVariant.Render(t.Category) + "\n")
			sb.WriteString(styleMuted.Render("Homepage:  ") + styleTertiary.Render(t.Homepage) + "\n")
			if t.OpenSource {
				sb.WriteString(styleMuted.Render("License:   ") + styleSuccess.Render("Open Source") + "\n")
			} else {
				sb.WriteString(styleMuted.Render("License:   ") + styleDim.Render("Proprietary") + "\n")
			}
			if t.Free {
				sb.WriteString(styleMuted.Render("Pricing:   ") + styleSuccess.Render("Free tier available") + "\n")
			} else {
				sb.WriteString(styleMuted.Render("Pricing:   ") + styleDim.Render("Paid") + "\n")
			}
			if t.HasMCPPreset {
				sb.WriteString("\n" + styleSuccess.Render("✓ MCP preset available") + "\n")
				sb.WriteString(styleDim.Render("  Install: /mcp preset "+t.MCPPreset) + "\n")
			}
			if t.SkillPath != "" {
				sb.WriteString("\n" + styleSuccess.Render("✓ Skill guide available") + "\n")
				sb.WriteString(styleDim.Render("  Path: internal/skills/"+t.SkillPath+"/SKILL.md") + "\n")
			}
			return sb.String()
		}
	}
	return styleError.Render(fmt.Sprintf("Tool %q not found. Try /tools to see all tools.", name))
}

func renderToolSearch(query string) (string, []string, []int) {
	queryLower := strings.ToLower(query)
	var matches []ecosystemTool
	for _, t := range ecosystemCatalog {
		if strings.Contains(strings.ToLower(t.Name), queryLower) ||
			strings.Contains(strings.ToLower(t.Short), queryLower) ||
			strings.Contains(strings.ToLower(t.Category), queryLower) {
			matches = append(matches, t)
		}
	}

	if len(matches) == 0 {
		return styleError.Render(fmt.Sprintf("No tools found matching %q.", query)) +
			"\n" + styleDim.Render("Try /tools for the full catalog."), nil, nil
	}

	var sb strings.Builder
	var items []string
	var itemLines []int
	lineIdx := 0
	sb.WriteString(styleTertiary.Render(fmt.Sprintf("Search: %q", query)) + " " +
		styleDim.Render(fmt.Sprintf("(%d results)", len(matches))) + "\n")
	sb.WriteString(styleDim.Render(strings.Repeat("─", 48)) + "\n")
	for _, t := range matches {
		sb.WriteString(fmt.Sprintf("  %-22s %s  %s\n",
			styleOnSurface.Render(t.Name),
			styleDim.Render(t.Short[:min(36, len(t.Short))]),
			styleMuted.Render("["+t.Category+"]"),
		))
		items = append(items, "tools info:"+t.Name)
		itemLines = append(itemLines, lineIdx)
		lineIdx += 4 // 3 lines + 1 blank between entries
	}
	return sb.String(), items, itemLines
}

func renderSkillsFromEcosystem() (string, []string, []int) {
	var sb strings.Builder
	var items []string
	var itemLines []int
	lineIdx := 0
	sb.WriteString(styleTertiary.Bold(true).Render("Tools with Skill Guides") + "\n")
	lineIdx++
	sb.WriteString(styleDim.Render("These tools have SKILL.md guides in internal/skills/ai-coding-tools/") + "\n")
	lineIdx++
	sb.WriteString(styleDim.Render(strings.Repeat("─", 56)) + "\n\n")
	lineIdx += 2

	for _, t := range ecosystemCatalog {
		if t.SkillPath == "" {
			continue
		}
		sb.WriteString(fmt.Sprintf("  %s\n    %s\n    %s\n\n",
			styleOnSurface.Bold(true).Render(t.Name),
			styleDim.Render(t.Short),
			styleMuted.Render("internal/skills/"+t.SkillPath+"/SKILL.md"),
		))
		items = append(items, "tools info:"+t.Name)
		itemLines = append(itemLines, lineIdx)
		lineIdx += 4 // 3 lines + 1 blank between entries
	}
	return sb.String(), items, itemLines
}
