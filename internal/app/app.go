package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"sync"
	"time"

	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/db"
	"github.com/rzkyerl/ctrl-agent/internal/history"
	"github.com/rzkyerl/ctrl-agent/internal/llm/agent"
	"github.com/rzkyerl/ctrl-agent/internal/llm/tools"
	"github.com/rzkyerl/ctrl-agent/internal/logging"
	"github.com/rzkyerl/ctrl-agent/internal/lsp"
	"github.com/rzkyerl/ctrl-agent/internal/message"
	"github.com/rzkyerl/ctrl-agent/internal/permission"
	"github.com/rzkyerl/ctrl-agent/internal/render"
	"github.com/rzkyerl/ctrl-agent/internal/session"
)

// App is the root application object wiring all services together.
type App struct {
	Sessions    session.Service
	Messages    message.Service
	History     history.Service
	Permissions permission.Service
	CoderAgent  agent.Service
	LSPClients  map[string]*lsp.Client

	clientsMutex       sync.RWMutex
	watcherCancelFuncs []context.CancelFunc
	cancelFuncsMutex   sync.Mutex
	watcherWG          sync.WaitGroup
}

func New(ctx context.Context, conn *sql.DB) (*App, error) {
	q := db.New(conn)

	sessions := session.NewService(q)
	messages := message.NewService(q)
	files := history.NewService(q, conn)

	app := &App{
		Sessions:    sessions,
		Messages:    messages,
		History:     files,
		Permissions: permission.NewPermissionService(),
		LSPClients:  make(map[string]*lsp.Client),
	}

	// Start LSP clients in background
	go app.initLSPClients(ctx)

	toolBuilder := func(ctx context.Context) []tools.BaseTool {
		return agent.CoderAgentTools(
			app.Permissions,
			app.Sessions,
			app.Messages,
			app.History,
			app.LSPClients,
		)
	}

	var err error
	app.CoderAgent, err = agent.NewAgent(
		config.AgentCoder,
		app.Sessions,
		app.Messages,
		agent.CoderAgentTools(
			app.Permissions,
			app.Sessions,
			app.Messages,
			app.History,
			app.LSPClients,
		),
		toolBuilder,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create coder agent: %w", err)
	}

	return app, nil
}

// RunNonInteractive runs a single prompt and streams the result to stdout.
func (a *App) RunNonInteractive(ctx context.Context, prompt string, quiet bool) error {
	logging.Info("non-interactive mode", "prompt_len", len(prompt))

	sess, err := a.Sessions.Create(ctx, "Non-interactive: "+truncate(prompt, 80))
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	a.Permissions.AutoApproveSession(sess.ID)

	r := render.New()
	return a.RunPrompt(ctx, sess.ID, prompt, r)
}

// RunPrompt sends a prompt to the coder agent and streams results via the renderer.
func (a *App) RunPrompt(ctx context.Context, sessionID, prompt string, r *render.Renderer) error {
	done, err := a.CoderAgent.Run(ctx, sessionID, prompt)
	if err != nil {
		return fmt.Errorf("agent error: %w", err)
	}

	// Subscribe for streaming updates
	subCtx, subCancel := context.WithCancel(ctx)
	defer subCancel()

	msgEvents := a.Messages.Subscribe(subCtx)

	// Stream message updates to terminal
	go func() {
		for event := range msgEvents {
			msg := event.Payload
			if msg.SessionID != sessionID {
				continue
			}
			if msg.Role == message.Assistant {
				r.StreamContent(msg.Content().String())
			}
		}
	}()

	result := <-done
	subCancel()

	if result.Error != nil {
		if errors.Is(result.Error, context.Canceled) {
			r.PrintInfo("Cancelled.")
			return nil
		}
		return result.Error
	}

	// Print final rendered response
	r.PrintResponse(result.Message.Content().String())
	return nil
}

// Shutdown gracefully stops all background services.
func (app *App) Shutdown() {
	app.cancelFuncsMutex.Lock()
	for _, cancel := range app.watcherCancelFuncs {
		cancel()
	}
	app.cancelFuncsMutex.Unlock()
	app.watcherWG.Wait()

	app.clientsMutex.RLock()
	clients := make(map[string]*lsp.Client, len(app.LSPClients))
	for k, v := range app.LSPClients {
		clients[k] = v
	}
	app.clientsMutex.RUnlock()

	for name, client := range clients {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := client.Shutdown(shutdownCtx); err != nil {
			logging.Error("LSP shutdown error", err, "client", name)
		}
		cancel()
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
