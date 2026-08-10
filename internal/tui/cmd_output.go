// Command output panel — a transient, scrollable view for slash-command
// results that should NOT pollute the chat history (e.g. /help, /model,
// /mcp list, /tools list).
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// minCmdOutputRows is the absolute minimum row budget for the panel
// (title + hint + 1 content line + 2 borders). Anything below this and
// the panel is not rendered at all.
const minCmdOutputRows = 4

// styleCmdOutputActive highlights the currently-selected item in the
// cmdOutput panel. Same look as the palette's active entry so the two
// overlays feel consistent.
var styleCmdOutputActive = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#0b0b14")).
	Background(stylePrimary.GetForeground()).
	Bold(true)

// appendCmdOutput sets the cmdOutput panel content and makes it visible.
// Replaces appendSystemMsg for slash-command output so results appear in
// the panel instead of as chat bubbles. Errors and status events still
// belong in chat — keep using appendSystemMsg for those.
func appendCmdOutput(m ChatModel, content string) ChatModel {
	m.cmdOutput = content
	m.cmdOutputVisible = true
	m.cmdOutputScroll = 0
	m.cmdSelectIdx = 0
	m.cmdSelectItems = nil
	m.cmdSelectItemLines = nil
	return m
}

// appendCmdOutputSelectable is like appendCmdOutput but also populates
// the selectable-items list so arrow keys can highlight and Enter can
// invoke the chosen item. items[i] is the action token for the i-th
// selectable item (e.g. "theme:tokyonight"). itemLines[i] is the
// content line index in `content` where the i-th item is rendered —
// this lets the renderer scroll the panel so the selected item is
// actually visible, even when headers/footers occupy intervening
// lines. Pass nil itemLines to fall back to the simple 1:1 mapping
// (item i → content line i).
func appendCmdOutputSelectable(m ChatModel, content string, items []string, itemLines []int) ChatModel {
	m = appendCmdOutput(m, content)
	m.cmdSelectItems = items
	m.cmdSelectItemLines = itemLines
	m.cmdSelectIdx = 0
	return m
}

// clampCmdOutputScroll returns a scroll offset that fits the current
// content into the panel without going past the last possible window.
func clampCmdOutputScroll(m ChatModel) int {
	contentH := m.cmdOutputRows() - 4
	if contentH < 1 {
		contentH = 1
	}
	totalLines := strings.Count(m.cmdOutput, "\n") + 1
	maxScroll := totalLines - contentH
	if maxScroll < 0 {
		maxScroll = 0
	}
	if m.cmdOutputScroll > maxScroll {
		return maxScroll
	}
	if m.cmdOutputScroll < 0 {
		return 0
	}
	return m.cmdOutputScroll
}

// decodeSelectedItem converts a select-item string into a slash command.
// Convention: items prefixed with "/" are used as-is. Items using
// "cmd:args" are expanded to "/cmd args".
func decodeSelectedItem(item string) string {
	cmd := item
	if !strings.HasPrefix(cmd, "/") {
		if i := strings.IndexByte(cmd, ':'); i > 0 {
			cmd = "/" + cmd[:i] + " " + cmd[i+1:]
		}
	}
	return cmd
}

// executeSelectedItem runs the slash command implied by a selected
// cmdOutput item. The decoded command is set as the chat input then
// submitted via doSubmit so its result lands in chat or a fresh
// cmdOutput panel.
func (m ChatModel) executeSelectedItem(item string) (ChatModel, tea.Cmd) {
	cmd := decodeSelectedItem(item)
	m.input = cmd
	m.cursor = len(cmd)
	return doSubmit(m)
}

// ensureCmdSelectVisible adjusts m.cmdOutputScroll so the selected
// item is inside the visible window. Called after navigating
// cmdSelectIdx with arrow keys.
//
// Uses cmdSelectItemLines (the actual content line index of each item)
// so selection-bearing lines that are surrounded by headers/footers
// still scroll correctly into view. Falls back to treating item i as
// content line i when itemLines is nil.
func ensureCmdSelectVisible(m ChatModel) ChatModel {
	if len(m.cmdSelectItems) == 0 {
		return m
	}
	if m.cmdSelectIdx < 0 || m.cmdSelectIdx >= len(m.cmdSelectItems) {
		return m
	}
	contentH := m.cmdOutputRows() - 4
	if contentH < 1 {
		contentH = 1
	}

	// Resolve the actual content line index of the selected item.
	selLine := m.cmdSelectIdx
	if m.cmdSelectItemLines != nil && m.cmdSelectIdx < len(m.cmdSelectItemLines) {
		selLine = m.cmdSelectItemLines[m.cmdSelectIdx]
	}

	if selLine < m.cmdOutputScroll {
		m.cmdOutputScroll = selLine
	} else if selLine >= m.cmdOutputScroll+contentH {
		m.cmdOutputScroll = selLine - contentH + 1
	}
	return m
}

