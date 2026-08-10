---
name: coderabbit
description: CodeRabbit — AI-powered automated code review for GitHub and GitLab pull requests.
version: 1.0.0
author: ctrl-agent
license: proprietary
platforms: [web]
metadata:
  tags: [coderabbit, code-review, github, gitlab, pr, automated]
  category: autonomous-agents
  homepage: https://coderabbit.ai
---

# CodeRabbit — AI Code Review

CodeRabbit automatically reviews every pull request on GitHub or GitLab, providing line-by-line feedback, summaries, and security analysis.

## Setup

1. Install the GitHub App: https://github.com/apps/coderabbitai
2. Or GitLab: https://docs.coderabbit.ai/integrations/self-hosted-gitlab

Free tier available for open-source repositories.

## Config: `.coderabbit.yaml`

Place in repo root to customize review behavior:

```yaml
language: "en-US"
reviews:
  profile: "chill"         # chill | assertive
  request_changes_workflow: false
  high_level_summary: true
  poem: false
  review_status: true
  collapse_walkthrough: false
  auto_review:
    enabled: true
    ignore_title_keywords:
      - "WIP"
      - "draft"
    drafts: false
    base_branches:
      - "main"
      - "develop"
chat:
  auto_reply: true
```

## Chat Commands (in PR comments)

```
@coderabbitai review             — trigger manual review
@coderabbitai summary            — generate PR summary
@coderabbitai generate docstrings — add docstrings to changed code
@coderabbitai resolve            — mark review comment as resolved
@coderabbitai pause              — pause reviews on this PR
@coderabbitai help               — show available commands
```

## Integration Pattern

When working on PRs from ctrl-agent:
1. Push your changes to a feature branch
2. Open a draft PR — CodeRabbit reviews automatically
3. Address CodeRabbit's comments before marking ready for review
4. Use `@coderabbitai resolve` after addressing each comment
