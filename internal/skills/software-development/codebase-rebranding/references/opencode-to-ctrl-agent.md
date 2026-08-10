# opencode → ctrl-agent Rebrand Audit

**Session:** 2026-08-08
**User:** Building own CLI agent, forking from opencode base

## Files Requiring Changes (13 locations)

| # | File | Line | Current | Target |
|---|------|------|---------|--------|
| 1 | `internal/db/connect.go` | 26 | `opencode.db` | `ctrl-agent.db` |
| 2 | `internal/config/config.go` | 18 | `defaultDataDirectory = ".ctrl-agent"` | ✓ already correct |
| 3 | `internal/config/config.go` | 113,116,117,153 | `AppName = "ctrl"` → `.ctrl.json` | `AppName = "ctrl-agent"` → `.ctrl-agent.json` |
| 4 | `internal/config/config.go` | 118 | `CTRL_` env prefix | ✓ correct if AppName="ctrl-agent" |
| 5 | `internal/llm/tools/bash.go` | 125,126,133,134,196 | "Generated with opencode" / Co-Authored-By: opencode | "Generated with ctrl-agent" / Co-Authored-By: ctrl-agent |
| 6 | `internal/llm/tools/fetch.go` | 155 | `User-Agent: opencode/1.0` | `User-Agent: ctrl-agent/1.0` |
| 7 | `internal/llm/tools/sourcegraph.go` | 221 | `User-Agent: opencode/1.0` | `User-Agent: ctrl-agent/1.0` |
| 8 | `internal/llm/provider/provider.go` | 139 | `HTTP-Referer: opencode.ai` | `HTTP-Referer: ctrl-agent.ai` |
| 9 | `internal/llm/tools/shell/shell.go` | 152-155 | `opencode-stdout-`, `opencode-stderr-`, `opencode-status-`, `opencode-cwd-` | `ctrl-agent-stdout-`, etc. |
| 10 | `internal/llm/provider/copilot.go` | 127 | references `opencode.json` | `ctrl-agent.json` |
| 11 | `internal/diff/diff.go` | 347 | `opencode-theme` | `ctrl-agent-theme` |
| 12 | `internal/pubsub/broker.go` | 28 | comment "opencode typo" | "ctrl-agent typo" |
| 13 | `internal/fileutil/fileutil.go` | 84 | ignore `.opencode` | ignore `.ctrl-agent` |

## Module Path (go.mod)

Already updated: `module github.com/rzkyerl/ctrl-agent` ✓

## Binary Name

`cmd/root.go:20` — `Use: "ctrl"` — may want `Use: "ctrl-agent"` for consistency

## Config File Search Paths (config/config.go)

With `AppName = "ctrl-agent"`:
- `$HOME/.ctrl-agent.json`
- `$XDG_CONFIG_HOME/ctrl-agent/.ctrl-agent.json`
- `$HOME/.config/ctrl-agent/.ctrl-agent.json`

## Env Prefix

`CTRL_AGENT_` (uppercase of AppName with underscore)

## Verification Checklist

- [ ] `go build ./...` passes
- [ ] `ctrl-agent --version` shows correct name
- [ ] Config loads from `.ctrl-agent.json`
- [ ] DB creates `ctrl-agent.db` in `~/.ctrl-agent/`
- [ ] User-Agent headers show `ctrl-agent/1.0`
- [ ] Commit footers show `ctrl-agent`
- [ ] Temp files use `ctrl-agent-` prefix
- [ ] Theme name `ctrl-agent-theme`
- [ ] Ignore pattern `.ctrl-agent`