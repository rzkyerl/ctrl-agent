---
name: openhands
description: OpenHands (formerly OpenDevin) — open-source autonomous AI software development platform.
version: 1.0.0
author: ctrl-agent
license: MIT
platforms: [linux, macos, windows]
metadata:
  tags: [openhands, opendevin, autonomous, open-source, swe]
  category: autonomous-agents
  homepage: https://github.com/All-Hands-AI/OpenHands
---

# OpenHands — Open-Source AI Dev Platform

OpenHands (formerly OpenDevin) is the community-built open-source alternative to Devin. It runs agents in sandboxed Docker environments.

## Install

```bash
# Requires Docker
docker pull docker.all-hands.dev/all-hands-ai/runtime:0.39-nikolaik

# Run via Docker
docker run -it --rm \
  -e SANDBOX_RUNTIME_CONTAINER_IMAGE=docker.all-hands.dev/all-hands-ai/runtime:0.39-nikolaik \
  -e LOG_ALL_EVENTS=true \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v ~/.openhands-state:/.openhands-state \
  -p 3000:3000 \
  --add-host host.docker.internal:host-gateway \
  --name openhands-app \
  docker.all-hands.dev/all-hands-ai/openhands:0.39
```

Then open: http://localhost:3000

## Config

Set via environment or `~/.openhands/settings.json`:

```json
{
  "llm_model": "anthropic/claude-3-5-sonnet-20241022",
  "llm_api_key": "your-api-key",
  "agent": "CodeActAgent",
  "max_budget_per_task": 2.0
}
```

## Agents Available

- **CodeActAgent** (default): Executes code actions, most capable
- **BrowsingAgent**: Specializes in web-based tasks
- **ReadOnlyAgent**: Analysis only, no file writes

## Running via CLI

```bash
# Install Python package
pip install openhands-ai

# Run a task
openhands run --task "Add input validation to the registration form in src/auth/register.py"
```

## GitHub Integration

```bash
# Resolve a GitHub issue
openhands run --task "Fix issue #42 in the repo" \
  --env GITHUB_TOKEN=$GITHUB_TOKEN \
  --repo https://github.com/yourorg/yourrepo
```
