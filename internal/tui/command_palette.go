package tui

// command_palette.go — "/" triggered command palette overlay.
//
// Opens automatically when the user types "/" in an empty input box.
// Filters live as the user continues typing. Arrow keys navigate, Enter
// confirms, Esc closes without changing the input.
//
// The palette is rendered as a floating panel anchored just above the input
// area, overlaid on the chat viewport using lipgloss.Place.

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Command palette entry ─────────────────────────────────────────────────────

type paletteEntry struct {
	name    string // the command text inserted on confirm (e.g. "/model ")
	label   string // display label
	desc    string // short description shown on the right
	section string // section header label
}

// allPaletteEntries is the canonical ordered list shown in the palette.
var allPaletteEntries = []paletteEntry{
	// Session
	{section: "SESSION"},
	{name: "/new", label: "/new", desc: "start a new session"},
	{name: "/sessions", label: "/sessions", desc: "list all sessions"},
	{name: "/session ", label: "/session <num|id>", desc: "switch to a session"},
	{name: "/compact", label: "/compact", desc: "summarize this session"},

	// Model
	{section: "MODEL"},
	{name: "/model", label: "/model", desc: "show current model"},
	{name: "/model list", label: "/model list", desc: "list all models"},
	{name: "/model list ", label: "/model list <provider>", desc: "filter by provider"},
	{name: "/model info ", label: "/model info <id>", desc: "model pricing & capabilities"},
	{name: "/model ", label: "/model <id>", desc: "switch to model by ID"},

	// Provider
	{section: "PROVIDER"},
	{name: "/provider", label: "/provider", desc: "show provider status"},
	{name: "/provider list", label: "/provider list", desc: "list all providers"},
	{name: "/provider ", label: "/provider <name>", desc: "models for provider"},

	// MCP
	{section: "MCP"},
	{name: "/mcp list", label: "/mcp list", desc: "list MCP servers"},
	{name: "/mcp preset", label: "/mcp preset", desc: "browse preset catalog"},
	{name: "/mcp preset ", label: "/mcp preset <name>", desc: "install a preset"},
	{name: "/mcp ping", label: "/mcp ping", desc: "ping all MCP servers"},
	{name: "/mcp tools", label: "/mcp tools", desc: "list tools from all servers"},
	{name: "/mcp add ", label: "/mcp add <name> stdio <cmd>", desc: "add a stdio server"},
	{name: "/mcp enable ", label: "/mcp enable <name>", desc: "enable a server"},
	{name: "/mcp disable ", label: "/mcp disable <name>", desc: "disable a server"},
	{name: "/mcp remove ", label: "/mcp remove <name>", desc: "remove a server"},

	// Tools
	{section: "TOOLS"},
	{name: "/tools", label: "/tools", desc: "AI coding tools ecosystem"},
	{name: "/tools cli", label: "/tools cli", desc: "terminal & CLI agents"},
	{name: "/tools ide", label: "/tools ide", desc: "AI IDEs & extensions"},
	{name: "/tools agents", label: "/tools agents", desc: "autonomous agents"},
	{name: "/tools builders", label: "/tools builders", desc: "web & app builders"},
	{name: "/tools info ", label: "/tools info <name>", desc: "tool details"},

	// Misc
	{section: "OTHER"},
	{name: "/theme", label: "/theme", desc: "list themes"},
	{name: "/theme ", label: "/theme <name>", desc: "switch theme"},
	{name: "/skill", label: "/skill", desc: "list active skills"},
	{name: "/skill ", label: "/skill <name>", desc: "activate a skill"},
	{name: "/help", label: "/help", desc: "show all commands"},
	{name: "/exit", label: "/exit", desc: "quit ctrl-agent"},
}

// ── Palette state ─────────────────────────────────────────────────────────────

type cmdPaletteState struct {
	open    bool
	query   string // text after "/" used to filter
	matches []paletteEntry
	selIdx  int // index into matches
}

func newCmdPalette() cmdPaletteState {
	return cmdPaletteState{}
}

// open initialises/resets the palette and computes initial matches.
func (p cmdPaletteState) openWith(query string) cmdPaletteState {
	p.open = true
	p.query = query
	p.matches = filterPalette(query)
	p.selIdx = 0
	return p
}

func (p cmdPaletteState) withQuery(query string) cmdPaletteState {
	p.query = query
	p.matches = filterPalette(query)
	// Keep selection in bounds
	if p.selIdx >= len(p.matches) {
		p.selIdx = max(0, len(p.matches)-1)
	}
	return p
}

func (p cmdPaletteState) up() cmdPaletteState {
	if p.selIdx > 0 {
		p.selIdx--
	}
	return p
}

func (p cmdPaletteState) down() cmdPaletteState {
	if p.selIdx < len(p.matches)-1 {
		p.selIdx++
	}
	return p
}

// selected returns the chosen entry, or nil if palette is empty.
func (p cmdPaletteState) selected() *paletteEntry {
	if len(p.matches) == 0 {
		return nil
	}
	idx := p.selIdx
	if idx < 0 || idx >= len(p.matches) {
		idx = 0
	}
	e := p.matches[idx]
	return &e
}

