package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rzkyerl/ctrl-agent/internal/app"
	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/history"
	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
	"github.com/rzkyerl/ctrl-agent/internal/llm/prompt"
	"github.com/rzkyerl/ctrl-agent/internal/mcpman"
	"github.com/rzkyerl/ctrl-agent/internal/message"
	"github.com/rzkyerl/ctrl-agent/internal/session"
	"github.com/rzkyerl/ctrl-agent/internal/skills"
	"github.com/rzkyerl/ctrl-agent/internal/tui/theme"
)

// ── Palette ── Black & Pink Terminal ─────────────────────────────────────────
var (
	// Brand primaries
	colPrimary   = lipgloss.Color("#ffb1c5") // primary neon pink
	colSecondary = lipgloss.Color("#ff69b4") // hot pink (was lavender)
	colTertiary  = lipgloss.Color("#ff1493") // deep pink (was cyan)
	colPinkHot   = lipgloss.Color("#ff006f") // logo accent

	// On-surface / text
	colOnSurface        = lipgloss.Color("#ffffff") // pure white text
	colOnSurfaceVariant = lipgloss.Color("#ffb1c5") // pink for secondary text

	// Surfaces — pure black
	colBackground     = lipgloss.Color("#000000") // page bg
	colSurface        = lipgloss.Color("#000000") // base surface
	colSurfaceHigh    = lipgloss.Color("#0a0a0a") // card / elevated
	colSurfaceHighest = lipgloss.Color("#111111") // code block bg
	colSurfaceLow     = lipgloss.Color("#050505") // sidebar bg

	// Outline / borders — pink tones, no grey
	colOutline        = lipgloss.Color("#ff006f") // hot pink border
	colOutlineVariant = lipgloss.Color("#6b0030") // dark pink subtle border

	// State / semantic
	colError   = lipgloss.Color("#ff4444") // red
	colSuccess = lipgloss.Color("#ff69b4") // pink (was cyan)
	colWarning = lipgloss.Color("#ffb1c5") // light pink (was lavender)
)

// ── Styles ────────────────────────────────────────────────────────────────────
var (
	// Text roles
	stylePrimary   = lipgloss.NewStyle().Foreground(colPrimary)   // neon pink — agent label, active items
	styleSecondary = lipgloss.NewStyle().Foreground(colSecondary) // lavender — user label, numbers
	styleTertiary  = lipgloss.NewStyle().Foreground(colTertiary)  // cyan — tools, links
	styleOnSurface = lipgloss.NewStyle().Foreground(colOnSurface) // main body text
	styleVariant   = lipgloss.NewStyle().Foreground(colOnSurfaceVariant) // sub-text / hint
	styleMuted     = lipgloss.NewStyle().Foreground(colOutline)   // muted / placeholder
	styleDim       = lipgloss.NewStyle().Foreground(colOutlineVariant) // very dim
	styleError     = lipgloss.NewStyle().Foreground(colError).Bold(true)
	styleSuccess   = lipgloss.NewStyle().Foreground(colSuccess)
	styleWarning   = lipgloss.NewStyle().Foreground(colWarning)
	styleTool      = lipgloss.NewStyle().Foreground(colTertiary)

	// Sidebar — surface-container-low bg, outline-variant border
	styleSidebar = lipgloss.NewStyle().
			Background(colSurfaceLow).
			BorderLeft(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colOutlineVariant).
			PaddingLeft(1).
			PaddingRight(1)

	// Header / footer — base surface bg
	styleHeader = lipgloss.NewStyle().
			Background(colSurface).
			Padding(0, 1)

	styleFooter = lipgloss.NewStyle().
			Background(colSurface).
			Padding(0, 1)

	// Input box — normal border, pink on focus
	styleInputActive = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(colPrimary).
				Padding(0, 1)

	styleInputIdle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colOutlineVariant).
			Padding(0, 1)

	// User bubble — thick left border in primary pink
	styleUserBubble = lipgloss.NewStyle().
			Foreground(colOnSurface).
			PaddingLeft(1).
			BorderLeft(true).
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(colPrimary)

	// Assistant bubble — thick left border in secondary lavender
	styleAssistBubble = lipgloss.NewStyle().
				Foreground(colOnSurface).
				PaddingLeft(1).
				BorderLeft(true).
				BorderStyle(lipgloss.ThickBorder()).
				BorderForeground(colSecondary)

	// Code block — surface-container-highest bg, outline border
	styleCodeBlock = lipgloss.NewStyle().
			Background(colSurfaceHighest).
			Foreground(colOnSurface).
			Border(lipgloss.NormalBorder()).
			BorderForeground(colOutline).
			PaddingLeft(1).
			PaddingRight(1)

	styleToolLine  = lipgloss.NewStyle().Foreground(colTertiary)
	styleErrorLine = lipgloss.NewStyle().Foreground(colError).Bold(true)

	// Sidebar section labels — label-caps style: pink, bold, spaced
	styleSectionLabel = lipgloss.NewStyle().
				Foreground(colPrimary).
				Bold(true)
)

// ── Tea messages ──────────────────────────────────────────────────────────────

type msgAgentDone struct{ err error }
type msgNewContent struct{ content string }
type msgSystemInfo struct {
	content   string
	items     []string // optional selectable items (one per line in content)
	itemLines []int    // optional content-line index for each item (parallel to items)
}
type msgToolCall struct {
	name   string
	status string // "running" | "done" | "error"
}
type msgStatusUpdate struct{ text string }
type msgSessionCreated struct{ sess session.Session }
type msgSessionSwitched struct {
	sess          session.Session
	messages      []ChatMessage
	modifiedFiles []history.File
}
type msgFilesUpdated struct{ paths []string }

// ── Layout constants ──────────────────────────────────────────────────────────

const (
	sidebarWidth   = 36
	headerHeight   = 1
	inputLines     = 3 // border(1)+text(1)+border(1)
	footerHeight   = 1
	verticalChrome = headerHeight + inputLines + footerHeight

	// paletteReservedLines is the vertical space carved out of the viewport
	// when the command palette is open. The palette panel is capped to this
	// height so it cannot overflow into the header or input box. The
	// viewport shrinks by this amount while the palette is visible.
	paletteReservedLines = 14

	// cmdOutputReservedLines is the vertical space for the transient
	// slash-command output panel. When visible, the viewport shrinks by
	// this amount so the panel has a dedicated area without pushing the
	// input box off-screen.
	cmdOutputReservedLines = 12
)

// ── Focus ─────────────────────────────────────────────────────────────────────

type focusPane int

const (
	focusInput focusPane = iota
	focusChat
)

// ── Model ─────────────────────────────────────────────────────────────────────

type ChatMessage struct {
	Role    string // "user" | "assistant" | "tool" | "error"
	Content string
}

