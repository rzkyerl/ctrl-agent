---
name: opencode
description: OpenCode — open-source terminal AI coding agent with 75+ LLM providers and TUI/WebUI.
version: 1.0.0
author: ctrl-agent
license: MIT
platforms: [linux, macos, windows]
metadata:
  tags: [opencode, terminal, tui, multi-provider, coding]
  category: terminal-cli
  homepage: https://opencode.ai
---

# OpenCode — Multi-Provider Terminal AI Agent

OpenCode is an open-source AI coding agent that runs in the terminal, supports 75+ LLM providers (including local models), and has both TUI and WebUI interfaces.

## Install

```bash
# Homebrew (macOS/Linux)
brew install sst/tap/opencode

# npm
npm install -g opencode-ai

# Windows (Scoop)
scoop install opencode
```

## Quick Start

```bash
# Start TUI (default)
opencode

# With a specific model
opencode --model anthropic/claude-3-5-sonnet-20241022

# With a local Ollama model
opencode --model ollama/qwen2.5-coder

# Non-interactive: run a single prompt
opencode -p "Fix the type errors in src/auth.ts"
```

## Config: `opencode.json`

Place in project root or `~/.config/opencode/`:

```json
{
  "$schema": "https://opencode.ai/config.schema.json",
  "model": "anthropic/claude-3-5-sonnet-20241022",
  "autoshare": false,
  "mcp": {
    "context7": {
      "type": "local",
      "command": "npx",
      "args": ["-y", "@upstash/context7-mcp@latest"]
    },
    "filesystem": {
      "type": "local",
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem@latest", "."]
    }
  }
}
```

## Key TUI Bindings

```
Enter       — send message
Ctrl+J      — new line in input
Ctrl+C      — cancel / exit
Ctrl+N      — new session
/           — command palette
```

## Bundled MCP Servers

OpenCode ships with:
- `chrome-devtools` — browser automation
- `morphllm-fast-apply` — fast file patching

Add more via `opencode.json` under `mcp:`.

## Skills Integration

OpenCode supports skills in `~/.config/opencode/skills/` — same SKILL.md format as this project.
