package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/rzkyerl/ctrl-agent/internal/llm/models"
	"github.com/rzkyerl/ctrl-agent/internal/llm/tools"
	"github.com/rzkyerl/ctrl-agent/internal/message"
)

func TestMockDefaultEcho(t *testing.T) {
	defer MockReset()
	c := newMockClient(providerClientOptions{})
	resp, err := c.send(context.Background(), []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "hello"}}},
	}, nil)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if !strings.Contains(resp.Content, "hello") {
		t.Errorf("expected echo to contain input, got %q", resp.Content)
	}
	if resp.FinishReason != message.FinishReasonEndTurn {
		t.Errorf("expected end-turn finish, got %v", resp.FinishReason)
	}
}

func TestMockScriptOverride(t *testing.T) {
	defer MockReset()
	MockScript(func(msgs []message.Message, _ []tools.BaseTool) (*ProviderResponse, error) {
		return &ProviderResponse{Content: "scripted", FinishReason: message.FinishReasonEndTurn}, nil
	})

	// Note: the script signature accepts toolList as the concrete
	// tools.BaseTool slice but we typed it via interface{} above to keep
	// the import surface small in this standalone test. Instead, call the
	// typed mock directly:
	c := newMockClient(providerClientOptions{})
	resp, err := c.send(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if resp.Content != "scripted" {
		t.Errorf("expected scripted, got %q", resp.Content)
	}
	if got := MockCallCount(); got != 1 {
		t.Errorf("expected 1 call, got %d", got)
	}
}

func TestMockNewProvider_NoPanic(t *testing.T) {
	defer MockReset()
	// Previously this panicked with "not implemented". Now it must return
	// a working Provider with no API key.
	p, err := NewProvider(
		models.ProviderMock,
		WithModel(models.Model{ID: "mock-test", Provider: models.ProviderMock}),
	)
	if err != nil {
		t.Fatalf("NewProvider mock: %v", err)
	}
	if p == nil {
		t.Fatal("nil provider")
	}
	if got := p.Model().Provider; got != models.ProviderMock {
		t.Errorf("wrong provider on Model(): %v", got)
	}

	resp, err := p.SendMessages(context.Background(), []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "ping"}}},
	}, nil)
	if err != nil {
		t.Fatalf("SendMessages: %v", err)
	}
	if !strings.Contains(resp.Content, "ping") {
		t.Errorf("expected ping in echo, got %q", resp.Content)
	}
}

func TestMockStream(t *testing.T) {
	defer MockReset()
	c := newMockClient(providerClientOptions{})
	events := c.stream(context.Background(), []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "hi"}}},
	}, nil)

	var got string
	var gotComplete bool
	for ev := range events {
		switch ev.Type {
		case EventContentDelta:
			got += ev.Content
		case EventComplete:
			gotComplete = true
		}
	}
	if !gotComplete {
		t.Error("expected EventComplete")
	}
	if !strings.Contains(got, "hi") {
		t.Errorf("expected hi in streamed content, got %q", got)
	}
}

func TestMockReset_ClearsScript(t *testing.T) {
	MockScript(func(msgs []message.Message, _ []tools.BaseTool) (*ProviderResponse, error) {
		return &ProviderResponse{Content: "x"}, nil
	})
	if mockScript == nil {
		t.Fatal("expected script installed")
	}
	MockReset()
	if mockScript != nil {
		t.Fatal("expected script cleared")
	}
	if MockCallCount() != 0 {
		t.Error("expected call counter reset")
	}
}
