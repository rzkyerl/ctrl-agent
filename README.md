```
 ██████╗████████╗██████╗ ██╗      █████╗  ██████╗ ███████╗███╗   ██╗████████╗
██╔════╝╚══██╔══╝██╔══██╗██║     ██╔══██╗██╔════╝ ██╔════╝████╗  ██║╚══██╔══╝
██║        ██║   ██████╔╝██║     ███████║██║  ███╗█████╗  ██╔██╗ ██║   ██║   
██║        ██║   ██╔══██╗██║     ██╔══██║██║   ██║██╔══╝  ██║╚██╗██║   ██║   
╚██████╗   ██║   ██║  ██║███████╗██║  ██║╚██████╔╝███████╗██║ ╚████║   ██║   
 ╚═════╝   ╚═╝   ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝  ╚═══╝   ╚═╝   
```
> Personal AI coding agent for the terminal — built on [opencode](https://github.com/opencode-ai/opencode)

---

## Overview

`ctrl` is a terminal-first AI coding agent with a full TUI. It connects to the LLM of your choice and gives it a powerful toolkit — shell access, file editing, LSP diagnostics, web fetch, code search, and more — so it can autonomously work through real engineering tasks while you stay in the loop.

---

## Features

### 🤖 Agent & Tools
- **15 built-in tools** — `bash`, `view`, `read`, `edit`, `write`, `patch`, `grep`, `glob`, `ls`, `fetch`, `sourcegraph`, `think`, `todo`, `agent`, `diagnostics`
- **Multi-agent architecture** — dedicated `coder`, `summarizer`, `task`, and `title` agents
- **Sub-agent spawning** — `agent` tool launches a read-only sub-agent for parallel research
- **Visible reasoning** — `think` tool shows the agent's scratchpad in real time
- **Per-session todo list** — `todo` tool tracks tasks across a session

### 💬 Interface
- **Full TUI** — split-pane layout with chat, sidebar (model info, cost, modified files), and a neon terminal palette
- **Streaming output** with glamour markdown and syntax-highlighted code blocks
- **Theme switching** — runtime palette changes via `/theme`, persisted to config
- **Non-interactive mode** — `ctrl -p "..."` for scripts and CI pipelines

### 🔧 Integrations
- **MCP support** — add, remove, enable, and ping MCP servers at runtime without restarting
- **LSP integration** — real-time diagnostics after file edits via any language server
- **Skills system** — drop `SKILL.md` files into `skills/` and load them with `/skill <name>`
- **Context compaction** — auto or manual summarization keeps long sessions within context limits
- **Session history** — all sessions persisted in SQLite (`.ctrl-agent/`)

---

## Install

```bash
go install github.com/rzkyerl/ctrl-agent@latest
```

Or build from source:

```bash
git clone https://github.com/rzkyerl/ctrl-agent
cd ctrl-agent
go build -o ctrl .
```

---

## Quick start

```bash
# Launch interactive TUI (runs setup wizard on first use)
ctrl

# Set a specific working directory
ctrl -c /path/to/project

# One-shot prompt — no TUI
ctrl -p "refactor error handling in ./cmd"

# Quiet output (useful in CI)
ctrl -p "add tests for auth.go" -q

# Debug logging
ctrl -d
```

On first run a setup wizard walks through provider selection and API key entry. Credentials are saved to `~/.ctrl.json`.

---

## TUI commands

| Command | Description |
|---------|-------------|
| `/new` | Start a new session |
| `/sessions` | List all sessions |
| `/session <n\|id>` | Switch to a session |
| `/compact` | Summarize and compact context |
| `/model [id]` | Show or switch the active model |
| `/provider` | Show current provider info |
| `/theme [name]` | List or switch UI theme |
| `/skill [name]` | List or activate a skill |
| `/tools` | List active tools |
| `/mcp …` | MCP server management |
| `/help` | Show all commands |
| `/exit` | Quit |

**Keyboard shortcuts**

| Key | Action |
|-----|--------|
| `Ctrl+G` | Cancel in-flight request |
| `Ctrl+L` | New session |
| `Ctrl+U` | Clear input |
| `Tab` | Toggle sidebar focus |
| `PgUp / PgDn` | Scroll chat |

---

## MCP support

MCP servers can be managed live from inside the TUI — no restart needed.

```
/mcp list                           show all configured servers + status
/mcp add <name> stdio <cmd> [args]  add a stdio server
/mcp add <name> sse <url>           add an SSE/HTTP server
/mcp remove <name>                  remove a user-added server
/mcp enable <name>                  enable a disabled server
/mcp disable <name>                 disable a server (keeps config)
/mcp ping [name]                    check connectivity (one or all)
/mcp tools [name]                   list tools from a server (one or all)
/mcp preset                         browse curated preset catalog
/mcp preset <name>                  install a preset server
```

Static servers can also be declared in `~/.ctrl.json` under `mcpServers`. Both `stdio` and `SSE` transports are supported.

---

## Configuration

| Location | Purpose |
|----------|---------|
| `~/.ctrl.json` | Global config |
| `.ctrl.json` (project root) | Project overrides — merged on top of global |
| `$XDG_CONFIG_HOME/ctrl/` | XDG base dir alternative |

```jsonc
{
  // Per-agent model selection
  "agents": {
    "coder":      { "model": "claude-sonnet-4-5", "maxTokens": 8000 },
    "summarizer": { "model": "claude-sonnet-4-5" },
    "task":       { "model": "claude-3-5-haiku-latest" },
    "title":      { "model": "claude-3-5-haiku-latest" }
  },

  // Provider credentials & options
  "providers": {
    "anthropic": { "apiKey": "sk-ant-..." },
    "openai":    { "apiKey": "sk-..." },
    // Local / custom OpenAI-compatible server
    "custom": {
      "baseURL": "http://localhost:11434/v1",
      "apiKey": "ollama",
      "disableStreamUsage": true   // auto-set for localhost URLs
    }
  },

  // Static MCP servers (can also be added at runtime via /mcp add)
  "mcpServers": {
    "brave-search": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-brave-search"],
      "env": ["BRAVE_API_KEY=..."],
      "type": "stdio"
    },
    "remote": {
      "url": "https://mcp.example.com/sse",
      "type": "sse",
      "headers": { "Authorization": "Bearer ..." }
    }
  },

  // Language servers for LSP diagnostics
  "lsp": {
    "typescript": { "command": "typescript-language-server", "args": ["--stdio"] },
    "go":         { "command": "gopls" }
  },

  "shell":        { "path": "/bin/bash", "args": ["-l"] },
  "autoCompact":  true,
  "theme":        "catppuccin-mocha",
  "debug":        false,

  // Files automatically injected into the system prompt
  "contextPaths": [
    "ctrl-agent.md",
    "ctrl-agent.local.md",
    "CLAUDE.md",
    ".cursorrules",
    ".github/copilot-instructions.md"
  ]
}
```

> **Tip:** `disableStreamUsage` is auto-detected as `true` for `localhost` base URLs. Set it manually for remote servers that don't support `stream_options` (Hermes, LM Studio, etc.).

---

## Supported providers

| Provider | Env var | Notes |
|----------|---------|-------|
| **Anthropic** | `ANTHROPIC_API_KEY` | Claude 3–4 family |
| **OpenAI** | `OPENAI_API_KEY` | GPT-4.1, o-series |
| **Google Gemini** | `GEMINI_API_KEY` | Gemini 2.0 / 2.5 |
| **OpenRouter** | `OPENROUTER_API_KEY` | Route to any model |
| **9router** | `NINEROUTER_API_KEY` | Multi-model router |
| **GitHub Copilot** | OAuth via `gh` CLI | No API key needed |
| **xAI** | `XAI_API_KEY` | Grok-3 family |
| **Groq** | `GROQ_API_KEY` | Llama, Qwen, DeepSeek |
| **AWS Bedrock** | `AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY` | Claude via SigV4 |
| **Azure OpenAI** | `AZURE_OPENAI_ENDPOINT` | GPT-4.1 / o-series |
| **Google Vertex AI** | GCP Application Default Credentials | Gemini 2.5 |
| **Local / Custom** | — | Any OpenAI-compatible endpoint via `baseURL` |

The first recognized environment variable is automatically used as the default provider during setup.

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for environment setup, project layout,
workflow, and conventions. Requirements: Go 1.24+, `gofmt` formatting (CI
enforced), and `go vet`/`go test` must pass.

```sh
make check   # gofmt + vet + build + test
```

---

## License

MIT