type ChatModel struct {
	application      *app.App
	ctx              context.Context
	cancelCtx        context.CancelFunc
	width            int
	height           int
	sess             session.Session
	messages         []ChatMessage
	modifiedFiles    []string
	input            string
	cursor           int
	busy             bool
	status           string
	focus            focusPane
	totalCost        float64
	viewport         viewport.Model
	skillCategories  []skills.Category
	palette          cmdPaletteState

	// cmdOutput shows the result of a slash command in a transient panel
	// overlaid on the viewport, instead of pushing it into the chat
	// history. Visible until the user dismisses it (Esc) or starts typing.
	cmdOutput         string
	cmdOutputVisible  bool
	cmdOutputScroll   int // 0 = top; clamped to max scroll in render
	cmdSelectIdx      int // highlighted item index when cmdSelectItems is set
	cmdSelectItems    []string
	// cmdSelectItemLines[i] is the line index in cmdOutput that
	// corresponds to selectable item i. Item indices and content line
	// indices are NOT 1:1 in general — headers, blanks, and footers
	// occupy lines that are not selectable. Without this mapping, arrow
	// keys can scroll the panel to a window that does not contain the
	// currently-selected item.
	cmdSelectItemLines []int
}

func NewChatModel(ctx context.Context, application *app.App, sess session.Session) ChatModel {
	ctx, cancel := context.WithCancel(ctx)
	vp := viewport.New(0, 0)

	// Apply the active theme (if any) so palette colors propagate to all
	// lipgloss styles. Themes are optional; missing → keep defaults.
	applyTheme(theme.CurrentTheme())

	// Load skills from the skills directory (best-effort; no error on failure).
	var skillCats []skills.Category
	skillsDir := skills.SkillsDir(config.WorkingDirectory())
	if skillsDir != "" {
		skillCats, _ = skills.LoadFromDir(skillsDir)
	}

	return ChatModel{
		application:     application,
		ctx:             ctx,
		cancelCtx:       cancel,
		sess:            sess,
		viewport:        vp,
		focus:           focusInput,
		status:          "ready",
		skillCategories: skillCats,
		palette:         newCmdPalette(),
	}
}

// applyTheme overwrites the package-level lipgloss color variables with the
// values from the given theme. Passing nil leaves the defaults in place.
func applyTheme(t theme.Theme) {
	if t == nil {
		return
	}
	colPrimary = lipgloss.Color(string(t.Primary().Dark))
	colSecondary = lipgloss.Color(string(t.Secondary().Dark))
	colTertiary = lipgloss.Color(string(t.Accent().Dark))

	colOnSurface = lipgloss.Color(string(t.Text().Dark))
	colOnSurfaceVariant = lipgloss.Color(string(t.TextEmphasized().Dark))
	colBackground = lipgloss.Color(string(t.Background().Dark))
	colSurface = lipgloss.Color(string(t.Background().Dark))
	colSurfaceHigh = lipgloss.Color(string(t.BackgroundSecondary().Dark))
	colSurfaceHighest = lipgloss.Color(string(t.BackgroundDarker().Dark))
	colSurfaceLow = lipgloss.Color(string(t.BackgroundSecondary().Dark))

	colOutline = lipgloss.Color(string(t.BorderNormal().Dark))
	colOutlineVariant = lipgloss.Color(string(t.BorderDim().Dark))

	colError = lipgloss.Color(string(t.Error().Dark))
	colSuccess = lipgloss.Color(string(t.Success().Dark))
	colWarning = lipgloss.Color(string(t.Warning().Dark))

	// Rebuild the derived styles so they pick up the new colors.
	stylePrimary = lipgloss.NewStyle().Foreground(colPrimary)
	styleSecondary = lipgloss.NewStyle().Foreground(colSecondary)
	styleTertiary = lipgloss.NewStyle().Foreground(colTertiary)
	styleOnSurface = lipgloss.NewStyle().Foreground(colOnSurface)
	styleVariant = lipgloss.NewStyle().Foreground(colOnSurfaceVariant)
	styleMuted = lipgloss.NewStyle().Foreground(colOutline)
	styleDim = lipgloss.NewStyle().Foreground(colOutlineVariant)
	styleError = lipgloss.NewStyle().Foreground(colError).Bold(true)
	styleSuccess = lipgloss.NewStyle().Foreground(colSuccess)
	styleWarning = lipgloss.NewStyle().Foreground(colWarning)
	styleTool = lipgloss.NewStyle().Foreground(colTertiary)

	styleSidebar = lipgloss.NewStyle().
			Background(colSurfaceLow).
			BorderLeft(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colOutlineVariant).
			PaddingLeft(1).
			PaddingRight(1)
	styleHeader = lipgloss.NewStyle().Background(colSurface).Padding(0, 1)
	styleFooter = lipgloss.NewStyle().Background(colSurface).Padding(0, 1)
	styleInputActive = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colPrimary).
			Padding(0, 1)
	styleInputIdle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colOutlineVariant).
			Padding(0, 1)
	styleUserBubble = lipgloss.NewStyle().
			Foreground(colOnSurface).
			PaddingLeft(1).
			BorderLeft(true).
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(colPrimary)
	styleAssistBubble = lipgloss.NewStyle().
				Foreground(colOnSurface).
				PaddingLeft(1).
				BorderLeft(true).
				BorderStyle(lipgloss.ThickBorder()).
				BorderForeground(colSecondary)
	styleCodeBlock = lipgloss.NewStyle().
			Background(colSurfaceHighest).
			Foreground(colOnSurface).
			Border(lipgloss.NormalBorder()).
			BorderForeground(colOutline).
			PaddingLeft(1).
			PaddingRight(1)
	styleToolLine = lipgloss.NewStyle().Foreground(colTertiary)
	styleErrorLine = lipgloss.NewStyle().Foreground(colError).Bold(true)
	styleSectionLabel = lipgloss.NewStyle().
				Foreground(colPrimary).
				Bold(true)
}

func (m ChatModel) Init() tea.Cmd {
	return func() tea.Msg { return tea.ClearScreen() }
}

// ── Update ────────────────────────────────────────────────────────────────────

