---
name: aider
description: Use Aider AI coding assistant for git-integrated code changes with automatic clean commits.
version: 1.0.0
author: ctrl-agent
license: MIT
platforms: [linux, macos, windows]
metadata:
  tags: [aider, git, coding, terminal, tdd]
  category: terminal-cli
  homepage: https://aider.chat
---

# Aider — AI Coding with Git Integration

Aider works inside your git repo, makes code changes, and automatically commits them with meaningful messages.

## Install

```bash
pip install aider-chat
# or
pipx install aider-chat
```

## Quick Start

```bash
# Start with a specific model
aider --model gpt-4o

# With Anthropic Claude
aider --model claude-3-5-sonnet-20241022

# With a local model via Ollama
aider --model ollama/qwen2.5-coder

# Edit specific files
aider src/app.py tests/test_app.py
```

## Key Commands (inside Aider session)

```
/add <file>       — add file to context
/drop <file>      — remove file from context
/diff             — show last git diff
/commit           — manually commit changes
/undo             — undo last commit
/run <cmd>        — run shell command
/test             — run configured test command
/voice            — voice input mode
/ask <question>   — ask without editing files
/architect        — plan before implementing
/clear            — clear conversation
/exit             — exit
```

## Git Integration

Aider automatically:
- Creates a git commit for every change
- Names commits with clear descriptions
- Lets you undo any change with `/undo`

```bash
# Run with auto-commit disabled
aider --no-auto-commits

# Dry-run: see what would change without applying
aider --dry-run
```

## Architect Mode (for complex tasks)

```bash
aider --architect --model claude-3-5-sonnet-20241022
```

Two-model workflow: one model plans, another implements. Best for multi-file refactors.

## Config File

Create `.aider.conf.yml` in your project root:

```yaml
model: claude-3-5-sonnet-20241022
auto-commits: true
dark-mode: true
lint-cmd: ruff check
test-cmd: pytest
```

## Use from ctrl-agent

When asked to make code changes across multiple files with automatic git tracking, instruct the agent:
> "Use aider to implement X — ensure each change gets its own git commit."
