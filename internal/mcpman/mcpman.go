// Package mcpman provides runtime MCP server management: add, remove, enable,
// disable, ping, and tool-list operations that persist across sessions.
// It mirrors the /server management capabilities from mcp-cli.
//
// Preset catalog covers the MCP servers commonly used by hermes-agent,
// opencode/jcode, and context7.
package mcpman

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rzkyerl/ctrl-agent/internal/config"
)

// ServerStatus represents the live connection state of an MCP server.
type ServerStatus string

const (
	StatusUnknown  ServerStatus = "unknown"
	StatusOnline   ServerStatus = "online"
	StatusOffline  ServerStatus = "offline"
	StatusDisabled ServerStatus = "disabled"
)

// UserServer is a user-added MCP server that extends the static config.
type UserServer struct {
	Name    string            `json:"name"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     []string          `json:"env,omitempty"`
	Type    config.MCPType    `json:"type"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Enabled bool              `json:"enabled"`
}

// ServerEntry is a combined view of a server (static config + optional user override).
type ServerEntry struct {
	Name     string
	Config   config.MCPServer
	Enabled  bool
	Source   string // "config" | "user"
	Status   ServerStatus
	ToolsN   int      // cached tool count (-1 = not yet fetched)
	Tools    []string // cached tool names
	LastPing time.Time
}

// Manager is the runtime MCP server manager.
type Manager struct {
	mu          sync.RWMutex
	userFile    string
	userServers map[string]UserServer
	statusCache map[string]ServerEntry
}

var defaultMgr *Manager
var once sync.Once

// Default returns the process-level singleton Manager, initialised lazily.
func Default() *Manager {
	once.Do(func() {
		dataDir := filepath.Join(config.WorkingDirectory(), config.Get().Data.Directory)
		userFile := filepath.Join(dataDir, "mcp-servers.json")
		defaultMgr = newManager(userFile)
		_ = defaultMgr.load()
	})
	return defaultMgr
}

func newManager(userFile string) *Manager {
	return &Manager{
		userFile:    userFile,
		userServers: make(map[string]UserServer),
		statusCache: make(map[string]ServerEntry),
	}
}

// ── Persistence ───────────────────────────────────────────────────────────────

func (m *Manager) load() error {
	data, err := os.ReadFile(m.userFile)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var servers []UserServer
	if err := json.Unmarshal(data, &servers); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range servers {
		m.userServers[s.Name] = s
	}
	return nil
}

func (m *Manager) save() error {
	m.mu.RLock()
	servers := make([]UserServer, 0, len(m.userServers))
	for _, s := range m.userServers {
		servers = append(servers, s)
	}
	m.mu.RUnlock()

	sort.Slice(servers, func(i, j int) bool { return servers[i].Name < servers[j].Name })

	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.userFile), 0o755); err != nil {
		return err
	}
	return os.WriteFile(m.userFile, data, 0o644)
}

// ── CRUD ──────────────────────────────────────────────────────────────────────

// Add registers a new user-defined MCP server and persists it.
func (m *Manager) Add(s UserServer) error {
	m.mu.Lock()
	if _, exists := m.userServers[s.Name]; exists {
		m.mu.Unlock()
		return fmt.Errorf("server %q already exists; use Remove first", s.Name)
	}
	s.Enabled = true
	if s.Type == "" {
		s.Type = config.MCPStdio
	}
	m.userServers[s.Name] = s
	m.mu.Unlock()
	return m.save()
}

// Remove deletes a user-defined server. Returns error if the server comes from
// the static config (those cannot be removed at runtime).
func (m *Manager) Remove(name string) error {
	m.mu.Lock()
	if _, exists := m.userServers[name]; !exists {
		m.mu.Unlock()
		return fmt.Errorf("server %q not found in user-managed servers", name)
	}
	delete(m.userServers, name)
	m.mu.Unlock()
	return m.save()
}

// Enable marks a user-managed server as enabled.
func (m *Manager) Enable(name string) error {
	return m.setEnabled(name, true)
}

// Disable marks a user-managed server as disabled (tools become unavailable).
func (m *Manager) Disable(name string) error {
	return m.setEnabled(name, false)
}

func (m *Manager) setEnabled(name string, enabled bool) error {
	m.mu.Lock()
	s, ok := m.userServers[name]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("server %q not found in user-managed servers", name)
	}
	s.Enabled = enabled
	m.userServers[name] = s
	m.mu.Unlock()
	return m.save()
}

// ── Listing ───────────────────────────────────────────────────────────────────

