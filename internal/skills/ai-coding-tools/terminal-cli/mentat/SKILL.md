---
name: mentat
description: Mentat — AI coding assistant that modifies repositories directly through the terminal.
version: 1.0.0
author: ctrl-agent
license: MIT
platforms: [linux, macos, windows]
metadata:
  tags: [mentat, terminal, repository, coding]
  category: terminal-cli
  homepage: https://github.com/AbanteAI/mentat
---

# Mentat — Terminal Repository Assistant

Mentat coordinates edits across multiple files and understands the full context of your codebase.

## Install

```bash
pip install mentat
```

## Quick Start

```bash
# Start in current repo
mentat

# Include specific files
mentat src/main.py src/utils.py

# With a glob pattern
mentat "src/**/*.py"
```

## Key Behaviors

- Reads and understands your entire codebase context
- Makes coordinated multi-file edits in a single response
- Shows diffs before applying changes
- Confirms before writing each change

## Use Cases

- Large refactors across many files
- Adding a feature that touches multiple modules
- Understanding and explaining complex codebases
