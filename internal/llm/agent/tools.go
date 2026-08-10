package agent

import (
	"context"

	"github.com/rzkyerl/ctrl-agent/internal/history"
	"github.com/rzkyerl/ctrl-agent/internal/llm/tools"
	"github.com/rzkyerl/ctrl-agent/internal/lsp"
	"github.com/rzkyerl/ctrl-agent/internal/message"
	"github.com/rzkyerl/ctrl-agent/internal/permission"
	"github.com/rzkyerl/ctrl-agent/internal/session"
)

// CoderAgentTools returns all 14 tools for the coder agent.
//
// Tool list:
//  1. bash         - persistent shell execution
//  2. view         - read file with line numbers
//  3. read         - alias for view (provider-friendly name)
//  4. edit         - string-replace file editing
//  5. write        - overwrite file
//  6. patch        - apply unified diff
//  7. grep         - regex search across files
//  8. glob         - find files by pattern
//  9. ls           - directory tree
//
// 10. fetch        - HTTP fetch + HTML→markdown
// 11. sourcegraph  - cross-repo code search (Sourcegraph.com GraphQL)
// 12. diagnostics  - LSP diagnostics
// 13. think        - visible reasoning scratchpad
// 14. todo         - per-session task tracker
// 15. agent        - spawn read-only sub-agent
func CoderAgentTools(
	permissions permission.Service,
	sessions session.Service,
	messages message.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
) []tools.BaseTool {
	ctx := context.Background()
	mcpTools := GetMcpTools(ctx, permissions)

	builtins := []tools.BaseTool{
		tools.NewBashTool(permissions),
		tools.NewViewTool(lspClients),
		tools.NewReadTool(lspClients), // alias: "read" → view
		tools.NewEditTool(lspClients, permissions, history),
		tools.NewWriteTool(lspClients, permissions, history),
		tools.NewPatchTool(lspClients, permissions, history),
		tools.NewGrepTool(),
		tools.NewGlobTool(),
		tools.NewLsTool(),
		tools.NewFetchTool(permissions),
		tools.NewSourcegraphTool(),
		tools.NewThinkTool(),
		tools.NewTodoTool(),
		NewAgentTool(sessions, messages, lspClients),
	}

	// Add diagnostics tool if LSP clients are available
	if len(lspClients) > 0 {
		builtins = append(builtins, tools.NewDiagnosticsTool(lspClients))
	}

	return append(builtins, mcpTools...)
}

// TaskAgentTools returns the read-only tool subset used by sub-agents.
func TaskAgentTools(lspClients map[string]*lsp.Client) []tools.BaseTool {
	return []tools.BaseTool{
		tools.NewGlobTool(),
		tools.NewGrepTool(),
		tools.NewLsTool(),
		tools.NewViewTool(lspClients),
		tools.NewReadTool(lspClients), // alias: "read" → view
		tools.NewThinkTool(),
	}
}