// All returns a merged, sorted view of static-config servers and user servers.
func (m *Manager) All() []ServerEntry {
	cfg := config.Get()
	m.mu.RLock()
	defer m.mu.RUnlock()

	seen := make(map[string]bool)
	var entries []ServerEntry

	// Static config servers first
	for name, srv := range cfg.MCPServers {
		seen[name] = true
		e := ServerEntry{
			Name:    name,
			Config:  srv,
			Enabled: true,
			Source:  "config",
			ToolsN:  -1,
		}
		if cached, ok := m.statusCache[name]; ok {
			e.Status = cached.Status
			e.ToolsN = cached.ToolsN
			e.Tools = cached.Tools
			e.LastPing = cached.LastPing
		}
		entries = append(entries, e)
	}

	// User-managed servers
	for name, us := range m.userServers {
		if seen[name] {
			continue // user overrides static? skip for now
		}
		e := ServerEntry{
			Name: name,
			Config: config.MCPServer{
				Command: us.Command,
				Args:    us.Args,
				Env:     us.Env,
				Type:    us.Type,
				URL:     us.URL,
				Headers: us.Headers,
			},
			Enabled: us.Enabled,
			Source:  "user",
			ToolsN:  -1,
		}
		if !us.Enabled {
			e.Status = StatusDisabled
		}
		if cached, ok := m.statusCache[name]; ok {
			e.Status = cached.Status
			e.ToolsN = cached.ToolsN
			e.Tools = cached.Tools
			e.LastPing = cached.LastPing
		}
		entries = append(entries, e)
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// Get returns the ServerEntry for a given name.
func (m *Manager) Get(name string) (ServerEntry, bool) {
	for _, e := range m.All() {
		if e.Name == name {
			return e, true
		}
	}
	return ServerEntry{}, false
}

// ── Ping ──────────────────────────────────────────────────────────────────────

// Ping attempts to connect to a server and initialise it, updating the status
// cache. Returns the round-trip duration and any error.
func (m *Manager) Ping(ctx context.Context, name string) (time.Duration, error) {
	entry, ok := m.Get(name)
	if !ok {
		return 0, fmt.Errorf("server %q not found", name)
	}
	if !entry.Enabled {
		return 0, fmt.Errorf("server %q is disabled", name)
	}

	start := time.Now()
	c, err := dialMCP(entry.Config)
	if err != nil {
		m.setCacheStatus(name, StatusOffline, -1, nil)
		return 0, err
	}
	defer c.Close()

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{Name: "ctrl-agent", Version: config.Version}

	if _, err := c.Initialize(ctx, initReq); err != nil {
		m.setCacheStatus(name, StatusOffline, -1, nil)
		return 0, err
	}

	elapsed := time.Since(start)
	m.setCacheStatus(name, StatusOnline, -1, nil) // tool count stays stale until ListTools
	return elapsed, nil
}

// PingAll pings all enabled servers concurrently.
func (m *Manager) PingAll(ctx context.Context) map[string]error {
	entries := m.All()
	results := make(map[string]error, len(entries))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, e := range entries {
		if !e.Enabled {
			continue
		}
		e := e
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := m.Ping(ctx, e.Name)
			mu.Lock()
			results[e.Name] = err
			mu.Unlock()
		}()
	}
	wg.Wait()
	return results
}

// ── Tool Discovery ────────────────────────────────────────────────────────────

// ListTools connects to a server, lists its tools, caches the result, and
// returns the tool names and full tool definitions.
func (m *Manager) ListTools(ctx context.Context, name string) ([]mcp.Tool, error) {
	entry, ok := m.Get(name)
	if !ok {
		return nil, fmt.Errorf("server %q not found", name)
	}
	if !entry.Enabled {
		return nil, fmt.Errorf("server %q is disabled", name)
	}

	c, err := dialMCP(entry.Config)
	if err != nil {
		return nil, err
	}
	defer c.Close()

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{Name: "ctrl-agent", Version: config.Version}

	if _, err := c.Initialize(ctx, initReq); err != nil {
		return nil, fmt.Errorf("initialize: %w", err)
	}

	result, err := c.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list tools: %w", err)
	}

	names := make([]string, len(result.Tools))
	for i, t := range result.Tools {
		names[i] = t.Name
	}
	m.setCacheStatus(name, StatusOnline, len(result.Tools), names)
	return result.Tools, nil
}

// ListAllTools fetches tools from all enabled servers concurrently and
// returns a map of server-name → tools.
func (m *Manager) ListAllTools(ctx context.Context) map[string][]mcp.Tool {
	entries := m.All()
	out := make(map[string][]mcp.Tool, len(entries))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, e := range entries {
		if !e.Enabled {
			continue
		}
		e := e
		wg.Add(1)
		go func() {
			defer wg.Done()
			tools, err := m.ListTools(ctx, e.Name)
			if err != nil {
				return
			}
			mu.Lock()
			out[e.Name] = tools
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

// ── Internal helpers ──────────────────────────────────────────────────────────

func dialMCP(cfg config.MCPServer) (interface {
	Initialize(context.Context, mcp.InitializeRequest) (*mcp.InitializeResult, error)
	ListTools(context.Context, mcp.ListToolsRequest) (*mcp.ListToolsResult, error)
	Close() error
}, error) {
	switch cfg.Type {
	case config.MCPStdio:
		return client.NewStdioMCPClient(cfg.Command, cfg.Env, cfg.Args...)
	case config.MCPSse:
		return client.NewSSEMCPClient(cfg.URL, client.WithHeaders(cfg.Headers))
	default:
		return client.NewStdioMCPClient(cfg.Command, cfg.Env, cfg.Args...)
	}
}

func (m *Manager) setCacheStatus(name string, status ServerStatus, toolsN int, tools []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev := m.statusCache[name]
	if toolsN == -1 {
		toolsN = prev.ToolsN
		tools = prev.Tools
	}
	m.statusCache[name] = ServerEntry{
		Name:     name,
		Status:   status,
		ToolsN:   toolsN,
		Tools:    tools,
		LastPing: time.Now(),
	}
}