func (m ChatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m = m.resize()

	case tea.KeyMsg:
		// ── Command palette intercepts ────────────────────────────────────────
		if m.palette.open && m.focus == focusInput {
			switch msg.Type {
			case tea.KeyEsc:
				// Close palette, leave input as-is
				m.palette.open = false
				return m, nil
			case tea.KeyUp:
				m.palette = m.palette.up()
				return m, nil
			case tea.KeyDown:
				m.palette = m.palette.down()
				return m, nil
			case tea.KeyTab:
				// Tab auto-completes the selected command name into the input
				if e := m.palette.selected(); e != nil && e.section == "" {
					m.input = e.name
					m.cursor = len(m.input)
					query := strings.TrimPrefix(m.input, "/")
					m.palette = m.palette.withQuery(query)
				}
				return m, nil
			case tea.KeyEnter:
				if e := m.palette.selected(); e != nil && e.section == "" {
					// Insert the command text and submit immediately
					m.input = e.name
					m.cursor = len(m.input)
					m.palette.open = false
					// Only submit if the command is complete (no trailing space = no arg needed)
					if !strings.HasSuffix(strings.TrimSpace(m.input), " ") {
						var cmd tea.Cmd
						m, cmd = doSubmit(m)
						return m, cmd
					}
					// Otherwise leave it in the input for user to complete
				}
				return m, nil
			case tea.KeyBackspace:
				if m.focus == focusInput && m.cursor > 0 {
					m.input = m.input[:m.cursor-1] + m.input[m.cursor:]
					m.cursor--
					if m.input == "" || !strings.HasPrefix(m.input, "/") {
						m.palette.open = false
					} else {
						query := strings.TrimPrefix(m.input, "/")
						m.palette = m.palette.withQuery(query)
					}
				}
				return m, nil
			case tea.KeyCtrlC:
				// Hand off to the global Ctrl+C handler below.
				break
			default:
				// Let rune input fall through to the normal handler below
			}
		}

		// ── Command-output panel intercepts ─────────────────────────────
		// When the cmdOutput panel is visible and palette is closed,
		// route Esc/PgUp/PgDn/Up/Down to panel control. Arrow keys
		// scroll when no items are selectable; otherwise they navigate
		// the selected item and keep it visible.
		if m.cmdOutputVisible && !m.palette.open {
			switch msg.Type {
			case tea.KeyEsc:
				m = dismissCmdOutput(m)
				return m, nil
			case tea.KeyEnter:
				if m.cmdSelectItems != nil && m.cmdSelectIdx >= 0 &&
					m.cmdSelectIdx < len(m.cmdSelectItems) {
					item := m.cmdSelectItems[m.cmdSelectIdx]
					m = dismissCmdOutput(m)
					var sub tea.Cmd
					m, sub = m.executeSelectedItem(item)
					cmds = append(cmds, sub)
					return m, tea.Batch(cmds...)
				}
				// No selectable items — dismiss on Enter.
				m = dismissCmdOutput(m)
				return m, nil
			case tea.KeyUp:
				if m.cmdSelectItems != nil {
					if m.cmdSelectIdx > 0 {
						m.cmdSelectIdx--
					}
					m = ensureCmdSelectVisible(m)
				} else if m.cmdOutputScroll > 0 {
					m.cmdOutputScroll--
				}
				return m, nil
			case tea.KeyDown:
				if m.cmdSelectItems != nil {
					if m.cmdSelectIdx < len(m.cmdSelectItems)-1 {
						m.cmdSelectIdx++
					}
					m = ensureCmdSelectVisible(m)
				} else {
					m.cmdOutputScroll++
					m.cmdOutputScroll = clampCmdOutputScroll(m)
				}
				return m, nil
			case tea.KeyPgUp:
				m.cmdOutputScroll -= 3
				if m.cmdOutputScroll < 0 {
					m.cmdOutputScroll = 0
				}
				return m, nil
			case tea.KeyPgDown:
				m.cmdOutputScroll += 3
				m.cmdOutputScroll = clampCmdOutputScroll(m)
				return m, nil
			}
		}

		switch msg.Type {
		case tea.KeyCtrlC:
			if m.busy {
				m.application.CoderAgent.Cancel(m.sess.ID)
				m.status = "cancelled"
				m.busy = false
			} else {
				m.cancelCtx()
				return m, tea.Quit
			}
		case tea.KeyCtrlG:
			if m.busy {
				m.application.CoderAgent.Cancel(m.sess.ID)
				m.status = "cancelled"
				m.busy = false
			}
		case tea.KeyCtrlL:
			return m, m.cmdNewSession()
		case tea.KeyEnter:
			if !m.busy && strings.TrimSpace(m.input) != "" {
				m.palette.open = false
				var cmd tea.Cmd
				m, cmd = doSubmit(m)
				cmds = append(cmds, cmd)
			}
		case tea.KeyTab:
			if m.focus == focusInput {
				m.focus = focusChat
			} else {
				m.focus = focusInput
			}
		case tea.KeyPgUp:
			m.focus = focusChat
			m.viewport.HalfViewUp()
		case tea.KeyPgDown:
			m.focus = focusChat
			m.viewport.HalfViewDown()
		case tea.KeyUp:
			if m.focus == focusChat {
				m.viewport.LineUp(3)
			}
		case tea.KeyDown:
			if m.focus == focusChat {
				m.viewport.LineDown(3)
			}
		case tea.KeyLeft:
			if m.focus == focusInput && m.cursor > 0 {
				m.cursor--
			}
		case tea.KeyRight:
			if m.focus == focusInput && m.cursor < len(m.input) {
				m.cursor++
			}
		case tea.KeyHome:
			if m.focus == focusInput {
				m.cursor = 0
			}
		case tea.KeyEnd:
			if m.focus == focusInput {
				m.cursor = len(m.input)
			}
		case tea.KeyBackspace:
			if m.focus == focusInput && m.cursor > 0 {
				m.input = m.input[:m.cursor-1] + m.input[m.cursor:]
				m.cursor--
				if m.input == "" || !strings.HasPrefix(m.input, "/") {
					m.palette.open = false
				}
			}
		case tea.KeyDelete:
			if m.focus == focusInput && m.cursor < len(m.input) {
				m.input = m.input[:m.cursor] + m.input[m.cursor+1:]
			}
		case tea.KeyCtrlU:
			if m.focus == focusInput {
				m.input = ""
				m.cursor = 0
				m.palette.open = false
			}
		default:
			if m.focus == focusInput && msg.Type == tea.KeyRunes {
				// ── Palette navigation ────────────────────────────────────
				if m.palette.open {
					switch string(msg.Runes) {
					// These are handled above via KeyUp/KeyDown; rune-level
					// typing should update the query.
					default:
						typed := filterRunes(msg.Runes)
						if typed != "" {
							m.input = m.input[:m.cursor] + typed + m.input[m.cursor:]
							m.cursor += len(typed)
							// Update palette query: strip leading "/"
							query := strings.TrimPrefix(m.input, "/")
							m.palette = m.palette.withQuery(query)
						}
					}
					break
				}
				// ── Normal input + palette trigger ────────────────────────
				typed := filterRunes(msg.Runes)
				if typed != "" {
					// Typing dismisses the cmdOutput panel.
					if m.cmdOutputVisible {
						m = dismissCmdOutput(m)
					}
					m.input = m.input[:m.cursor] + typed + m.input[m.cursor:]
					m.cursor += len(typed)
					// Open palette as soon as the input starts with "/"
					// (not only when it's exactly "/"). Lets users type
					// "/theme tokyonight" directly and have the palette
					// filter live.
					if strings.HasPrefix(m.input, "/") && !m.busy && !m.palette.open {
						query := strings.TrimPrefix(m.input, "/")
						m.palette = m.palette.openWith(query)
					}
				}
			}
		}

	case msgNewContent:
		// Updates the content of the last assistant message (used by the
		// streaming goroutine in run.go to render tokens as they arrive).
		for i := len(m.messages) - 1; i >= 0; i-- {
			if m.messages[i].Role == "assistant" {
				m.messages[i].Content = msg.content
				break
			}
		}
		m = m.redraw()
		m.viewport.GotoBottom()

	case msgSystemInfo:
		// Routes slash-command async output (e.g. /mcp list, /sessions
		// async fetch) into the cmdOutput panel instead of the chat
		// scrollback. Chat-bubble behavior is reserved for genuine
		// user/assistant messages.
		if msg.items != nil {
			m = appendCmdOutputSelectable(m, msg.content, msg.items, msg.itemLines)
		} else {
			m = appendCmdOutput(m, msg.content)
		}

	case msgToolCall:
		icon := styleTool.Render("⚙")
		if msg.status == "done" {
			icon = styleSuccess.Render("✓")
		} else if msg.status == "error" {
			icon = styleError.Render("✗")
		}
		m.messages = append(m.messages, ChatMessage{
			Role:    "tool",
			Content: icon + " " + msg.name,
		})
		m = m.redraw()
		m.viewport.GotoBottom()

	case msgAgentDone:
		m.busy = false
		if msg.err != nil {
			m.messages = append(m.messages, ChatMessage{
				Role:    "error",
				Content: msg.err.Error(),
			})
		}
		m = m.redraw()
		m.viewport.GotoBottom()
		if sess, err := m.application.Sessions.Get(m.ctx, m.sess.ID); err == nil {
			m.totalCost = sess.Cost
			m.sess = sess
		}
		if files, err := m.application.History.ListLatestSessionFiles(m.ctx, m.sess.ID); err == nil {
			m.modifiedFiles = make([]string, len(files))
			for i, f := range files {
				m.modifiedFiles[i] = f.Path
			}
		}
			m.status = "ready"

	case msgStatusUpdate:
		m.status = msg.text

	case msgSessionCreated:
		m.sess = msg.sess
		m.messages = nil
		m.modifiedFiles = nil
		m = m.redraw()
		m.viewport.GotoBottom()

	case msgSessionSwitched:
		m.sess = msg.sess
		m.messages = msg.messages
		m.totalCost = msg.sess.Cost
		m.modifiedFiles = make([]string, len(msg.modifiedFiles))
		for i, f := range msg.modifiedFiles {
			m.modifiedFiles[i] = f.Path
		}
		m.input = ""
		m.cursor = 0
		m.busy = false
		m.status = "ready"
		m = m.redraw()
		m.viewport.GotoTop()

	case msgFilesUpdated:
		m.modifiedFiles = msg.paths

	case msgModelChanged:
		m = handleModelChangedMsg(m, msg)
		}

	var vpCmd tea.Cmd
	m.viewport, vpCmd = m.viewport.Update(msg)
	cmds = append(cmds, vpCmd)
	return m, tea.Batch(cmds...)
}

