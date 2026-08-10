package render

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/rzkyerl/ctrl-agent/internal/session"
)

var (
	colorPrimary = lipgloss.Color("7")
	colorMuted   = lipgloss.Color("8")
	colorAccent  = lipgloss.Color("6")
	colorError   = lipgloss.Color("1")
	colorSuccess = lipgloss.Color("2")
	colorThink   = lipgloss.Color("3")

	stylePrompt = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleBanner = lipgloss.NewStyle().Foreground(colorPrimary).Bold(true)
	styleError  = lipgloss.NewStyle().Foreground(colorError).Bold(true)
	styleInfo   = lipgloss.NewStyle().Foreground(colorMuted)
	styleThink  = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorThink).
			Padding(0, 1).
			Foreground(colorThink)
	styleSession = lipgloss.NewStyle().Foreground(colorMuted)
)

type Renderer struct {
	gr          *glamour.TermRenderer
	lastContent string
}

func New() *Renderer {
	gr, _ := glamour.NewTermRenderer(
		glamour.WithStylePath("notty"),
		glamour.WithWordWrap(100),
	)
	return &Renderer{gr: gr}
}

func (r *Renderer) PrintBanner() {
	fmt.Println(styleBanner.Render("\n  ctrl-agent v0.1.0"))
	fmt.Println(styleInfo.Render("  /exit · /new · /sessions\n"))
}

func (r *Renderer) ReadInput() (string, error) {
	fmt.Print(stylePrompt.Render("› "))
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", fmt.Errorf("EOF")
	}
	return strings.TrimSpace(scanner.Text()), nil
}

func (r *Renderer) StreamContent(content string) {
	if content == r.lastContent {
		return
	}
	delta := content
	if strings.HasPrefix(content, r.lastContent) {
		delta = content[len(r.lastContent):]
	}
	r.lastContent = content
	if delta == "" || strings.Contains(delta, "<think>") {
		return
	}
	fmt.Print(delta)
}

func (r *Renderer) PrintResponse(content string) {
	r.lastContent = ""
	if content == "" {
		return
	}
	thinkContent, mainContent := extractThinkBlocks(content)
	if thinkContent != "" {
		fmt.Println("\n" + lipgloss.NewStyle().Foreground(colorThink).Bold(true).Render("◈ Reasoning"))
		fmt.Println(styleThink.Render(thinkContent))
		fmt.Println()
	}
	if strings.TrimSpace(mainContent) == "" {
		return
	}
	out, err := r.gr.Render(mainContent)
	if err != nil {
		fmt.Println(mainContent)
		return
	}
	fmt.Print(out)
}

func (r *Renderer) PrintError(err error) {
	fmt.Println(styleError.Render("✗ " + err.Error()))
}

func (r *Renderer) PrintInfo(msg string) {
	fmt.Println(styleInfo.Render("  " + msg))
}

func (r *Renderer) PrintSuccess(msg string) {
	fmt.Println(lipgloss.NewStyle().Foreground(colorSuccess).Render("✓ " + msg))
}

func (r *Renderer) PrintSessions(sessions []session.Session) {
	if len(sessions) == 0 {
		fmt.Println(styleInfo.Render("  No sessions yet."))
		return
	}
	for i, s := range sessions {
		t := time.Unix(s.UpdatedAt, 0).Format("2006-01-02 15:04")
		line := fmt.Sprintf("  %d. %-40s %s  $%.4f", i+1, s.Title, t, s.Cost)
		fmt.Println(styleSession.Render(line))
	}
}

func extractThinkBlocks(content string) (think, main string) {
	var thinks []string
	rest := content
	for {
		s := strings.Index(rest, "<think>")
		if s == -1 {
			break
		}
		e := strings.Index(rest, "</think>")
		if e == -1 {
			thinks = append(thinks, strings.TrimSpace(rest[s+7:]))
			rest = rest[:s]
			break
		}
		thinks = append(thinks, strings.TrimSpace(rest[s+7:e]))
		rest = rest[:s] + rest[e+8:]
	}
	return strings.Join(thinks, "\n\n"), strings.TrimSpace(rest)
}
