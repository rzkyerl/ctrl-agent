---
name: goose
description: Goose by Block — local machine automation agent for DevOps, scripting, and terminal tasks.
version: 1.0.0
author: ctrl-agent
license: MIT
platforms: [linux, macos, windows]
metadata:
  tags: [goose, devops, automation, terminal, block]
  category: terminal-cli
  homepage: https://github.com/block/goose
---

# Goose — Local Machine Automation Agent

Goose is an open-source AI agent from Block (Square) that automates local machine tasks via CLI — DevOps workflows, shell scripting, file operations, and more.

## Install

```bash
# macOS / Linux
curl -fsSL https://github.com/block/goose/releases/latest/download/install.sh | bash

# Or via pip
pip install goose-ai
```

## Quick Start

```bash
# Interactive session
goose session

# Run a single task
goose run --task "Set up a Python project with pytest and ruff in the current directory"

# With a specific provider
goose run --provider anthropic --task "Audit this codebase for security issues"
```

## Key Features

- **Local-first**: Runs entirely on your machine, no cloud agents
- **Shell toolkit**: Full access to bash/zsh/PowerShell
- **File management**: Read, write, edit, move, and search files
- **Process management**: Run commands, capture output, handle errors
- **Git integration**: Stage, commit, branch, and push
- **Extension system**: Install community extensions for new capabilities

## Configuration: `~/.config/goose/config.yaml`

```yaml
provider: anthropic
model: claude-3-5-sonnet-20241022
extensions:
  - developer    # Core dev tools (built-in)
  - computeruse  # Desktop automation (optional)
```

## Extension Commands

```bash
# List available extensions
goose extension list

# Install an extension
goose extension install computeruse

# Run with a specific extension
goose run --extension developer --task "Refactor all Python files to use dataclasses"
```

## Best Use Cases

- Automating repetitive DevOps tasks
- Setting up development environments
- Running and fixing test suites autonomously
- Batch file operations and migrations
- CI/CD pipeline debugging
