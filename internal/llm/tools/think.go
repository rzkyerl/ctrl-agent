package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/rzkyerl/ctrl-agent/internal/logging"
)

// ThinkTool - visible scratchpad untuk reasoning sebelum action
// Terinspirasi dari claude code extended thinking

const (
	ThinkToolName = "think"
)

type ThinkParams struct {
	Thought string `json:"thought"`
}

type ThinkResponse struct {
	Thought   string `json:"thought"`
	Timestamp int64  `json:"timestamp"`
}

type thinkTool struct{}

const thinkDescription = `A scratchpad tool that lets you reason through complex problems before taking action.
Use this tool to think step-by-step, plan your approach, or work through logic that would benefit from being written out.

The thought content will be displayed to the user as a visible reasoning block, clearly marked as internal reasoning.

WHEN TO USE THIS TOOL:
- Before making complex multi-file changes, plan your approach
- When debugging, reason through possible causes before investigating
- When multiple solutions are possible, weigh the trade-offs
- When you encounter a surprising result, reason about what it means
- Before refactoring, think through the impact on dependent code

HOW TO USE:
- Write your full reasoning process as the "thought" parameter
- Be specific: list files, functions, and steps
- Think about edge cases and potential issues
- The thought is shown to the user, so make it readable and structured

EXAMPLE:
{
  "thought": "The user wants to add pagination to the /users endpoint.\n\nCurrent state:\n- Handler in handlers/users.go returns all users\n- No limit/offset parameters\n- Frontend expects { data: [], total: number }\n\nApproach:\n1. Add limit/offset query params to the handler\n2. Update the SQL query in db/users.go to use LIMIT/OFFSET\n3. Return total count with a COUNT(*) query\n4. Update the response struct\n\nRisks:\n- Existing clients may break if they expect all results\n- Need to set a sensible default limit (e.g., 20)"
}`

func NewThinkTool() BaseTool {
	return &thinkTool{}
}

func (t *thinkTool) Info() ToolInfo {
	return ToolInfo{
		Name:        ThinkToolName,
		Description: thinkDescription,
		Parameters: map[string]any{
			"thought": map[string]any{
				"type":        "string",
				"description": "Your reasoning, plan, or analysis. Will be displayed to the user as a visible scratchpad.",
			},
		},
		Required: []string{"thought"},
	}
}

func (t *thinkTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var params ThinkParams
	if err := json.Unmarshal([]byte(call.Input), &params); err != nil {
		return NewTextErrorResponse("invalid parameters"), nil
	}

	if strings.TrimSpace(params.Thought) == "" {
		return NewTextErrorResponse("thought cannot be empty"), nil
	}

	ts := time.Now().UnixMilli()
	logging.Debug("agent think", "length", len(params.Thought))

	content := fmt.Sprintf("<think>\n%s\n</think>", strings.TrimSpace(params.Thought))

	return WithResponseMetadata(
		NewTextResponse(content),
		ThinkResponse{
			Thought:   params.Thought,
			Timestamp: ts,
		},
	), nil
}