// ── Commands ──────────────────────────────────────────────────────────────────

func doSubmit(m ChatModel) (ChatModel, tea.Cmd) {
	text := strings.TrimSpace(m.input)
	m.input = ""
	m.cursor = 0

	// Submitting a slash command replaces any prior cmdOutput panel.
	if strings.HasPrefix(text, "/") && m.cmdOutputVisible {
		m = dismissCmdOutput(m)
	}

	switch text {
	case "/exit", "/quit":
		m.cancelCtx()
		return m, tea.Quit
	case "/new":
		return m, m.cmdNewSession()
	case "/sessions":
		return m, m.cmdListSessions()
	case "/compact":
		return m, m.cmdCompact()
	case "/session":
		return m, m.cmdListSessions()
	case "/mcp":
		m, cmd := handleMCPCommand(m, "")
		return m, cmd
	case "/tools":
		m, cmd := handleToolsCommand(m, "")
		return m, cmd
	case "/model", "/models":
		m = appendCmdOutput(m, renderCurrentModel(m))
		return m, nil
	case "/provider", "/providers":
		m, cmd := handleProviderCommand(m, "")
		return m, cmd
	case "/theme":
		m, cmd := handleThemeCommand(m, "")
		return m, cmd
	case "/skill", "/skills":
		m, cmd := handleSkillCommand(m, "")
		return m, cmd
	case "/help":
		m = appendCmdOutput(m, renderHelp())
		return m, nil
	}

	// /theme <name>  — switch active theme and persist.
	if strings.HasPrefix(text, "/theme ") {
		m, cmd := handleThemeCommand(m, strings.TrimPrefix(text, "/theme "))
		return m, cmd
	}

	// /skill <name>  — activate a SKILL.md into the agent's prompt.
	if strings.HasPrefix(text, "/skill ") {
		m, cmd := handleSkillCommand(m, strings.TrimPrefix(text, "/skill "))
		return m, cmd
	}
	if strings.HasPrefix(text, "/skills ") {
		m, cmd := handleSkillCommand(m, strings.TrimPrefix(text, "/skills "))
		return m, cmd
	}

	// /session <id|num>  — switch to a specific session.
	if strings.HasPrefix(text, "/session ") {
		return m, m.cmdSwitchSession(strings.TrimPrefix(text, "/session "))
	}

	// Prefix-based command routing
	if strings.HasPrefix(text, "/mcp ") {
		m, cmd := handleMCPCommand(m, strings.TrimPrefix(text, "/mcp "))
		return m, cmd
	}
	if strings.HasPrefix(text, "/tools ") {
		m, cmd := handleToolsCommand(m, strings.TrimPrefix(text, "/tools "))
		return m, cmd
	}
	if strings.HasPrefix(text, "/model ") {
		m, cmd := handleModelCommand(m, strings.TrimPrefix(text, "/model "))
		return m, cmd
	}
	if strings.HasPrefix(text, "/models ") {
		m, cmd := handleModelCommand(m, strings.TrimPrefix(text, "/models "))
		return m, cmd
	}
	if strings.HasPrefix(text, "/provider ") {
		m, cmd := handleProviderCommand(m, strings.TrimPrefix(text, "/provider "))
		return m, cmd
	}

	m.messages = append(m.messages, ChatMessage{Role: "user", Content: text})
	m.messages = append(m.messages, ChatMessage{Role: "assistant", Content: ""})
	m.busy = true
	m.status = "thinking…"
	m = m.redraw()
	m.viewport.GotoBottom()
	return m, m.cmdRunAgent(text)
}

func (m ChatModel) cmdRunAgent(prompt string) tea.Cmd {
	return func() tea.Msg {
		done, err := m.application.CoderAgent.Run(m.ctx, m.sess.ID, prompt)
		if err != nil {
			return msgAgentDone{err: err}
		}
		result := <-done
		if result.Error != nil {
			return msgAgentDone{err: result.Error}
		}
		return msgAgentDone{}
	}
}

func (m ChatModel) cmdNewSession() tea.Cmd {
	return func() tea.Msg {
		sess, err := m.application.Sessions.Create(m.ctx, "New Session")
		if err != nil {
			return msgStatusUpdate{text: "failed to create session"}
		}
		m.application.Permissions.AutoApproveSession(sess.ID)
		return msgSessionCreated{sess: sess}
	}
}

func (m ChatModel) cmdListSessions() tea.Cmd {
	return func() tea.Msg {
		sessions, err := m.application.Sessions.List(m.ctx)
		if err != nil {
			return msgStatusUpdate{text: "failed to list sessions"}
		}
		var sb strings.Builder
		if len(sessions) == 0 {
			sb.WriteString(styleMuted.Render("No sessions yet."))
		} else {
			for i, s := range sessions {
				sb.WriteString(fmt.Sprintf("  %s %s  %s\n",
					stylePrimary.Render(fmt.Sprintf("%d.", i+1)),
					styleOnSurface.Render(s.Title),
					styleDim.Render(fmt.Sprintf("$%.4f", s.Cost)),
				))
			}
			sb.WriteString("\n")
			sb.WriteString(styleDim.Render("Use /session <num> or /session <id> to switch."))
		}
		return msgSystemInfo{content: sb.String()}
	}
}

