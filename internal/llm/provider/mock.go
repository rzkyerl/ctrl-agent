package provider

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rzkyerl/ctrl-agent/internal/llm/tools"
	"github.com/rzkyerl/ctrl-agent/internal/message"
)

// MockClient is a deterministic, dependency-free provider client used for
// tests and local smoke runs without burning real API keys.
//
// It is configured through package-level hooks (see MockScript, etc. below)
// so tests can inject canned responses without constructing custom clients.
// The default behaviour with no hooks installed is to echo the last user
// message back as the assistant reply.
type MockClient struct {
	providerOptions providerClientOptions
}

// MockClient is the type alias satisfying providerClient. We export both
// so the generic constraint in baseProvider can resolve the type parameter.
type MockClientIface = MockClient

func newMockClient(opts providerClientOptions) MockClient {
	return MockClient{providerOptions: opts}
}

// ── Test hooks ────────────────────────────────────────────────────────────────
// These are package-level so any test in this package can set them with
// t.Cleanup without threading a custom client through the provider factory.

// MockScriptFn takes the conversation history and returns a canned response.
// Set this to drive scripted multi-turn tests; when nil, defaultEcho applies.
type MockScriptFn func(messages []message.Message, toolList []tools.BaseTool) (*ProviderResponse, error)

// MockScript records the script for the default *MockClient constructor.
// Reset by calling MockReset(). Tests should always call MockReset in cleanup.
var (
	mockScriptMu sync.Mutex
	mockScript   MockScriptFn
	mockCalls    int
)

// MockScript installs a custom response function. Use t.Cleanup(MockReset).
func MockScript(fn MockScriptFn) {
	mockScriptMu.Lock()
	defer mockScriptMu.Unlock()
	mockScript = fn
	mockCalls = 0
}

// MockReset clears the script and call counter. Call from t.Cleanup.
func MockReset() {
	mockScriptMu.Lock()
	defer mockScriptMu.Unlock()
	mockScript = nil
	mockCalls = 0
}

// MockCallCount returns how many times the mock client has been invoked.
func MockCallCount() int {
	mockScriptMu.Lock()
	defer mockScriptMu.Unlock()
	return mockCalls
}

func (c MockClient) send(ctx context.Context, messages []message.Message, toolList []tools.BaseTool) (*ProviderResponse, error) {
	mockScriptMu.Lock()
	script := mockScript
	mockCalls++
	mockScriptMu.Unlock()

	if script != nil {
		return script(messages, toolList)
	}
	return defaultEcho(messages), nil
}

func (c MockClient) stream(ctx context.Context, messages []message.Message, toolList []tools.BaseTool) <-chan ProviderEvent {
	out := make(chan ProviderEvent, 4)
	go func() {
		defer close(out)
		resp, err := c.send(ctx, messages, toolList)
		if err != nil {
			select {
			case out <- ProviderEvent{Type: EventError, Error: err}:
			case <-ctx.Done():
			}
			return
		}
		// Emit a single content delta + complete event. No tool use.
		select {
		case out <- ProviderEvent{Type: EventContentStart}:
		case <-ctx.Done():
			return
		}
		select {
		case out <- ProviderEvent{Type: EventContentDelta, Content: resp.Content}:
		case <-ctx.Done():
			return
		}
		select {
		case out <- ProviderEvent{
			Type: EventComplete,
			Response: &ProviderResponse{
				Content:      resp.Content,
				ToolCalls:    resp.ToolCalls,
				Usage:        resp.Usage,
				FinishReason: resp.FinishReason,
			},
		}:
		case <-ctx.Done():
		}
	}()
	return out
}

// defaultEcho builds a deterministic reply by reflecting the last user
// message. It is intentionally trivial — the goal is to let the agent loop
// run end-to-end without any network access.
func defaultEcho(messages []message.Message) *ProviderResponse {
	var lastUser string
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == message.User {
			lastUser = messages[i].Content().String()
			break
		}
	}
	if lastUser == "" {
		lastUser = "(no user message)"
	}
	body := fmt.Sprintf("[mock reply] you said: %s", lastUser)
	if len(body) > 400 {
		body = body[:400] + "…"
	}
	return &ProviderResponse{
		Content:      body,
		FinishReason: message.FinishReasonEndTurn,
		Usage: TokenUsage{
			InputTokens:  int64(estimateTokens(messages)),
			OutputTokens: int64(len(strings.Fields(body))),
		},
	}
}

// estimateTokens is a rough chars/4 heuristic. The mock is for plumbing
// tests, not benchmark accuracy.
func estimateTokens(messages []message.Message) int {
	n := 0
	for _, m := range messages {
		n += len(m.Content().String())
	}
	return n / 4
}

// ── Factory wiring ────────────────────────────────────────────────────────────

// Compile-time guard that the mock client satisfies the interface.
var _ ProviderClient = (*MockClient)(nil)

// Ensure time is referenced so go vet doesn't complain on trimmed builds.
var _ = time.Second
