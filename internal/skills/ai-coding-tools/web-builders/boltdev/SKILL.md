---
name: boltdev
description: Bolt.new — full-stack web app builder running Node.js WebContainer in browser with instant deploy.
version: 1.0.0
author: ctrl-agent
license: proprietary
platforms: [web]
metadata:
  tags: [bolt, webcontainer, full-stack, instant-deploy, stackblitz]
  category: web-builders
  homepage: https://bolt.new
---

# Bolt.new — Instant Full-Stack App Builder

Bolt.new runs a complete Node.js environment directly in your browser (via WebContainers), no server required. Build, run, and deploy full-stack apps from a prompt.

## Quick Start

1. Go to: https://bolt.new
2. Describe your app in the prompt
3. Bolt builds it live — you can see the running app instantly
4. Deploy to Netlify with one click

## Prompt Patterns That Work Well

```
# New app
"Build a SaaS dashboard with React, Tailwind, and Supabase auth.
Include: user login, data table with pagination, and a settings page."

# Modify existing
"Add dark mode toggle to the existing app"

# Fix specific issue  
"The form validation isn't working — fix the email regex and show inline errors"

# Tech stack
"Create a REST API with Express.js, Prisma, and PostgreSQL.
Add CRUD endpoints for users and products."
```

## Stack Support

- **Frontend**: React, Vue, Svelte, vanilla JS
- **Styling**: Tailwind CSS, CSS Modules, styled-components
- **Backend**: Node.js, Express, Hono, Fastify
- **Database**: Supabase, PlanetScale, SQLite (in-memory)
- **Auth**: Supabase Auth, NextAuth, custom JWT

## Export & Sync

```bash
# Download project as zip
# Then continue locally:
npm install
npm run dev

# Or sync to GitHub directly from Bolt UI
```

## Limitations

- WebContainer: No native binaries (no Python, no C++, browser-sandboxed)
- Best for Node.js/JS projects
- For Python/Go backends: use Replit or local dev instead