// cmdSwitchSession switches the chat model to an existing session. The arg
// can be either a 1-based index (matching /sessions output) or a full
// session ID. On error a status update is returned; the model state is
// untouched so the user can retry.
func (m ChatModel) cmdSwitchSession(arg string) tea.Cmd {
	return func() tea.Msg {
		arg = strings.TrimSpace(arg)
		if arg == "" {
			return msgStatusUpdate{text: "usage: /session <num|id>"}
		}
		sessions, err := m.application.Sessions.List(m.ctx)
		if err != nil {
			return msgStatusUpdate{text: "failed to list sessions: " + err.Error()}
		}
		if len(sessions) == 0 {
			return msgStatusUpdate{text: "no sessions to switch to"}
		}

		var target *session.Session
		// Try numeric index first (1-based).
		if n, err := strconv.Atoi(arg); err == nil && n >= 1 && n <= len(sessions) {
			s := sessions[n-1]
			target = &s
		} else {
			// Fall back to ID prefix match (must be unique).
			var matches []session.Session
			for _, s := range sessions {
				if strings.HasPrefix(s.ID, arg) || s.ID == arg {
					matches = append(matches, s)
				}
			}
			switch len(matches) {
			case 0:
				return msgStatusUpdate{text: fmt.Sprintf("no session matches %q", arg)}
			case 1:
				target = &matches[0]
			default:
				return msgStatusUpdate{text: fmt.Sprintf("%d sessions match %q — be more specific", len(matches), arg)}
			}
		}

		// Cancel any in-flight request on the previous session before
		// swapping so we don't leak goroutines.
		if m.application != nil && m.sess.ID != "" && m.sess.ID != target.ID {
			m.application.CoderAgent.Cancel(m.sess.ID)
		}

		// Hydrate messages and modified-files snapshot for the target
		// session so the UI shows its history immediately.
		msgs, err := m.application.Messages.List(m.ctx, target.ID)
		if err != nil {
			return msgStatusUpdate{text: "failed to load session messages: " + err.Error()}
		}
		files, err := m.application.History.ListLatestSessionFiles(m.ctx, target.ID)
		if err != nil {
			return msgStatusUpdate{text: "failed to load session files: " + err.Error()}
		}
		m.application.Permissions.AutoApproveSession(target.ID)

		var chatMsgs []ChatMessage
		for _, mm := range msgs {
			role := "user"
			switch mm.Role {
			case message.User:
				role = "user"
			case message.Assistant:
				role = "assistant"
			case message.Tool:
				role = "tool"
			}
			chatMsgs = append(chatMsgs, ChatMessage{Role: role, Content: mm.Content().String()})
		}

		return msgSessionSwitched{
			sess:          *target,
			messages:      chatMsgs,
			modifiedFiles: files,
		}
	}
}

// cmdCompact manually triggers session summarization. The summarizer
// streams progress events via the agent pubsub; we surface those as status
// updates so the user sees what is happening.
func (m ChatModel) cmdCompact() tea.Cmd {
	return func() tea.Msg {
		if m.application == nil {
			return msgStatusUpdate{text: "no application context"}
		}
		if m.application.CoderAgent.IsBusy() {
			return msgStatusUpdate{text: "cannot compact while busy"}
		}
		if err := m.application.CoderAgent.Summarize(m.ctx, m.sess.ID); err != nil {
			return msgStatusUpdate{text: "compact failed: " + err.Error()}
		}
		return msgStatusUpdate{text: "compacting session…"}
	}
}

// handleThemeCommand shows the list of available themes and lets the user
// switch the active palette at runtime. The selection is persisted to the
// config file via theme.SetTheme → config.UpdateTheme.
func handleThemeCommand(m ChatModel, arg string) (ChatModel, tea.Cmd) {
	arg = strings.TrimSpace(arg)
	available := theme.AvailableThemes()

	if arg == "" {
		current := theme.CurrentThemeName()
		var sb strings.Builder
		var items []string
		var itemLines []int
		sb.WriteString(styleTertiary.Bold(true).Render("Themes") + "\n") // line 0
		sb.WriteString(styleDim.Render(strings.Repeat("─", 40)) + "\n")     // line 1
		// Each theme line goes at the next index in cmdOutput. Track that
		// line so arrow-key navigation can scroll the panel to reach the
		// selected theme even when headers/footers are present.
		themeLine := 2
		for _, name := range available {
			marker := "  "
			label := name
			if name == current {
				marker = styleSuccess.Render("● ")
				label = styleOnSurface.Render(name)
			} else {
				label = styleVariant.Render(name)
			}
			sb.WriteString(fmt.Sprintf("%s%s\n", marker, label))
			items = append(items, "theme:"+name)
			itemLines = append(itemLines, themeLine)
			themeLine++
		}
		sb.WriteString("\n")
		sb.WriteString(styleDim.Render("Use /theme <name> to switch. Active: " + current))
		m = appendCmdOutputSelectable(m, sb.String(), items, itemLines)
		return m, nil
	}

	// /theme <name> — switch.
	if err := theme.SetTheme(arg); err != nil {
		return dismissCmdOutput(appendCmdOutput(m, styleError.Render("theme switch failed: ")+err.Error())), nil
	}
	applyTheme(theme.CurrentTheme())
	m = m.redraw()
	return appendCmdOutput(m, styleSuccess.Render("✓ theme switched to ")+arg), nil
}

	// handleSkillCommand activates or deactivates a SKILL.md so its contents are
	// injected into the next system prompt. Usage:
	//   /skill                       — list active skills + available categories
	//   /skill <cat/name>            — activate a skill (or "category/name")
	//   /skill <cat/name> off        — deactivate
	//   /skill clear                 — deactivate everything
	func handleSkillCommand(m ChatModel, arg string) (ChatModel, tea.Cmd) {
		arg = strings.TrimSpace(arg)

		// /skill → overview
		if arg == "" {
			active := prompt.GetActivatedSkillsPublic()
			var sb strings.Builder
			var items []string
			var itemLines []int
			skillLine := 0
			sb.WriteString(styleTertiary.Bold(true).Render("Skills") + "\n") // line 0
			skillLine++
			sb.WriteString(styleDim.Render(strings.Repeat("─", 40)) + "\n")     // line 1
			skillLine++
			if len(active) == 0 {
				sb.WriteString(styleDim.Render("(none active)\n\n"))
				skillLine += 2
			} else {
				sb.WriteString(styleSuccess.Render("Active:\n"))
				skillLine++
				for _, s := range active {
					sb.WriteString("  ● " + styleOnSurface.Render(s) + "\n")
					skillLine++
				}
				sb.WriteString("\n")
				skillLine++
			}
			// List every skill across categories so users can pick one.
			for _, c := range m.skillCategories {
				sb.WriteString(styleVariant.Render(c.Name) + "\n")
				skillLine++
				for _, s := range c.Skills {
					line := "  " + styleOnSurface.Render(s.Name) + "\n"
					sb.WriteString(line)
					items = append(items, "skill:"+s.Name)
					itemLines = append(itemLines, skillLine)
					skillLine++
				}
				sb.WriteString("\n")
				skillLine++
			}
			total := 0
			for _, c := range m.skillCategories {
				total += len(c.Skills)
			}
			sb.WriteString(styleVariant.Render(fmt.Sprintf("%d skills across %d categories.\n", total, len(m.skillCategories))))
			sb.WriteString(styleDim.Render("Use /skill <category/name> to activate."))
			return appendCmdOutputSelectable(m, sb.String(), items, itemLines), nil
		}

		// /skill clear
		if arg == "clear" || arg == "off" {
			prompt.SetActivatedSkills(nil)
			return appendCmdOutput(m, styleSuccess.Render("✓ all skills deactivated")), nil
		}

		// /skill <name> off
		target := arg
		if strings.HasSuffix(arg, " off") {
			target = strings.TrimSuffix(arg, " off")
			if prompt.RemoveActivatedSkill(target) {
				return appendCmdOutput(m, styleSuccess.Render("✓ deactivated ")+target), nil
			}
			return appendCmdOutput(m, styleWarning.Render("skill not active: ")+target), nil
		}

		// /skill <name> — activate.
		if prompt.AddActivatedSkill(target) {
			return appendCmdOutput(m, styleSuccess.Render("✓ activated ")+target+styleDim.Render(" (will be injected into next prompt)")), nil
		}
		return appendCmdOutput(m, styleDim.Render("already active: ")+target), nil
	}

