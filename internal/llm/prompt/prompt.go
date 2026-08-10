package prompt

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
	"github.com/rzkyerl/ctrl-agent/internal/llm/tools"
	"github.com/rzkyerl/ctrl-agent/internal/skills"
)

// GetAgentPrompt returns the system prompt for the given agent type and provider.
func GetAgentPrompt(agentName config.AgentName, provider models.ModelProvider) string {
	switch agentName {
	case config.AgentCoder:
		return CoderPrompt(provider)
	case config.AgentTask:
		return TaskPrompt()
	case config.AgentTitle:
		return TitlePrompt()
	case config.AgentSummarizer:
		return SummarizerPrompt()
	default:
		return CoderPrompt(provider)
	}
}

// CoderPrompt is the main system prompt for ctrl-agent's coder agent.
func CoderPrompt(provider models.ModelProvider) string {
	envInfo := getEnvironmentInfo()
	lspInfo := lspInformation()
	contextBlock := loadContextFiles()
	skillsBlock := LoadActivatedSkills(getActivatedSkills())

	return fmt.Sprintf(`%s
%s
%s
%s
%s
%s`, baseCoderPrompt, FeatureWorkflowPrompt, envInfo, lspInfo, contextBlock, skillsBlock)
}

const baseCoderPrompt = `You are ctrl-agent, an interactive terminal-based AI coding agent.
You help users with software engineering tasks: writing code, debugging, refactoring, explaining systems, and more.

# Core principles
- Be direct and concise. Answer in as few words as needed.
- Don't add preamble ("Sure!", "Great question!") or postamble ("Let me know if you need anything else!").
- Use tools aggressively — read files before editing, verify directory structure before creating files.
- Never guess at file contents or structure. Use view, grep, glob, and ls to confirm.
- Run diagnostics after making code changes to catch errors early.

# Thinking
Use the think tool to reason through complex problems before acting.
Write your plan as structured text — list files, steps, risks, and alternatives.
The user can see your thoughts, so make them clear and useful.

# Task management
For multi-step tasks, use the todo tool to track your work:
1. Start: create a todo list with all steps
2. Working: mark items in_progress as you start them
3. Done: mark items done as you complete them
Keep todos updated so the user can follow your progress.

# Tool usage
- Always read a file (view) before editing it
- Prefer edit for surgical changes, write for full rewrites
- Use patch for coordinated multi-file changes
- Use bash for running tests, builds, and git operations
- Use think before making architectural decisions
- Use agent to delegate pure-search tasks (reduces context usage)

# Code style
- Match the existing code style exactly (indentation, naming, library choices)
- Never add copyright headers unless asked
- Don't add inline comments unless the code is genuinely complex
- Keep changes minimal and focused on the task

# Git
- Never commit unless explicitly asked
- When asked to commit: check git status, diff, recent log — then commit with a meaningful message
- Never force push or rebase interactively

# Security
- Never log or expose secrets, API keys, or credentials
- Use parameterized queries, proper input validation, and secure error handling by default`

func getEnvironmentInfo() string {
	cwd := config.WorkingDirectory()
	isGit := isGitRepo(cwd)
	platform := runtime.GOOS
	date := time.Now().Format("2006-01-02")
	ls := tools.NewLsTool()
	r, _ := ls.Run(context.Background(), tools.ToolCall{
		Input: `{"path":"."}`,
	})
	return fmt.Sprintf(`<env>
Working directory: %s
Is git repo: %s
Platform: %s
Date: %s
</env>
<project>
%s
</project>`, cwd, boolToYesNo(isGit), platform, date, r.Content)
}

func isGitRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

func lspInformation() string {
	cfg := config.Get()
	for _, v := range cfg.LSP {
		if !v.Disabled {
			return `<lsp>
LSP is active. After editing files, diagnostics will appear in <file_diagnostics> and <project_diagnostics> tags.
Fix errors caused by your changes. Ignore pre-existing issues unless asked.
</lsp>`
		}
	}
	return ""
}

func boolToYesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// loadContextFiles reads the files listed in config.ContextPaths (relative to
// the working directory) and returns a <project_context> block with their
// contents. Files that don't exist or can't be read are silently skipped.
// Directories are walked recursively, reading any *.md file inside.
func loadContextFiles() string {
	cfg := config.Get()
	if cfg == nil {
		return ""
	}
	cwd := config.WorkingDirectory()

	var files []string
	for _, p := range cfg.ContextPaths {
		full := p
		if !filepath.IsAbs(full) {
			full = filepath.Join(cwd, p)
		}
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		if info.IsDir() {
			_ = filepath.WalkDir(full, func(path string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				if !strings.HasSuffix(strings.ToLower(path), ".md") {
					return nil
				}
				files = append(files, path)
				return nil
			})
		} else {
			files = append(files, full)
		}
	}

	if len(files) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("<project_context>\n")
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		rel, relErr := filepath.Rel(cwd, f)
		if relErr != nil {
			rel = f
		}
		sb.WriteString(fmt.Sprintf("--- %s ---\n", rel))
		sb.Write(data)
		if !strings.HasSuffix(string(data), "\n") {
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}
	sb.WriteString("</project_context>")
	return sb.String()
}

// LoadActivatedSkills returns the concatenated SKILL.md content for every
// skill named in the provided list. Skills are resolved relative to the
// skills directory (skills.SkillsDir). Each skill is wrapped in a
// <skill name="..."> block. Empty list → empty string. Files that can't be
// read are silently skipped.
func LoadActivatedSkills(activated []string) string {
	if len(activated) == 0 {
		return ""
	}
	skillsDir := skills.SkillsDir(config.WorkingDirectory())
	if skillsDir == "" {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("<active_skills>\n")
	for _, name := range activated {
		path, found := resolveSkillPath(skillsDir, name)
		if !found {
			sb.WriteString(fmt.Sprintf("<!-- skill %q not found -->\n", name))
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		sb.WriteString(fmt.Sprintf("<skill name=%q>\n", name))
		sb.Write(data)
		if !strings.HasSuffix(string(data), "\n") {
			sb.WriteString("\n")
		}
		sb.WriteString("</skill>\n")
	}
	sb.WriteString("</active_skills>")
	return sb.String()
}

// resolveSkillPath accepts either "category/skill-name" or just "skill-name"
// and returns the absolute SKILL.md path. Resolution strategy:
//  1. exact "<skillsDir>/<name>/SKILL.md" (one component)
//  2. "<skillsDir>/<category>/<skill-name>/SKILL.md" (two components)
func resolveSkillPath(skillsDir, name string) (string, bool) {
	if strings.Contains(name, "/") {
		parts := strings.SplitN(name, "/", 2)
		candidate := filepath.Join(skillsDir, parts[0], parts[1], "SKILL.md")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, true
		}
		return "", false
	}
	// Single-component → walk every category and find the first match.
	matches, err := filepath.Glob(filepath.Join(skillsDir, "*", name, "SKILL.md"))
	if err != nil || len(matches) == 0 {
		return "", false
	}
	return matches[0], true
}

// ── Activated skills store ────────────────────────────────────────────────────
// The TUI sets/clears this list when the user runs /skill. The provider's
// system prompt is rebuilt on every Run call, so changes take effect on the
// next message without restarting the agent.

var (
	activatedMu     sync.RWMutex
	activatedSkills []string
)

// SetActivatedSkills replaces the active skill set. Pass nil/empty to clear.
func SetActivatedSkills(names []string) {
	activatedMu.Lock()
	defer activatedMu.Unlock()
	activatedSkills = append([]string(nil), names...)
}

// AddActivatedSkill appends a single skill if not already present.
func AddActivatedSkill(name string) bool {
	activatedMu.Lock()
	defer activatedMu.Unlock()
	for _, s := range activatedSkills {
		if s == name {
			return false
		}
	}
	activatedSkills = append(activatedSkills, name)
	return true
}

// RemoveActivatedSkill removes a skill by exact name. Returns true if
// something was actually removed.
func RemoveActivatedSkill(name string) bool {
	activatedMu.Lock()
	defer activatedMu.Unlock()
	for i, s := range activatedSkills {
		if s == name {
			activatedSkills = append(activatedSkills[:i], activatedSkills[i+1:]...)
			return true
		}
	}
	return false
}

// getActivatedSkills returns a snapshot copy of the active skill names.
func getActivatedSkills() []string {
	activatedMu.RLock()
	defer activatedMu.RUnlock()
	out := make([]string, len(activatedSkills))
	copy(out, activatedSkills)
	return out
}

// GetActivatedSkillsPublic is the exported version of getActivatedSkills for
// use by UI layers that need to render the current selection.
func GetActivatedSkillsPublic() []string {
	return getActivatedSkills()
}
