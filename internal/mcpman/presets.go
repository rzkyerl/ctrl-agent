package mcpman

import "github.com/rzkyerl/ctrl-agent/internal/config"

// Preset is a well-known MCP server configuration with metadata.
type Preset struct {
	// Name is the canonical identifier used in config (e.g. "context7").
	Name string
	// DisplayName is the human-readable name shown in UI.
	DisplayName string
	// Description briefly explains what the server provides.
	Description string
	// Category groups presets (e.g. "core", "search", "database", "browser").
	Category string
	// Tags used by hermes/opencode/jcode.
	Tags []string
	// Server is the ready-to-use config.
	Server UserServer
	// EnvVars lists environment variables the user must set (empty = no auth needed).
	EnvVars []string
	// Notes shows optional setup hints.
	Notes string
}

// PresetCatalog is the full list of curated MCP presets.
// These are the servers used by hermes-agent, opencode/jcode, and context7.
var PresetCatalog = []Preset{

	// ── Context & Documentation ────────────────────────────────────────────

	{
		Name:        "context7",
		DisplayName: "Context7",
		Description: "Up-to-date library docs & code examples injected into context — stops hallucinated APIs.",
		Category:    "docs",
		Tags:        []string{"hermes", "opencode", "jcode", "docs", "context"},
		Server: UserServer{
			Name:    "context7",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@upstash/context7-mcp@latest"},
		},
		Notes: "Add 'use context7' to any prompt to pull live docs. No API key required for basic use.",
	},
	{
		Name:        "deepwiki",
		DisplayName: "DeepWiki",
		Description: "Access DeepWiki documentation for any public GitHub repository.",
		Category:    "docs",
		Tags:        []string{"opencode", "jcode", "docs"},
		Server: UserServer{
			Name:    "deepwiki",
			Type:    config.MCPSse,
			URL:     "https://mcp.deepwiki.com/mcp",
		},
		Notes: "HTTP/SSE server — no local install required.",
	},

	// ── File System ────────────────────────────────────────────────────────

	{
		Name:        "filesystem",
		DisplayName: "Filesystem",
		Description: "Scoped file reads, writes, and search — safer than raw shell access.",
		Category:    "core",
		Tags:        []string{"hermes", "opencode", "jcode", "files"},
		Server: UserServer{
			Name:    "filesystem",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-filesystem@latest", "."},
		},
		Notes: "Last arg is the allowed root path. Change '.' to your project root.",
	},

	// ── Version Control ────────────────────────────────────────────────────

	{
		Name:        "github",
		DisplayName: "GitHub",
		Description: "Issues, PRs, repo search, branch diffs, code review — makes the agent a code-aware teammate.",
		Category:    "vcs",
		Tags:        []string{"hermes", "opencode", "jcode", "github"},
		Server: UserServer{
			Name:    "github",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-github@latest"},
			Env:     []string{"GITHUB_PERSONAL_ACCESS_TOKEN=${GITHUB_TOKEN}"},
		},
		EnvVars: []string{"GITHUB_TOKEN"},
		Notes:   "Set GITHUB_TOKEN env var (classic token with repo scope).",
	},

	// ── Database ───────────────────────────────────────────────────────────

	{
		Name:        "sqlite",
		DisplayName: "SQLite",
		Description: "Local SQLite analysis — great for log files and analytics snapshots.",
		Category:    "database",
		Tags:        []string{"hermes", "opencode", "jcode", "database"},
		Server: UserServer{
			Name:    "sqlite",
			Type:    config.MCPStdio,
			Command: "uvx",
			Args:    []string{"mcp-server-sqlite@latest", "--db-path", "data.db"},
		},
		Notes: "Change 'data.db' to your SQLite file path. Requires uv/uvx installed.",
	},
	{
		Name:        "postgres",
		DisplayName: "PostgreSQL",
		Description: "Read-only SQL queries against a PostgreSQL database.",
		Category:    "database",
		Tags:        []string{"hermes", "opencode", "database"},
		Server: UserServer{
			Name:    "postgres",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-postgres@latest", "${DATABASE_URL}"},
		},
		EnvVars: []string{"DATABASE_URL"},
		Notes:   "Set DATABASE_URL=postgresql://user:pass@host:5432/db",
	},
	{
		Name:        "supabase",
		DisplayName: "Supabase",
		Description: "Supabase RPC, Postgres, storage, and edge functions in one server.",
		Category:    "database",
		Tags:        []string{"opencode", "jcode", "supabase"},
		Server: UserServer{
			Name:    "supabase",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@supabase/mcp-server-supabase@latest"},
			Env:     []string{"SUPABASE_ACCESS_TOKEN=${SUPABASE_ACCESS_TOKEN}"},
		},
		EnvVars: []string{"SUPABASE_ACCESS_TOKEN"},
		Notes:   "Get access token from supabase.com → Account → Access Tokens.",
	},

	// ── Search & Web ───────────────────────────────────────────────────────

	{
		Name:        "tavily",
		DisplayName: "Tavily Search",
		Description: "Real-time web search with AI-optimised results.",
		Category:    "search",
		Tags:        []string{"opencode", "jcode", "search", "web"},
		Server: UserServer{
			Name:    "tavily",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "tavily-mcp@latest"},
			Env:     []string{"TAVILY_API_KEY=${TAVILY_API_KEY}"},
		},
		EnvVars: []string{"TAVILY_API_KEY"},
		Notes:   "Sign up at tavily.com for a free API key.",
	},
	{
		Name:        "brave-search",
		DisplayName: "Brave Search",
		Description: "Privacy-focused web search via Brave Search API.",
		Category:    "search",
		Tags:        []string{"hermes", "search"},
		Server: UserServer{
			Name:    "brave-search",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-brave-search@latest"},
			Env:     []string{"BRAVE_API_KEY=${BRAVE_API_KEY}"},
		},
		EnvVars: []string{"BRAVE_API_KEY"},
		Notes:   "Get a free API key at brave.com/search/api.",
	},

	// ── Browser ────────────────────────────────────────────────────────────

	{
		Name:        "playwright",
		DisplayName: "Playwright",
		Description: "Full browser automation — navigate, click, screenshot, fill forms.",
		Category:    "browser",
		Tags:        []string{"hermes", "opencode", "jcode", "browser"},
		Server: UserServer{
			Name:    "playwright",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@playwright/mcp@latest"},
		},
		Notes: "No API key required. Downloads browser binaries on first run.",
	},
	{
		Name:        "chrome-devtools",
		DisplayName: "Chrome DevTools",
		Description: "Browser automation via Chrome DevTools Protocol — connect to an existing Chrome instance.",
		Category:    "browser",
		Tags:        []string{"opencode", "jcode", "browser", "cdp"},
		Server: UserServer{
			Name:    "chrome-devtools",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "chrome-devtools-mcp@latest"},
		},
		Notes: "Start Chrome with: chrome --remote-debugging-port=9333 --remote-debugging-address=127.0.0.1",
	},

	// ── Productivity & Notes ───────────────────────────────────────────────

	{
		Name:        "notion",
		DisplayName: "Notion",
		Description: "Read and write Notion pages and databases — company wiki as grounded context.",
		Category:    "productivity",
		Tags:        []string{"hermes", "opencode", "notion"},
		Server: UserServer{
			Name: "notion",
			Type: config.MCPSse,
			URL:  "https://mcp.notion.com/mcp",
			Headers: map[string]string{
				"Authorization": "Bearer ${NOTION_TOKEN}",
			},
		},
		EnvVars: []string{"NOTION_TOKEN"},
		Notes:   "Create an integration at notion.com/my-integrations and share pages with it.",
	},

	// ── Memory ────────────────────────────────────────────────────────────

	{
		Name:        "memory",
		DisplayName: "Memory (Knowledge Graph)",
		Description: "Persistent knowledge-graph memory across sessions.",
		Category:    "memory",
		Tags:        []string{"hermes", "opencode", "memory"},
		Server: UserServer{
			Name:    "memory",
			Type:    config.MCPStdio,
			Command: "npx",
			Args:    []string{"-y", "@modelcontextprotocol/server-memory@latest"},
		},
		Notes: "Memory is stored locally. No API key required.",
	},

	// ── Time ──────────────────────────────────────────────────────────────

	{
		Name:        "time",
		DisplayName: "Time",
		Description: "Current time and timezone conversion utilities.",
		Category:    "utility",
		Tags:        []string{"hermes", "utility"},
		Server: UserServer{
			Name:    "time",
			Type:    config.MCPStdio,
			Command: "uvx",
			Args:    []string{"mcp-server-time@latest"},
		},
		Notes: "Lightweight utility. Requires uv/uvx.",
	},

	// ── Fetch / HTTP ──────────────────────────────────────────────────────

	{
		Name:        "fetch",
		DisplayName: "Fetch",
		Description: "Fetch any URL and return its content (HTML converted to Markdown).",
		Category:    "utility",
		Tags:        []string{"hermes", "opencode", "utility", "web"},
		Server: UserServer{
			Name:    "fetch",
			Type:    config.MCPStdio,
			Command: "uvx",
			Args:    []string{"mcp-server-fetch@latest"},
		},
		Notes: "No API key required. Requires uv/uvx.",
	},
}

// PresetByName returns a preset by its Name field.
func PresetByName(name string) (Preset, bool) {
	for _, p := range PresetCatalog {
		if p.Name == name {
			return p, true
		}
	}
	return Preset{}, false
}

// PresetsByCategory returns all presets in a given category.
func PresetsByCategory(category string) []Preset {
	var out []Preset
	for _, p := range PresetCatalog {
		if p.Category == category {
			out = append(out, p)
		}
	}
	return out
}

// PresetCategories returns a deduplicated, ordered list of all categories.
func PresetCategories() []string {
	seen := make(map[string]bool)
	var cats []string
	for _, p := range PresetCatalog {
		if !seen[p.Category] {
			seen[p.Category] = true
			cats = append(cats, p.Category)
		}
	}
	return cats
}
