# Contributing to ctrl-agent

Thanks for contributing! `ctrl` is a personal AI coding agent, and this guide
helps you set up a working environment, find your way around, and get changes
merged.

## Table of contents

- [Development environment](#development-environment)
- [Project layout](#project-layout)
- [Workflow](#workflow)
- [Testing](#testing)
- [Style & conventions](#style--conventions)
- [Creating a PR](#creating-a-pr)

## Development environment

Requirements:

- **Go 1.24+** — check with `go version`. Install from <https://go.dev/dl/>
  or, on Windows, `winget install --id GoLang.Go --exact`.
- **Git** with a fork of the repository. The upstream remote is
  <https://github.com/rzkyerl/ctrl-agent>.

First-time setup:

```sh
git clone https://github.com/rzkyerl/ctrl-agent
cd ctrl-agent
go mod tidy          # resolve dependencies
go build -o ctrl .   # produces ./ctrl (or ./ctrl.exe on Windows)
go test ./...        # verify the toolchain works
```

## Project layout

| Path | Responsibility |
|------|----------------|
| `cmd/root.go` | Cobra root command, flag parsing, setup wizard, TUI/non-interactive dispatch |
| `internal/app` | Root `App` object wiring sessions, messages, history, permissions, LSP |
| `internal/config` | Config singleton (`~/.ctrl.json` + project overrides) |
| `internal/db` | SQLite persistence, goose migrations, generated query layer |
| `internal/llm/provider` | Provider adapters (Anthropic, OpenAI, Gemini, Copilot, Bedrock, ...) |
| `internal/llm/models` | Model catalog |
| `internal/llm/agent` | Multi-agent layer (coder/summarizer/task/title) |
| `internal/llm/tools` | Agent tools (`bash`, `edit`, `grep`, `fetch`, ...) |
| `internal/llm/prompt` | System prompt construction |
| `internal/tui` | Bubble Tea UI, themes, slash commands, setup wizard |
| `internal/lsp` | Language Server Protocol client + diagnostics watcher |
| `internal/skills` | Embedded `SKILL.md` catalog |
| `internal/mcpman` | Runtime MCP server management |
| `internal/setup` | First-run provider/model wizard logic |

## Workflow

1. Fork and clone the repository, then keep it up to date:

   ```sh
   git remote add upstream https://github.com/rzkyerl/ctrl-agent
   git fetch upstream
   ```

2. Create a branch off `main` with a descriptive name:

   ```sh
   git checkout -b fix/bash-on-windows
   ```

3. Make your change. Keep it scoped — one logical change per PR.

4. Verify locally:

   ```sh
   make check    # gofmt + go vet + build + test
   ```

   The equivalent raw commands are `gofmt -l .`, `go vet ./...`,
   `go build ./...`, and `go test ./...`.

5. Commit with a conventional message, e.g.:

   ```
   fix(tools): quote arguments passed to the shell tool
   ```

6. Push and open a PR against `main` describing the change and how it was
   verified.

## Testing

Tests use only the Go standard library (`testing`). Test files:

- `internal/llm/prompt/prompt_test.go`
- `internal/llm/provider/mock_test.go` (uses the mock provider in `mock.go`)
- `internal/tui/theme/theme_test.go`

```sh
go test ./...            # all tests
go test ./internal/llm/provider -run TestName -v   # single test
```

Run `go vet ./...` before pushing — the CI pipeline runs it too.

## Style & conventions

- **Formatting:** `gofmt` is mandatory and enforced in CI. Run
  `gofmt -w <files>` (or `make fmt`) before finishing. Line endings are LF —
  enforced via `.gitattributes`.
- **No external test frameworks.** Keep using `testing`, `t.Fatal`/`t.Run`,
  etc.
- **Config access:** read config through the `internal/config` singleton
  (`config.Get()`), never viper directly outside that package.
- **Logging:** use `log/slog` via `internal/logging`. Library packages must
  not print to stdout — it corrupts the TUI.
- **SQL changes:** migrations go in `internal/db/migrations`; if you touch the
  query layer you must regenerate the `*.sql.go` files (see notes in
  `internal/db/`).
- **Dependencies:** don't add new dependencies unless truly necessary.
  `go mod tidy` must stay clean (`git diff` on `go.mod`/`go.sum` should be
  minimal).
- **Commit hygiene:** don't commit build artifacts (`ctrl`, `ctrl.exe`),
  `.ctrl-agent/`, or `.log` files — they are gitignored. Never commit API keys
  or `~/.ctrl.json`.

## Creating a PR

- Base branch: `main`.
- Title follows conventional commits (`feat:`, `fix:`, `docs:`, `chore:`,
  `refactor:`, `test:`).
- Describe what changed and why, plus how you verified it (commands run,
  test output).
- CI runs `fmt` → `vet` → `build` → `test`. All must pass before merging.