// filterPalette returns entries whose name or desc contains the query.
func filterPalette(query string) []paletteEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []paletteEntry
	lastSection := ""
	for _, e := range allPaletteEntries {
		if e.section != "" {
			lastSection = e.section
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(e.name), q) || strings.Contains(strings.ToLower(e.desc), q) {
			if lastSection != "" {
				// Inject a section header entry before first match in this section
				// (only once per section per filter pass)
				hdr := paletteEntry{section: lastSection}
				// Check if we already added this section header
				if len(out) == 0 || out[len(out)-1].section != lastSection {
					out = append(out, hdr)
				}
				lastSection = ""
			}
			out = append(out, e)
		}
	}
	return out
}

// ── Renderer ──────────────────────────────────────────────────────────────────

const (
	paletteWidth   = 62
	// paletteVisible is the max number of command entries shown at once.
	// The total panel height (search box + list + footer + outer borders)
	// must stay ≤ paletteReservedLines (14) in the tui package so the
	// panel fits the reserved placeholder without overflowing into input.
	paletteVisible = 7
)

// renderCmdPalette returns the palette panel as a string to overlay.
func renderCmdPalette(p cmdPaletteState, screenW int) string {
	if !p.open {
		return ""
	}

	stylePanel := lipgloss.NewStyle().
		Background(colSurfaceHigh).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colPrimary).
		Padding(0, 1).
		Width(paletteWidth)

	styleSearchBox := lipgloss.NewStyle().
		Background(colSurfaceHighest).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colOutline).
		Padding(0, 1).
		Width(paletteWidth - 4)

	styleHdr := lipgloss.NewStyle().
		Foreground(colPrimary).
		Bold(true).
		Background(colSurfaceHigh)

	styleEntry := lipgloss.NewStyle().
		Foreground(colOnSurface).
		Background(colSurfaceHigh)

	styleEntryActive := lipgloss.NewStyle().
		Foreground(colBackground).
		Background(colPrimary).
		Bold(true)

	styleDesc := lipgloss.NewStyle().
		Foreground(colOutline).
		Background(colSurfaceHigh)

	styleDescActive := lipgloss.NewStyle().
		Foreground(colBackground).
		Background(colPrimary)

	var sb strings.Builder

	// ── Search row ────────────────────────────────────────────────────────
	query := p.query
	searchLine := stylePrimary.Render("/") + styleOnSurface.Render(query) + stylePrimary.Render("█")
	sb.WriteString(styleSearchBox.Render(searchLine) + "\n")

	// ── Matches ───────────────────────────────────────────────────────────
	// Compute scroll window so selected item is always visible
	selInCommands := p.selIdx // p.selIdx refers to p.matches index

	// Build scroll window around selInCommands
	start, end := scrollWindow(p.matches, selInCommands, paletteVisible)

	if len(p.matches) == 0 {
		sb.WriteString(styleDim.Render("  no commands match") + "\n")
	} else {
		for i := start; i < end; i++ {
			e := p.matches[i]
			if e.section != "" {
				// section header
				sb.WriteString(styleHdr.Render("  "+e.section) + "\n")
				continue
			}
			active := (i == p.selIdx)

			// Label column — fixed 30 chars
			labelText := e.label
			if len([]rune(labelText)) > 30 {
				labelText = string([]rune(labelText)[:29]) + "…"
			}
			labelPadded := fmt.Sprintf("%-30s", labelText)

			// Desc column — fill remaining
			desc := e.desc
			descW := paletteWidth - 4 - 30 - 2
			if descW < 0 {
				descW = 0
			}
			if len([]rune(desc)) > descW {
				desc = string([]rune(desc)[:descW-1]) + "…"
			}

			cursor := "  "
			if active {
				cursor = stylePrimary.Copy().Background(colPrimary).Foreground(colBackground).Render("▶ ")
			} else {
				cursor = "  "
			}

			if active {
				sb.WriteString(cursor +
					styleEntryActive.Render(labelPadded) +
					"  " +
					styleDescActive.Render(desc) +
					"\n")
			} else {
				sb.WriteString(cursor +
					styleEntry.Render(labelPadded) +
					"  " +
					styleDesc.Render(desc) +
					"\n")
			}
		}
	}

	// ── Footer hint ───────────────────────────────────────────────────────
	total := len(commandsOnly(p.matches))
	countStr := ""
	if total > 0 {
		countStr = styleDim.Render(fmt.Sprintf("  %d commands", total)) + "  "
	}
	sb.WriteString(styleDim.Render("↑↓ navigate") + "  " +
		styleDim.Render("enter confirm") + "  " +
		styleDim.Render("esc close") +
		countStr)

	return stylePanel.Render(sb.String())
}

// scrollWindow returns [start, end) slice bounds so the selected item stays visible.
func scrollWindow(entries []paletteEntry, selIdx, visible int) (int, int) {
	if len(entries) == 0 {
		return 0, 0
	}
	// Count how many lines appear before selIdx (including section headers)
	// to determine scroll offset.
	// Simple approach: keep a window of `visible` entries anchored around selIdx.
	start := 0
	if selIdx >= visible {
		start = selIdx - visible + 1
	}
	end := start + visible
	if end > len(entries) {
		end = len(entries)
	}
	return start, end
}

// commandsOnly filters out section header pseudo-entries.
func commandsOnly(entries []paletteEntry) []paletteEntry {
	var out []paletteEntry
	for _, e := range entries {
		if e.section == "" {
			out = append(out, e)
		}
	}
	return out
}
