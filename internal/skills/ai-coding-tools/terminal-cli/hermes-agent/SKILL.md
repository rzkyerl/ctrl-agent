---
name: hermes-agent
description: Hermes Agent by NousResearch — self-improving agent that writes new skills and connects to 15+ chat apps.
version: 1.0.0
author: ctrl-agent
license: MIT
platforms: [linux, macos, windows]
metadata:
  tags: [hermes, nousresearch, self-improving, skills, mcp]
  category: terminal-cli
  homepage: https://github.com/NousResearch/hermes-agent
---

# Hermes Agent — Self-Improving AI Agent

Hermes is an AI agent from NousResearch that learns from experience, writes new skills, connects to chat apps (Telegram, Discord, iMessage, etc.), and has a native MCP client.

## Install

```bash
# Requires Python 3.11+
pip install hermes-agent

# Or from source
git clone https://github.com/NousResearch/hermes-agent
cd hermes-agent
pip install -e ".[all]"
```

## Quick Start

```bash
# First-time setup (sets up LLM provider, data directory)
hermes setup

# Start interactive CLI
hermes chat

# Run a task
hermes run "Analyze this codebase and create a refactoring plan"

# Start web UI
hermes serve
```

## Config: `~/.hermes/config.yaml`

```yaml
llm:
  provider: anthropic
  model: claude-3-5-sonnet-20241022

# MCP servers (native client)
mcp_servers:
  context7:
    command: npx
    args: ["-y", "@upstash/context7-mcp@latest"]
  github:
    command: npx
    args: ["-y", "@modelcontextprotocol/server-github"]
    env:
      GITHUB_PERSONAL_ACCESS_TOKEN: ${GITHUB_TOKEN}
  filesystem:
    command: npx
    args: ["-y", "@modelcontextprotocol/server-filesystem", "."]
```

## Skills System

Hermes learns new skills and stores them in `~/.hermes/skills/`. Skills are SKILL.md files — same format as ctrl-agent's skills directory.

```bash
# List available skills
hermes skills list

# Use a specific skill
hermes chat --skill plan
```

## Self-Improvement Loop

When Hermes can't complete a task, it:
1. Identifies the gap in capability
2. Writes a new skill (SKILL.md) to address it
3. Uses the new skill immediately
4. Improves the skill based on results

## Chat Integrations (Gateway)

```bash
# Start the multi-channel gateway
hermes gateway start

# Available channels (configure in ~/.hermes/gateway.yaml):
# - Telegram
# - Discord
# - Slack
# - iMessage (macOS only)
# - WhatsApp
# - SMS (Twilio)
```

## MCP Commands (in Hermes chat)

```
/mcp list          — show registered MCP servers
/mcp reload        — reload without restart
/mcp disable <n>   — temporarily unregister
/mcp enable <n>    — bring back
```
