---
name: windsurf
description: Windsurf (Cascade) — AI IDE with visual Codemaps architecture view and agentic Cascade.
version: 1.0.0
author: ctrl-agent
license: proprietary
platforms: [linux, macos, windows]
metadata:
  tags: [windsurf, cascade, ide, codemaps, ai-ide]
  category: ai-ide
  homepage: https://codeium.com/windsurf
---

# Windsurf — The Agentic IDE by Codeium

Windsurf features Cascade (their AI agent), Codemaps for visual architecture, and deep context awareness across the codebase.

## Install

Download from: https://codeium.com/windsurf/download

## Key Features

### Cascade Agent
`Cmd/Ctrl+L` — Opens Cascade sidebar. Two modes:
- **Write mode**: Full agentic editing — creates files, runs commands, installs packages
- **Chat mode**: Conversational code assistance

### Codemaps
Visual architecture overview of your codebase — see how files and modules connect. Helps Cascade understand structure before making changes.

### Flow State
Windsurf tracks your editing context and proactively suggests next actions based on what you've been working on.

## Cascade Commands

```
@file.ts          — reference a file
@folder/          — reference a directory
@web <query>      — search the web
@problems         — reference current errors/warnings
```

## Rules File

Create `.windsurfrules` in project root for persistent instructions:

```
Project: E-commerce API
Stack: Node.js, TypeScript, PostgreSQL, Prisma
Style: Always use async/await, never callbacks
Testing: Write Jest tests for all business logic
```

## MCP Support

Windsurf supports MCP servers via `~/.codeium/windsurf/mcp_config.json`:

```json
{
  "mcpServers": {
    "context7": {
      "command": "npx",
      "args": ["-y", "@upstash/context7-mcp@latest"]
    }
  }
}
```
