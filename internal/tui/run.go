package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rzkyerl/ctrl-agent/internal/app"
	"github.com/rzkyerl/ctrl-agent/internal/history"
	"github.com/rzkyerl/ctrl-agent/internal/message"
	"github.com/rzkyerl/ctrl-agent/internal/pubsub"
	"github.com/rzkyerl/ctrl-agent/internal/session"
)

// RunChat starts the full-screen bubbletea chat TUI.
func RunChat(ctx context.Context, application *app.App, sess session.Session) error {
	// Redirect stderr to /dev/null (NUL on Windows) while TUI is active.
	// This prevents any stray slog/library output from bleeding into the terminal.
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err == nil {
		origStderr := os.Stderr
		os.Stderr = devNull
		defer func() {
			os.Stderr = origStderr
			devNull.Close()
		}()
	}

	model := NewChatModel(ctx, application, sess)
	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
	)

	subCtx, subCancel := context.WithCancel(ctx)
	defer subCancel()

	// ── 3. Streaming assistant content ───────────────────────────────────────
	// Forward assistant message updates (streamed text) to the TUI.
	msgEvents := application.Messages.Subscribe(subCtx)
	go func() {
		// Track which tool calls we've already sent a "running" event for,
		// so we can send "done" when they become Finished=true.
		seenTools := make(map[string]bool) // toolCallID → finished

		for event := range msgEvents {
			msg := event.Payload

			switch msg.Role {
			case message.Assistant:
				// Stream text content
				if text := msg.Content().String(); text != "" {
					p.Send(msgNewContent{content: text})
				}

				// ── 4. Tool call events ───────────────────────────────────
				for _, tc := range msg.ToolCalls() {
					if !seenTools[tc.ID] {
						// First time we see this tool call → "running"
						seenTools[tc.ID] = false
						p.Send(msgToolCall{name: tc.Name, status: "running"})
					}
					if tc.Finished && !seenTools[tc.ID] {
						// Tool just finished → "done"
						seenTools[tc.ID] = true
						p.Send(msgToolCall{name: tc.Name, status: "done"})
					}
				}

			case message.Tool:
				// Tool result arrived — mark any pending tool calls as done
				for _, tr := range msg.ToolResults() {
					if !seenTools[tr.ToolCallID] {
						seenTools[tr.ToolCallID] = true
						p.Send(msgToolCall{name: tr.Name, status: "done"})
					}
					if tr.IsError {
						p.Send(msgToolCall{name: tr.Name, status: "error"})
					}
				}
			}
		}
	}()

	// ── 3. Modified files real-time update ───────────────────────────────────
	// Subscribe to file history events and forward to TUI sidebar.
	fileEvents := application.History.Subscribe(subCtx)
	go func() {
		// Maintain a local set of paths for this session.
		paths := make(map[string]struct{})
		for event := range fileEvents {
			f := event.Payload
			switch event.Type {
			case pubsub.CreatedEvent, pubsub.UpdatedEvent:
				paths[f.Path] = struct{}{}
			case pubsub.DeletedEvent:
				delete(paths, f.Path)
			}
			snapshot := make([]string, 0, len(paths))
			for path := range paths {
				snapshot = append(snapshot, path)
			}
			p.Send(msgFilesUpdated{paths: snapshot})
		}
	}()

	_, runErr := p.Run()
	if runErr != nil {
		return fmt.Errorf("TUI error: %w", runErr)
	}
	return nil
}

// prettyBase returns the base filename, truncated to maxW runes.
func prettyBase(path string, maxW int) string {
	base := filepath.Base(path)
	runes := []rune(base)
	if len(runes) <= maxW {
		return base
	}
	return string(runes[:maxW-1]) + "…"
}

// filePayload satisfies the history.File interface for pubsub.
var _ = history.File{}
