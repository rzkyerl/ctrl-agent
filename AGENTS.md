# AGENTS.md

Guidance for AI coding agents and human contributors working in this repository.

## Project

`ctrl` is a terminal-first personal AI coding agent (Go). It connects to LLM
providers, exposes a 15-tool toolkit (`bash`, `edit`, `grep`, `fetch`, ...) to
the model, and ships a full Bubble Tea TUI. Built on opencode conventions.

## Commands

Everything is run from the repository root. Go 1.24+ is required.

```sh
# Build
go build -o ctrl .           # binary lands in repo root (gitignored)

# Test (3 test files: prompt, provider, tui/theme)
go test ./...

# Vet + format check
go vet ./...
gofmt -l .                   # must print nothing

# Dependency hygiene
go mod tidy
```

Convenience wrappers are in the `Makefile` (`make build`, `make test`,
`make lint`, `make fmt`, `make check`).

## Architecture

- `main.go` — entry point, calls `cmd.Execute()`.
- `cmd/root.go` — cobra root command: flags, config load, first-run setup
  wizard, gateway health probe, non-interactive (`-p`) vs TUI dispatch.
- `internal/app` — root application object wiring services together
  (sessions, messages, history, permissions, LSP clients).
- `internal/config` — viper-based config singleton (global `~/.ctrl.json` +
  project overrides), providers, agents, MCP servers, theme.
- `internal/db` — SQLite persistence (ncruces/go-sqlite3), goose migrations,
  generated query layer (`*.sql.go`).
- `internal/llm` — provider adapters (`provider`), model catalog (`models`),
  multi-agent layer (`agent`: coder/summarizer/task/title), agent tools
  (`tools`: bash, edit, grep, ...), prompt/system-prompt construction.
- `internal/tui` — Bubble Tea UI, theme manager, slash commands, setup wizard.
- `internal/lsp` — Language Server Protocol client + watcher for diagnostics.
- `internal/skills` — embedded `SKILL.md` catalog (`go:embed`).
- `internal/mcpman` — runtime MCP server management.
- `internal/setup` — first-run provider/model setup wizard logic.

## Conventions

- `gofmt` formatting is mandatory; CI fails on unformatted files. Always run
  `gofmt -w` before finishing a change. Line endings are LF (see
  `.gitattributes`).
- Follow the existing package layout — new code goes under `internal/<pkg>`.
- Logging uses `log/slog` via `internal/logging`; do not print to stdout from
  library packages (it breaks the TUI).
- Config reads go through the `internal/config` singleton (`config.Get()`);
  do not read viper directly outside that package.
- SQL changes: put migrations in `internal/db/migrations`; the query layer is
  generated — run the goose/gen workflow if you change queries (see
  `internal/db/` README notes in code comments).
- Tests: Go stdlib `testing` only — no external test framework. Mock provider
  lives at `internal/llm/provider/mock.go`.
- Keep new dependencies out unless truly needed; `go mod tidy` must stay clean.

## Verification

Before finishing any change, run: `make check` (fmt + vet + build + test).
The full suite must pass.