// dismissCmdOutput hides the cmdOutput panel and clears its state.
func dismissCmdOutput(m ChatModel) ChatModel {
	m.cmdOutputVisible = false
	m.cmdOutput = ""
	m.cmdOutputScroll = 0
	m.cmdSelectIdx = 0
	m.cmdSelectItems = nil
	m.cmdSelectItemLines = nil
	return m
}

// cmdOutputRows returns the row budget for the panel given the current
// terminal height. Caps at cmdOutputReservedLines and floored at
// minCmdOutputRows. Returns 0 if there is no room at all (terminal too
// small to host a panel plus the rest of the chrome).
func (m ChatModel) cmdOutputRows() int {
	if m.height <= 0 {
		return 0
	}
	// Chrome: header + input + footer = 5 rows. Plus 1 viewport row
	// minimum (otherwise the chat is unusable).
	avail := m.height - verticalChrome - 1
	if avail < minCmdOutputRows {
		return 0
	}
	if avail > cmdOutputReservedLines {
		return cmdOutputReservedLines
	}
	return avail
}

// totalRenderRows returns the row count a panel rendered with the
// current state will occupy. Useful for layout-math assertions.
func (m ChatModel) totalRenderRows() int {
	panelRows := m.cmdOutputRows()
	if panelRows < minCmdOutputRows {
		return 0
	}
	return panelRows
}

// renderCmdOutputPanel renders the transient cmdOutput panel. Sized
// dynamically to fit the available area between viewport and input so
// the panel never overflows when the terminal is small. Content scrolls
// vertically via m.cmdOutputScroll.
func (m ChatModel) renderCmdOutputPanel(w int) string {
	if !m.cmdOutputVisible || m.cmdOutput == "" {
		return ""
	}

	panelRows := m.cmdOutputRows()
	if panelRows < minCmdOutputRows {
		return "" // not enough room — caller hides the panel
	}

	// Budget = (panel rows - 2 borders) - 2 (title + hint). The inner
	// content area gets the remainder.
	contentH := panelRows - 4
	if contentH < 1 {
		contentH = 1
	}

	// Split content into lines.
	allLines := strings.Split(m.cmdOutput, "\n")
	maxScroll := len(allLines) - contentH
	if maxScroll < 0 {
		maxScroll = 0
	}
	scroll := m.cmdOutputScroll
	if scroll > maxScroll {
		scroll = maxScroll
	}
	end := scroll + contentH
	if end > len(allLines) {
		end = len(allLines)
	}
	visible := allLines[scroll:end]

	// Pad if content shorter than budget (so panel always full-height).
	for len(visible) < contentH {
		visible = append(visible, "")
	}

	// Truncate each visible line to chatW so it doesn't bleed into the
	// sidebar. lipgloss.Width is used so ANSI styling is preserved. When
	// cmdSelectItems is set, the line whose CONTENT index matches the
	// selected item's line is highlighted.
	truncated := make([]string, len(visible))
	selectedLine := -1
	if m.cmdSelectItems != nil && m.cmdSelectIdx >= 0 &&
		m.cmdSelectIdx < len(m.cmdSelectItems) {
		selectedLine = m.cmdSelectIdx
		if m.cmdSelectItemLines != nil && m.cmdSelectIdx < len(m.cmdSelectItemLines) {
			selectedLine = m.cmdSelectItemLines[m.cmdSelectIdx]
		}
	}
	for i, line := range visible {
		absIdx := scroll + i
		truncated[i] = truncateToWidth(line, w)
		if m.cmdSelectItems != nil && absIdx == selectedLine {
			truncated[i] = styleCmdOutputActive.Render(truncated[i])
		}
	}

	title := styleTertiary.Bold(true).Render("Command Output")
	hint := styleDim.Render("Esc dismisses · ↑/↓ scrolls")
	if len(allLines) > contentH {
		pos := fmt.Sprintf(" %d/%d ", scroll+1, maxScroll+1)
		hint = styleDim.Render("Esc dismisses · ↑/↓ scrolls ·") + styleTertiary.Render(pos)
	}

	inner := strings.Join(truncated, "\n")
	// lipgloss.Height sets the INNER content height before adding
	// borders. Total panel height = panelRows = (panelRows - 2) inner + 2
	// borders. No padding room means short content gets whitespace.
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(stylePrimary.GetForeground()).
		Width(w).
		Height(panelRows - 2).
		Render(title + "\n" + hint + "\n" + inner)

	return panel
}

// truncateToWidth wraps or truncates a single line to fit within w visible
// columns. Uses lipgloss.Width so ANSI escapes don't count.
func truncateToWidth(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	// Simple byte-truncation. For our use (slash command output) lines
	// are usually short — perfect wrapping isn't worth the complexity.
	var b strings.Builder
	col := 0
	for _, r := range s {
		if col+1 > w {
			break
		}
		b.WriteRune(r)
		col++
	}
	return b.String()
}
