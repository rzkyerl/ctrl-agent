---
name: devin
description: Devin by Cognition — autonomous AI Software Engineer with full VM workspace (browser, shell, editor).
version: 1.0.0
author: ctrl-agent
license: proprietary
platforms: [web]
metadata:
  tags: [devin, cognition, autonomous, swe, cloud]
  category: autonomous-agents
  homepage: https://devin.ai
---

# Devin — Autonomous AI Software Engineer

Devin is an AI software engineer that works independently in a complete VM environment — it has its own browser, shell, editor, and can run full development workflows end-to-end.

## Access

Sign up at: https://devin.ai

Devin is available via API and web interface. Enterprise tier includes Slack integration.

## Capabilities

- **Full VM workspace**: Shell, browser, code editor, file system
- **GitHub integration**: Opens PRs, implements issues, responds to code review
- **Long-horizon tasks**: Can work on tasks for hours, checking in at decision points
- **Parallel execution**: Run multiple Devin instances simultaneously
- **Slack integration**: Assign tasks via Slack (`@devin fix issue #123`)

## API Usage

```bash
# Create a task via API
curl -X POST https://api.cognition.ai/v1/sessions \
  -H "Authorization: Bearer $DEVIN_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Fix the authentication bug in src/auth/jwt.ts and add tests",
    "snapshot_id": "your-snapshot-id"
  }'
```

## Integration with ctrl-agent

When assigning work to Devin from ctrl-agent, provide:
1. **Clear scope**: Specify exact files, behavior, and acceptance criteria
2. **GitHub issue link**: Devin works best with a structured issue
3. **Test requirements**: Tell Devin what tests to write and pass

## Best Practices

- Give Devin well-defined tasks with clear acceptance criteria
- Use Devin for tasks that require multiple tool-switching cycles
- Review Devin's PRs like any human PR — it can make mistakes
- Use `snapshot_id` for consistent environments across tasks
