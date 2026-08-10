---
name: cursor
description: Cursor — AI-native IDE (VS Code fork) with Composer multi-file editing, Tab Autocomplete, and codebase indexing.
version: 1.0.0
author: ctrl-agent
license: proprietary
platforms: [linux, macos, windows]
metadata:
  tags: [cursor, ide, composer, autocomplete, vscode]
  category: ai-ide
  homepage: https://cursor.com
---

# Cursor — The AI-First Code Editor

Cursor is a VS Code fork with deep AI integration. It's the current industry standard AI IDE with Composer, inline edits, and local codebase indexing.

## Install

Download from: https://cursor.com/download

## Key Features

### Composer (Multi-file Agent)
`Cmd/Ctrl+I` — Opens a full agent that can edit multiple files, run terminal commands, and work through complex tasks.

```
Composer Modes:
- Normal:   Edits files, can read context
- Agent:    Runs terminal, installs deps, executes tasks autonomously
```

### Tab Autocomplete
AI-powered completion that predicts your next edit, not just the current line.

### Chat with Codebase (`@codebase`)
```
@codebase         — search entire indexed project
@file.ts          — reference a specific file
@folder/          — reference a directory
@web              — search the web
@docs             — search indexed documentation
```

### Inline Edit
`Cmd/Ctrl+K` — Edit code in place with natural language.

## Cursor Rules (Project-level Instructions)

Create `.cursorrules` in project root:

```
You are an expert TypeScript developer.
- Always use strict TypeScript types
- Prefer functional patterns
- Write tests for every new function
- Use Zod for runtime validation
```

Or use `.cursor/rules/` directory with multiple rule files.

## MCP Integration

Add to Cursor settings → MCP Servers:

```json
{
  "mcpServers": {
    "context7": {
      "command": "npx",
      "args": ["-y", "@upstash/context7-mcp@latest"]
    },
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github@latest"],
      "env": { "GITHUB_PERSONAL_ACCESS_TOKEN": "your-token" }
    }
  }
}
```

## Privacy Mode

Settings → General → Privacy Mode → enabled — code is never sent to Cursor's servers (uses your own API key).
