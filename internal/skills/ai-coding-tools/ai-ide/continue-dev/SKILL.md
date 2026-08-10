---
name: continue-dev
description: Continue.dev — open-source VS Code / JetBrains extension connecting your IDE to any LLM including local models.
version: 1.0.0
author: ctrl-agent
license: MIT
platforms: [linux, macos, windows]
metadata:
  tags: [continue, vscode, jetbrains, local-models, ollama, open-source]
  category: ai-ide
  homepage: https://continue.dev
---

# Continue.dev — Open-Source IDE AI Extension

Continue is the best open-source option for connecting VS Code or JetBrains to any LLM — including local Ollama/LM Studio models.

## Install

- VS Code: Search "Continue" in Extensions marketplace
- JetBrains: Search "Continue" in Plugins marketplace
- Or: https://continue.dev/docs/getting-started

## Config: `~/.continue/config.json`

```json
{
  "models": [
    {
      "title": "Claude 3.5 Sonnet",
      "provider": "anthropic",
      "model": "claude-3-5-sonnet-20241022",
      "apiKey": "YOUR_API_KEY"
    },
    {
      "title": "Qwen 2.5 Coder (Local)",
      "provider": "ollama",
      "model": "qwen2.5-coder:32b"
    },
    {
      "title": "GPT-4o",
      "provider": "openai",
      "model": "gpt-4o",
      "apiKey": "YOUR_API_KEY"
    }
  ],
  "tabAutocompleteModel": {
    "title": "Starcoder2",
    "provider": "ollama",
    "model": "starcoder2:3b"
  },
  "contextProviders": [
    { "name": "code" },
    { "name": "docs" },
    { "name": "diff" },
    { "name": "terminal" },
    { "name": "problems" },
    { "name": "folder" },
    { "name": "codebase" }
  ],
  "slashCommands": [
    { "name": "edit", "description": "Edit code in context window" },
    { "name": "comment", "description": "Write comments for code" },
    { "name": "share", "description": "Export conversation as markdown" },
    { "name": "cmd", "description": "Generate terminal command" },
    { "name": "commit", "description": "Generate commit message" }
  ]
}
```

## Key Shortcuts (VS Code)

```
Cmd/Ctrl+I      — inline edit (highlight code first)
Cmd/Ctrl+L      — add selection to chat
Cmd/Ctrl+Shift+L — add whole file to chat
Tab             — accept autocomplete suggestion
```

## Local Models with Ollama

```bash
# Pull a code model
ollama pull qwen2.5-coder:32b
ollama pull codellama:34b
ollama pull deepseek-coder-v2:16b

# For autocomplete (fast, small)
ollama pull starcoder2:3b
ollama pull deepseek-coder:1.3b
```

Then reference in config as `provider: "ollama"`.