// ── View ──────────────────────────────────────────────────────────────────────

func (m ChatModel) View() string {
	if m.width == 0 {
		return ""
	}
	chatW := m.width - sidebarWidth - 1

	// Keep viewport height in sync with palette state. Only `vm` is mutated
	// here for layout purposes; bubbletea uses the value returned by View()
	// for rendering, not the stored model, so this doesn't trigger an update
	// loop.
	vm := m.applyOverlayLayout()

	// Build the left column. The palette or cmdOutput panel renders inline
	// between the viewport and the input box when open. The panel is padded
	// to exactly the reserved height so the total left-column row count
	// stays fixed at m.height regardless of palette content length.
	leftParts := []string{
		vm.renderHeader(chatW),
		vm.viewport.View(),
	}
	switch {
	case vm.palette.open:
		panel := renderCmdPalette(vm.palette, chatW)
		// Normalise to exactly paletteReservedLines rows so the input box
		// stays anchored at the bottom of the screen.
		leftParts = append(leftParts, normaliseHeight(panel, paletteReservedLines))
	case vm.cmdOutputVisible && vm.cmdOutput != "":
		panel := vm.renderCmdOutputPanel(chatW)
		reservedH := vm.cmdOutputRows()
		if reservedH < minCmdOutputRows {
			reservedH = minCmdOutputRows
		}
		leftParts = append(leftParts, normaliseHeight(panel, reservedH))
	}
	leftParts = append(leftParts,
		vm.renderInput(chatW),
		vm.renderFooter(chatW),
	)

	left := lipgloss.JoinVertical(lipgloss.Left, leftParts...)
	right := vm.renderSidebar()
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// ── Header ────────────────────────────────────────────────────────────────────

func (m ChatModel) renderHeader(w int) string {
	logo := stylePrimary.Bold(true).Render("ctrl-agent")
	ver  := styleDim.Render(" v" + config.Version)

	modelName := ""
	if m.application != nil {
		modelName = string(m.application.CoderAgent.Model().ID)
	}

	left := logo + ver
	leftW := lipgloss.Width(left)

	// styleHeader has Padding(0,1) → 2 chars of padding consumed from w.
	// The inner usable width is w - 2.
	innerW := w - 2
	if innerW < 1 {
		innerW = 1
	}

	// Space remaining after left side, the two separator spaces (" … "),
	// and a minimum separator of 1 dash.
	// layout: left + " " + sep(≥1) + " " + right
	// so: leftW + 1 + sepW + 1 + rightW = innerW
	const minSep = 3
	availForRight := innerW - leftW - 2 - minSep // 2 = the two spaces flanking sep
	if availForRight < 0 {
		availForRight = 0
	}

	right := ""
	if availForRight > 0 && modelName != "" {
		runes := []rune(modelName)
		for len(runes) > 0 && lipgloss.Width(styleVariant.Render(string(runes)+"…")) > availForRight {
			runes = runes[:len(runes)-1]
		}
		truncated := string(runes)
		if truncated != modelName {
			truncated += "…"
		}
		right = styleVariant.Render(truncated)
	}

	rightW := lipgloss.Width(right)
	sepW := innerW - leftW - 2 - rightW
	if sepW < 1 {
		sepW = 1
	}
	sep := styleDim.Render(strings.Repeat("─", sepW))
	return styleHeader.Width(w).Render(left + " " + sep + " " + right)
}

// ── Sidebar ───────────────────────────────────────────────────────────────────

// sideLabel renders a section label: "LABEL" in pink, followed by a separator line.
func sideLabel(label string, width int) string {
	lbl := styleSectionLabel.Render(label)
	lineW := width - lipgloss.Width(lbl)
	if lineW < 0 {
		lineW = 0
	}
	sep := styleDim.Render(strings.Repeat("─", lineW))
	return lbl + sep
}

func (m ChatModel) renderSidebar() string {
	inner := sidebarWidth - 4
	var b strings.Builder
	ln  := func(s string) { b.WriteString(s + "\n") }
	gap := func() { b.WriteString("\n") }

	// ── Logo block ────────────────────────────────────────────────────────
	logoStyle := lipgloss.NewStyle().Foreground(colPinkHot).Bold(true)
	logoRows := []string{
		`╭━━━╮╱╭━━━━╮╱╭━━━╮╱╭╮╱╱╱`,
		`┃╭━╮┃╱┃╭╮╭╮┃╱┃╭━╮┃╱┃┃╱╱╱`,
		`┃┃╱╰╯╱╰╯┃┃╰╯╱┃╰━╯┃╱┃┃╱╱╱`,
		`┃┃╱╭╮╱╱╱┃┃╱╱╱┃╭╮╭╯╱┃┃╱╭╮`,
		`┃╰━╯┃╱╱╱┃┃╱╱╱┃┃┃╰╮╱┃╰━╯┃`,
		`╰━━━╯╱╱╱╰╯╱╱╱╰╯╰━╯╱╰━━━╯`,
		`┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄`,
	}
	for _, row := range logoRows {
		ln(logoStyle.Render(row))
	}
	ln(styleDim.Render(strings.Repeat("┄", inner)))
	gap()

	// ── Directory ─────────────────────────────────────────────────────────
	ln(sideLabel("DIRECTORY", inner))
	cwd := config.WorkingDirectory()
	ln(styleOnSurface.Render(prettyPath(cwd, inner)))
	gap()

	// ── Model ─────────────────────────────────────────────────────────────
	ln(sideLabel("MODEL", inner))
	modelID := ""
	if m.application != nil {
		modelID = string(m.application.CoderAgent.Model().ID)
	}
	display := modelID
	if len([]rune(display)) > inner {
		runes := []rune(display)
		display = string(runes[:inner-1]) + "…"
	}
	ln(styleOnSurface.Render(display))
	// "via Provider" hint in tertiary cyan
	if m2, ok := models.SupportedModels[models.ModelID(modelID)]; ok {
		if prov := string(m2.Provider); prov != "" {
			ln(styleTertiary.Render("via " + prov))
		}
	}
	gap()

	// ── Stats ─────────────────────────────────────────────────────────────
	ln(sideLabel("STATS", inner))
	totalTok := m.sess.PromptTokens + m.sess.CompletionTokens
	tokStr := "—"
	if totalTok > 0 {
		tokStr = fmt.Sprintf("~%dk", totalTok/1000)
	}
	costStr := fmt.Sprintf("$%.2f", m.totalCost)
	// Two-column rows: label left, value right
	ln(sideKV("Tokens", tokStr, inner))
	ln(sideKV("Cost", costStr, inner))
	gap()

	// ── Skills ────────────────────────────────────────────────────────────
	ln(sideLabel("SKILLS", inner))
	if len(m.skillCategories) == 0 {
		ln(styleDim.Render("None"))
	} else {
		totalSkills := 0
		for _, cat := range m.skillCategories {
			totalSkills += len(cat.Skills)
		}
		// Show total count header
		ln(styleVariant.Render(fmt.Sprintf("%d skills in %d categories", totalSkills, len(m.skillCategories))))
		for _, cat := range m.skillCategories {
			// Category line: "● category-name (N)"
			catLabel := skills.DisplayName(cat.Name)
			countStr := fmt.Sprintf("(%d)", len(cat.Skills))
			catLine := styleTertiary.Render("● ") + styleOnSurface.Render(catLabel) + " " + styleDim.Render(countStr)
			ln(catLine)
		}
	}
	gap()

	// ── LSPs ──────────────────────────────────────────────────────────────
	ln(sideLabel("LSPS", inner))
	if m.application == nil || len(m.application.LSPClients) == 0 {
		ln(styleDim.Render("None"))
	} else {
		for name := range m.application.LSPClients {
			ln(styleSuccess.Render("●") + " " + styleVariant.Render(name))
		}
	}
	gap()

	// ── MCPs ──────────────────────────────────────────────────────────────
	ln(sideLabel("MCPS", inner))
	mcpEntries := mcpman.Default().All()
	if len(mcpEntries) == 0 {
		ln(styleDim.Render("None"))
	} else {
		for _, e := range mcpEntries {
			dot := statusIcon(e.Status, e.Enabled)
			label := styleVariant.Render(e.Name)
			extra := ""
			if e.ToolsN >= 0 {
				extra = " " + styleDim.Render(fmt.Sprintf("%d tools", e.ToolsN))
			} else if !e.Enabled {
				extra = " " + styleDim.Render("(disabled)")
			}
			ln(dot + " " + label + extra)
		}
	}
	gap()

	// ── Tools ─────────────────────────────────────────────────────────────
		ln(sideLabel("TOOLS", inner))
		toolsList := m.application.CoderAgent.Tools()
		if len(toolsList) == 0 {
			ln(styleDim.Render("None"))
		} else {
			// Render at most ~6 rows to stay within sidebar height; show
			// "(+N more)" suffix if truncated.
			const maxRows = 6
			shown := toolsList
			extra := 0
			if len(toolsList) > maxRows {
				shown = toolsList[:maxRows]
				extra = len(toolsList) - maxRows
			}
			for _, t := range shown {
				name := t.Info().Name
				if len(name) > inner {
					r := []rune(name)
					name = string(r[:inner-1]) + "…"
				}
				ln(styleTertiary.Render("●") + " " + styleOnSurface.Render(name))
			}
			if extra > 0 {
				ln(styleDim.Render(fmt.Sprintf("(+%d more)", extra)))
			}
		}
		gap()

	// ── Modified Files ────────────────────────────────────────────────────
	ln(sideLabel("MODIFIED FILES", inner))
	if len(m.modifiedFiles) == 0 {
		ln(styleDim.Render("None"))
	} else {
		for _, path := range m.modifiedFiles {
			base := filepath.Base(path)
			if len([]rune(base)) > inner-2 {
				r := []rune(base)
				base = string(r[:inner-3]) + "…"
			}
			ln(styleWarning.Render("●") + " " + styleMuted.Render(base))
		}
	}
	gap()

	// ── Session ───────────────────────────────────────────────────────────
	ln(sideLabel("SESSION", inner))
	title := m.sess.Title
	if title == "" {
		title = "New Session"
	}
	if len([]rune(title)) > inner {
		runes := []rune(title)
		title = string(runes[:inner-1]) + "…"
	}
	ln(styleVariant.Render(title))
	gap()

	// ── Status (busy indicator only) ─────────────────────────────────────
	if m.busy {
		ln(styleDim.Render(strings.Repeat("─", inner)))
		ln(styleWarning.Render("⋯ " + m.status))
	}

	// Render sidebar at full terminal height, top-aligned.
	rendered := styleSidebar.
		Width(sidebarWidth).
		Height(m.height).
		AlignVertical(lipgloss.Top).
		Render(b.String())
	lines := strings.Split(rendered, "\n")
	if len(lines) > m.height {
		lines = lines[:m.height]
	}
	return strings.Join(lines, "\n")
}

// sideKV renders a key/value row with the value right-aligned.
func sideKV(key, val string, width int) string {
	k := styleMuted.Render(key)
	v := styleOnSurface.Render(val)
	gap := width - lipgloss.Width(k) - lipgloss.Width(v)
	if gap < 1 {
		gap = 1
	}
	return k + strings.Repeat(" ", gap) + v
}

// ── Input ─────────────────────────────────────────────────────────────────────

func (m ChatModel) renderInput(w int) string {
	innerW := w - 4

	var content string
	var box lipgloss.Style

	if m.busy {
		content = styleDim.Render("agent is working…")
		box = styleInputIdle
	} else {
		prompt := stylePrimary.Bold(true).Render("> ")
		if m.input == "" {
			// Placeholder — disappears as soon as user types
			placeholder := styleDim.Render("Type a message to start…")
			content = prompt + placeholder
		} else {
			before := m.input[:m.cursor]
			after  := m.input[m.cursor:]
			cur    := styleOnSurface.Render("█")
			content = prompt + before + cur + after
		}
		box = styleInputActive
	}
	return box.Width(innerW).Render(content)
}

// ── Footer ────────────────────────────────────────────────────────────────────

func (m ChatModel) renderFooter(w int) string {
	// Key in secondary lavender, description in dim
	kb := func(key, desc string) string {
		return styleSecondary.Render(key) + styleDim.Render(" "+desc)
	}
	cmd := func(c string) string {
		return styleDim.Render(c)
	}
	sep := styleDim.Render("  ·  ")

	hints := []string{
		kb("tab", "focus chat"),
		kb("ctrl+l", "new session"),
		kb("ctrl+c", "quit"),
		cmd("/  commands"),
		cmd("/help"),
	}
	if m.busy {
		hints = append(hints, kb("ctrl+g", "cancel"))
	}
	return styleFooter.Width(w).Render(strings.Join(hints, sep))
}

// ── Messages ──────────────────────────────────────────────────────────────────

// renderCodeBlocks splits text on ```-fenced code blocks and renders them
// in a styled box, returning a slice of pre-rendered lines to embed.
func renderCodeBlock(code, lang string, w int) string {
	header := ""
	if lang != "" {
		// lang label in tertiary cyan — matches "label-caps" style
		header = styleTertiary.Render(lang) + "\n"
	}
	blockW := w - 4
	if blockW < 10 {
		blockW = 10
	}
	return styleCodeBlock.Width(blockW).Render(header + code)
}

// codeSegment represents a plain text or code-block segment.
type codeSegment struct {
	text string
	code bool
	lang string
}

// splitCodeFences splits content into segments: plain text and code blocks.
func splitCodeFences(content string) []codeSegment {
	var segs []codeSegment
	lines := strings.Split(content, "\n")
	inCode := false
	lang := ""
	var buf []string

	for _, line := range lines {
		if !inCode && strings.HasPrefix(line, "```") {
			if len(buf) > 0 {
				segs = append(segs, codeSegment{text: strings.Join(buf, "\n"), code: false})
				buf = nil
			}
			lang = strings.TrimPrefix(line, "```")
			inCode = true
			continue
		}
		if inCode && strings.TrimSpace(line) == "```" {
			segs = append(segs, codeSegment{text: strings.Join(buf, "\n"), code: true, lang: lang})
			buf = nil
			inCode = false
			lang = ""
			continue
		}
		buf = append(buf, line)
	}
	if len(buf) > 0 {
		segs = append(segs, codeSegment{text: strings.Join(buf, "\n"), code: inCode, lang: lang})
	}
	return segs
}

// ── Welcome screen (shown when no messages yet) ───────────────────────────────

func (m ChatModel) renderWelcome(w int) string {
	var sb strings.Builder

	logoStyle := lipgloss.NewStyle().Foreground(colPinkHot).Bold(true)

	logo := ` ██████╗████████╗██████╗ ██╗      █████╗  ██████╗ ███████╗███╗   ██╗████████╗
██╔════╝╚══██╔══╝██╔══██╗██║     ██╔══██╗██╔════╝ ██╔════╝████╗  ██║╚══██╔══╝
██║        ██║   ██████╔╝██║     ███████║██║  ███╗█████╗  ██╔██╗ ██║   ██║   
██║        ██║   ██╔══██╗██║     ██╔══██║██║   ██║██╔══╝  ██║╚██╗██║   ██║   
╚██████╗   ██║   ██║  ██║███████╗██║  ██║╚██████╔╝███████╗██║ ╚████║   ██║   
 ╚═════╝   ╚═╝   ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝  ╚═══╝   ╚═╝`

	// Truncate each logo line to fit within the available width.
	// This prevents overflow that causes characters to bleed outside the viewport.
	logoLines := strings.Split(logo, "\n")
	for i, line := range logoLines {
		runes := []rune(line)
		if len(runes) > w {
			logoLines[i] = string(runes[:w])
		}
	}
	logoRendered := logoStyle.Render(strings.Join(logoLines, "\n"))

	sb.WriteString("\n")
	sb.WriteString(logoRendered + "\n\n")
	sb.WriteString(styleVariant.Render("  CRAFTED FOR HIGH PERFORMANCE |  v" + config.Version) + "\n")
	sb.WriteString(styleDim.Render("  " + strings.Repeat("┄", minInt(w-4, 70))) + "\n\n")

	sb.WriteString(lipgloss.NewStyle().Foreground(colOnSurface).Bold(true).
		Render("  Hello! How can I help you today?") + "\n\n")

	for _, h := range []struct{ icon, text string }{
		{"✦", "Write, edit, and refactor code across your project"},
		{"✦", "Run shell commands and read terminal output"},
		{"✦", "Search, grep, and navigate large codebases"},
		{"✦", "Fix bugs, explain code, and generate tests"},
	} {
		sb.WriteString("  " + stylePrimary.Render(h.icon) + "  " + styleMuted.Render(h.text) + "\n")
	}
	sb.WriteString("\n")
	sb.WriteString(styleDim.Render("  " + strings.Repeat("─", minInt(w-4, 60))) + "\n")
	sb.WriteString(styleDim.Render("Power meets style. Sit back, type away, and let ctrl-agent handle the heavy lifting") + "\n")
	return sb.String()
}

func (m ChatModel) renderMessages() string {
	chatW := m.width - sidebarWidth - 1
	contentW := chatW - 4
	if contentW < 20 {
		contentW = 20
	}

	if len(m.messages) == 0 {
		return m.renderWelcome(contentW)
	}

	var sb strings.Builder
	for _, msg := range m.messages {
		switch msg.Role {

		case "user":
			sb.WriteString("\n")
			// "you" label in primary pink
			sb.WriteString(stylePrimary.Bold(true).Render("you") + "\n")
			sb.WriteString(styleUserBubble.Width(contentW).MaxWidth(contentW).Render(msg.Content) + "\n")

		case "assistant":
			sb.WriteString("\n")
			// "ctrl-agent" label in secondary lavender
			sb.WriteString(styleSecondary.Bold(true).Render("ctrl-agent") + "\n")
			if msg.Content == "" {
				sb.WriteString(styleAssistBubble.Width(contentW).Render(styleDim.Render("▋")) + "\n")
				continue
			}
			segs := splitCodeFences(msg.Content)
			var parts []string
			for _, seg := range segs {
				if seg.code {
					parts = append(parts, renderCodeBlock(seg.text, seg.lang, contentW))
				} else if strings.TrimSpace(seg.text) != "" {
					parts = append(parts, seg.text)
				}
			}
			sb.WriteString(styleAssistBubble.Width(contentW).MaxWidth(contentW).Render(strings.Join(parts, "\n")) + "\n")

		case "tool":
			line := msg.Content
			runes := []rune(line)
			if len(runes) > contentW-2 {
				line = string(runes[:contentW-5]) + "…"
			}
			sb.WriteString(styleToolLine.Render("  " + line) + "\n")

		case "error":
			line := msg.Content
			runes := []rune(line)
			if len(runes) > contentW-4 {
				line = string(runes[:contentW-7]) + "…"
			}
			sb.WriteString(styleErrorLine.Render("  ✗ " + line) + "\n")
		}
	}
	return sb.String()
}

// ── Layout helpers ────────────────────────────────────────────────────────────

func (m ChatModel) resize() ChatModel {
	chatW := m.width - sidebarWidth - 1
	chatH := m.height - verticalChrome
	if chatW < 10 {
		chatW = 10
	}
	if chatH < 1 {
		chatH = 1
	}
	m.viewport.Width = chatW
	m.viewport.Height = chatH
	return m.redraw()
}

// applyOverlayLayout adjusts the viewport height based on the currently
// visible overlay (palette or cmdOutput panel). Called from View() every
// render so it stays in sync regardless of which Update() path mutated
// overlay state.
//
// The palette and cmdOutput panel never appear simultaneously — when the
// palette opens the cmdOutput panel is dismissed. Whichever is visible
// claims the reserved space; the viewport shrinks accordingly so the
// total left column stays at m.height rows.
func (m ChatModel) applyOverlayLayout() ChatModel {
	chatH := m.height - verticalChrome
	if chatH < 1 {
		chatH = 1
	}
	if m.palette.open {
		chatH -= paletteReservedLines
	} else if m.cmdOutputVisible && m.cmdOutput != "" {
		// Use the dynamic panel height so it never overflows when the
		// terminal is too short to host the full reserved budget.
		chatH -= m.cmdOutputRows()
	}
	if chatH < 1 {
		chatH = 1
	}
	if m.viewport.Height != chatH {
		m.viewport.Height = chatH
		m = m.redraw()
	}
	return m
}

func (m ChatModel) redraw() ChatModel {
	m.viewport.SetContent(m.renderMessages())
	return m
}

// normaliseHeight pads or trims a rendered string to exactly `rows`
// newline-delimited lines. This keeps the left column height constant
// when panels open/close so the input box never jumps up or down.
func normaliseHeight(s string, rows int) string {
	if rows <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > rows {
		lines = lines[:rows]
	}
	for len(lines) < rows {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// prettyPath shortens a path to fit within maxW characters.
func prettyPath(path string, maxW int) string {
	r := []rune(path)
	if len(r) <= maxW {
		return path
	}
	return "…" + string(r[len(r)-(maxW-1):])
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
