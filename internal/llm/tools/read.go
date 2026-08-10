package tools

import (
	"context"

	"github.com/rzkyerl/ctrl-agent/internal/lsp"
)

// readTool is an alias for viewTool — some models call the file-read tool
// "read" instead of "view". Both names are registered so either works.
type readTool struct {
	inner *viewTool
}

// NewReadTool returns a BaseTool with name "read" that delegates to viewTool.
func NewReadTool(lspClients map[string]*lsp.Client) BaseTool {
	return &readTool{inner: &viewTool{lspClients: lspClients}}
}

func (r *readTool) Info() ToolInfo {
	info := r.inner.Info()
	info.Name = "read"
	return info
}

func (r *readTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	// Normalize: some models send "path" instead of "file_path"
	call.Input = normalizePathKey(call.Input)
	call.Name = ViewToolName
	return r.inner.Run(ctx, call)
}
