---
name: v0-vercel
description: v0 by Vercel — generate production-ready React/Tailwind/Shadcn UI components from text prompts.
version: 1.0.0
author: ctrl-agent
license: proprietary
platforms: [web]
metadata:
  tags: [v0, vercel, react, tailwind, shadcn, ui, frontend]
  category: web-builders
  homepage: https://v0.dev
---

# v0 by Vercel — AI UI Component Generator

v0 generates production-quality React components with Tailwind CSS and Shadcn/UI. Output is copy-paste ready for Next.js projects.

## Quick Start

1. Go to: https://v0.dev
2. Describe the UI you want
3. Copy the generated code into your Next.js project

## Prompt Patterns

```
# Basic component
"Create a pricing table with 3 tiers — Free, Pro ($29/mo), Enterprise.
Use Shadcn cards and include a feature comparison."

# Full page
"Design a SaaS landing page with hero section, feature grid (6 items),
testimonials carousel, and CTA footer. Dark mode by default."

# Dashboard
"Build an analytics dashboard with:
- KPI cards (revenue, users, churn)
- Line chart (last 30 days)
- Data table with sorting
- Sidebar navigation"

# Form
"Create a multi-step checkout form with address, payment, and confirmation steps.
Use Zod for validation and react-hook-form."
```

## Using v0 Output in Next.js

```bash
# Install dependencies (v0 tells you what's needed)
npx shadcn@latest init
npx shadcn@latest add card button badge

# Copy the component into your project
# e.g., components/pricing-table.tsx
```

## CLI Integration

```bash
# Install v0 CLI
npm install -g v0

# Generate component from CLI
v0 "Create a data table with search, filter, and export buttons"

# Deploy to Vercel preview
v0 deploy
```

## Best Practices

- Be specific about interactions ("clicking the button opens a modal")
- Mention the data shape ("each row has name, email, role, status")
- Ask for dark mode if needed ("support both light and dark")
- Iterate in v0 chat before copying — use "modify" prompts
