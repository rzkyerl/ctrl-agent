// Package mcpman — ecosystem.go
// Extended preset catalog for the AI coding ecosystem.
// Uses init() to append to PresetCatalog defined in presets.go.
package mcpman

import config "github.com/rzkyerl/ctrl-agent/internal/config"

func init() {
	PresetCatalog = append(PresetCatalog, ecosystemPresets...)
}

// ecosystemPresets contains the extended preset catalog for the AI coding
// ecosystem: AI agents, VCS, testing, monitoring, cloud, communication,
// databases, and AI services.
var ecosystemPresets = []Preset{

	// ── AI Agents ─────────────────────────────────────────────────────────

	{
		Name:        "claude-code",
		DisplayName: "Claude Code",
		Description: "Anthropic's Claude Code MCP server — agentic coding via SSE.",
		Category:    "ai-agents",
		Tags:        []string{"ai", "claude", "anthropic", "coding"},
		Server: UserServer{
			Name:    "claude-code",
			Type:    config.MCPSse,
			URL:     "https://claudecode.mcp.anthropic.com",
			Headers: map[string]string{},
		},
		Notes: "Requires an Anthropic account. Use your Anthropic API key to authenticate.",
	},
	{
		Name:        "github-copilot",
		DisplayName: "GitHub Copilot",
		Description: "GitHub Copilot MCP server — AI pair-programming over SSE.",
		Category:    "ai-agents",
		Tags:        []string{"ai", "copilot", "github", "coding"},
		Server: UserServer{
			Name: "github-copilot",
			Type: config.MCPSse,
			URL:  "https://api.githubcopilot.com/mcp",
			Headers: map[string]string{
				"Authorization": "Bearer ${GITHUB_COPILOT_TOKEN}",
			},
		},
		EnvVars: []string{"GITHUB_COPILOT_TOKEN"},
		Notes:   "Requires a GitHub Copilot subscription. Set GITHUB_COPILOT_TOKEN.",
	},

	// ── Version Control ───────────────────────────────────────────────────

	{
		Name:        "gitlab",
		DisplayName: "GitLab",
		Description: "GitLab MCP server — issues, MRs, pipelines, and repo management.",
		Category:    "version-control",
		Tags:        []string{"vcs", "gitlab", "ci"},
		Server: UserServer{
			Name:    "gitlab",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-gitlab@latest"},
			Env:     []string{"GITLAB_PERSONAL_ACCESS_TOKEN=${GITLAB_TOKEN}", "GITLAB_API_URL=${GITLAB_API_URL}"},
		},
		EnvVars: []string{"GITLAB_TOKEN", "GITLAB_API_URL"},
		Notes:   "Set GITLAB_TOKEN (Personal Access Token with api scope) and GITLAB_API_URL (e.g. https://gitlab.com/api/v4).",
	},

	// ── Testing ───────────────────────────────────────────────────────────

	{
		Name:        "puppeteer",
		DisplayName: "Puppeteer",
		Description: "Headless Chrome automation via Puppeteer — screenshots, PDFs, scraping.",
		Category:    "testing",
		Tags:        []string{"browser", "testing", "puppeteer", "automation"},
		Server: UserServer{
			Name:    "puppeteer",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-puppeteer@latest"},
		},
		Notes: "No API key required. Chromium is downloaded on first run.",
	},

	// ── Monitoring ────────────────────────────────────────────────────────

	{
		Name:        "sentry",
		DisplayName: "Sentry",
		Description: "Error tracking and performance monitoring.",
		Category:    "monitoring",
		Tags:        []string{"monitoring", "errors", "devops"},
		Server: UserServer{
			Name:    "sentry",
			Type:    config.MCPStdio,
			Command: "uvx",
			Args:    []string{"mcp-server-sentry@latest"},
			Env:     []string{"SENTRY_AUTH_TOKEN=${SENTRY_AUTH_TOKEN}"},
		},
		EnvVars: []string{"SENTRY_AUTH_TOKEN"},
		Notes:   "Get token from sentry.io → Settings → Auth Tokens.",
	},
	{
		Name:        "datadog",
		DisplayName: "Datadog",
		Description: "Metrics, logs, traces, and dashboards via the Datadog API.",
		Category:    "monitoring",
		Tags:        []string{"monitoring", "metrics", "observability", "devops"},
		Server: UserServer{
			Name:    "datadog",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@datadog/mcp-server-datadog@latest"},
			Env:     []string{"DATADOG_API_KEY=${DATADOG_API_KEY}", "DATADOG_APP_KEY=${DATADOG_APP_KEY}"},
		},
		EnvVars: []string{"DATADOG_API_KEY", "DATADOG_APP_KEY"},
		Notes:   "Get both keys from app.datadoghq.com → Organization Settings → API Keys / Application Keys.",
	},

	// ── Cloud ─────────────────────────────────────────────────────────────

	{
		Name:        "aws",
		DisplayName: "AWS (awslabs)",
		Description: "AWS services via the official awslabs MCP server — S3, Lambda, CloudFormation, and more.",
		Category:    "cloud",
		Tags:        []string{"cloud", "aws", "devops", "infrastructure"},
		Server: UserServer{
			Name:    "aws",
			Type:    config.MCPStdio,
			Command: "uvx",
			Args:    []string{"awslabs.aws-mcp-servers@latest"},
			Env:     []string{"AWS_ACCESS_KEY_ID=${AWS_ACCESS_KEY_ID}", "AWS_SECRET_ACCESS_KEY=${AWS_SECRET_ACCESS_KEY}", "AWS_DEFAULT_REGION=${AWS_DEFAULT_REGION}"},
		},
		EnvVars: []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_DEFAULT_REGION"},
		Notes:   "Configure AWS credentials via env vars or ~/.aws/credentials. Requires uv/uvx.",
	},
	{
		Name:        "cloudflare",
		DisplayName: "Cloudflare Workers",
		Description: "Manage Cloudflare Workers, KV, R2, D1, and other Cloudflare services.",
		Category:    "cloud",
		Tags:        []string{"cloud", "cloudflare", "workers", "serverless"},
		Server: UserServer{
			Name:    "cloudflare",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@cloudflare/mcp-server-cloudflare@latest"},
			Env:     []string{"CLOUDFLARE_API_TOKEN=${CLOUDFLARE_API_TOKEN}"},
		},
		EnvVars: []string{"CLOUDFLARE_API_TOKEN"},
		Notes:   "Create an API token at dash.cloudflare.com → My Profile → API Tokens.",
	},
	{
		Name:        "vercel",
		DisplayName: "Vercel",
		Description: "Manage Vercel deployments, projects, domains, and environment variables.",
		Category:    "cloud",
		Tags:        []string{"cloud", "vercel", "deployments", "serverless"},
		Server: UserServer{
			Name:    "vercel",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@vercel/mcp-adapter@latest"},
			Env:     []string{"VERCEL_TOKEN=${VERCEL_TOKEN}"},
		},
		EnvVars: []string{"VERCEL_TOKEN"},
		Notes:   "Generate a token at vercel.com/account/tokens.",
	},

	// ── Communication ─────────────────────────────────────────────────────

	{
		Name:        "slack",
		DisplayName: "Slack",
		Description: "Post messages, read channels, and manage Slack workspace via MCP.",
		Category:    "communication",
		Tags:        []string{"communication", "slack", "messaging"},
		Server: UserServer{
			Name:    "slack",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-slack@latest"},
			Env:     []string{"SLACK_BOT_TOKEN=${SLACK_BOT_TOKEN}", "SLACK_TEAM_ID=${SLACK_TEAM_ID}"},
		},
		EnvVars: []string{"SLACK_BOT_TOKEN", "SLACK_TEAM_ID"},
		Notes:   "Create a Slack app at api.slack.com/apps with bot token scopes: channels:read, chat:write, etc.",
	},
	{
		Name:        "linear",
		DisplayName: "Linear",
		Description: "Issue tracking, project management, and engineering workflows via Linear.",
		Category:    "communication",
		Tags:        []string{"issue-tracker", "linear", "project-management"},
		Server: UserServer{
			Name:    "linear",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@linear/mcp-server@latest"},
			Env:     []string{"LINEAR_API_KEY=${LINEAR_API_KEY}"},
		},
		EnvVars: []string{"LINEAR_API_KEY"},
		Notes:   "Get your API key from linear.app → Settings → API → Personal API Keys.",
	},

	// ── Database ──────────────────────────────────────────────────────────

	{
		Name:        "mongodb",
		DisplayName: "MongoDB",
		Description: "Query and manage MongoDB collections, indexes, and aggregations.",
		Category:    "database",
		Tags:        []string{"database", "mongodb", "nosql"},
		Server: UserServer{
			Name:    "mongodb",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-mongodb@latest"},
			Env:     []string{"MONGODB_URI=${MONGODB_URI}"},
		},
		EnvVars: []string{"MONGODB_URI"},
		Notes:   "Set MONGODB_URI=mongodb://user:pass@host:27017/db",
	},
	{
		Name:        "redis",
		DisplayName: "Redis",
		Description: "Key-value operations, pub/sub, streams, and cache management via Redis.",
		Category:    "database",
		Tags:        []string{"database", "redis", "cache"},
		Server: UserServer{
			Name:    "redis",
			Type:    config.MCPStdio,
			Command: "uvx",
			Args:    []string{"mcp-server-redis@latest"},
			Env:     []string{"REDIS_URL=${REDIS_URL}"},
		},
		EnvVars: []string{"REDIS_URL"},
		Notes:   "Set REDIS_URL=redis://user:pass@host:6379. Requires uv/uvx.",
	},
	{
		Name:        "neon",
		DisplayName: "Neon Postgres",
		Description: "Serverless Postgres via Neon — branch, migrate, and query with the Neon MCP server.",
		Category:    "database",
		Tags:        []string{"database", "postgres", "neon", "serverless"},
		Server: UserServer{
			Name:    "neon",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@neondatabase/mcp-server-neon@latest"},
			Env:     []string{"NEON_API_KEY=${NEON_API_KEY}"},
		},
		EnvVars: []string{"NEON_API_KEY"},
		Notes:   "Get your API key from console.neon.tech → Account → API Keys.",
	},

	// ── AI Services ───────────────────────────────────────────────────────

	{
		Name:        "openai-tools",
		DisplayName: "OpenAI Tools",
		Description: "OpenAI API tools — completions, embeddings, images, and fine-tuning management.",
		Category:    "ai-services",
		Tags:        []string{"ai", "openai", "llm", "embeddings"},
		Server: UserServer{
			Name:    "openai-tools",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "openai-mcp-server@latest"},
			Env:     []string{"OPENAI_API_KEY=${OPENAI_API_KEY}"},
		},
		EnvVars: []string{"OPENAI_API_KEY"},
		Notes:   "Set OPENAI_API_KEY from platform.openai.com/api-keys.",
	},
	{
		Name:        "stripe",
		DisplayName: "Stripe",
		Description: "Payment processing, billing, customers, subscriptions, and invoices via Stripe.",
		Category:    "ai-services",
		Tags:        []string{"billing", "payments", "stripe", "saas"},
		Server: UserServer{
			Name:    "stripe",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@stripe/mcp-server-stripe@latest"},
			Env:     []string{"STRIPE_SECRET_KEY=${STRIPE_SECRET_KEY}"},
		},
		EnvVars: []string{"STRIPE_SECRET_KEY"},
		Notes:   "Get your secret key from dashboard.stripe.com → Developers → API Keys. Use test keys during development.",
	},
	{
		Name:        "jira",
		DisplayName: "Jira",
		Description: "Create, search, and update Jira issues, sprints, and epics.",
		Category:    "ai-services",
		Tags:        []string{"issue-tracker", "jira", "project-management", "atlassian"},
		Server: UserServer{
			Name:    "jira",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-jira@latest"},
			Env:     []string{"JIRA_URL=${JIRA_URL}", "JIRA_EMAIL=${JIRA_EMAIL}", "JIRA_API_TOKEN=${JIRA_API_TOKEN}"},
		},
		EnvVars: []string{"JIRA_URL", "JIRA_EMAIL", "JIRA_API_TOKEN"},
		Notes:   "Get API token from id.atlassian.com → Security → API Tokens. Set JIRA_URL=https://yourorg.atlassian.net",
	},
}
