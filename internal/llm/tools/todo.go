package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

// TodoTool - per-session task tracker yang persistent di history
// Terinspirasi dari claude code TodoWrite/TodoRead

const (
	TodoToolName = "todo"
)

type TodoAction string

const (
	TodoActionWrite  TodoAction = "write"
	TodoActionRead   TodoAction = "read"
	TodoActionUpdate TodoAction = "update"
)

type TodoStatus string

const (
	TodoStatusPending    TodoStatus = "pending"
	TodoStatusInProgress TodoStatus = "in_progress"
	TodoStatusDone       TodoStatus = "done"
	TodoStatusCancelled  TodoStatus = "cancelled"
)

type TodoItem struct {
	ID        string     `json:"id"`
	Content   string     `json:"content"`
	Status    TodoStatus `json:"status"`
	Priority  int        `json:"priority"` // 1=high, 2=medium, 3=low
	CreatedAt int64      `json:"created_at"`
	UpdatedAt int64      `json:"updated_at"`
}

type TodoParams struct {
	Action string     `json:"action"` // "write" | "read" | "update"
	Items  []TodoItem `json:"items,omitempty"`
	ID     string     `json:"id,omitempty"`
	Status TodoStatus `json:"status,omitempty"`
}

type TodoResponse struct {
	Items   []TodoItem `json:"items"`
	Total   int        `json:"total"`
	Pending int        `json:"pending"`
	Done    int        `json:"done"`
}

// In-memory store per session. Persisted to DB via session history.
var (
	todoStore   = make(map[string][]TodoItem) // sessionID -> items
	todoStoreMu sync.RWMutex
)

type todoTool struct{}

const todoDescription = `A task tracking tool for managing your work within a session.
Use this to keep track of what needs to be done, what's in progress, and what's completed.

ACTIONS:
- "write": Replace the entire todo list with new items (use for initial planning or full reset)
- "read": Read the current todo list
- "update": Update the status of a specific item by ID

TODO ITEM FIELDS:
- id: unique identifier (auto-generated if not provided)
- content: description of the task
- status: "pending" | "in_progress" | "done" | "cancelled"
- priority: 1 (high), 2 (medium), 3 (low)

BEST PRACTICES:
1. Create todos at the start of a complex task to plan your work
2. Mark items "in_progress" when you start working on them
3. Mark items "done" as you complete them
4. Keep the list updated so the user can see your progress
5. Use priority to order your work (tackle priority 1 first)

WHEN TO USE:
- Before implementing a multi-step feature: create a todo list
- When context window is getting large: update done items to track progress
- When switching between tasks: update status to reflect current state`

func NewTodoTool() BaseTool {
	return &todoTool{}
}

func (t *todoTool) Info() ToolInfo {
	return ToolInfo{
		Name:        TodoToolName,
		Description: todoDescription,
		Parameters: map[string]any{
			"action": map[string]any{
				"type":        "string",
				"description": "The action to perform: write, read, or update",
				"enum":        []string{"write", "read", "update"},
			},
			"items": map[string]any{
				"type":        "array",
				"description": "List of todo items (required for 'write' action)",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id":       map[string]any{"type": "string"},
						"content":  map[string]any{"type": "string"},
						"status":   map[string]any{"type": "string"},
						"priority": map[string]any{"type": "integer"},
					},
				},
			},
			"id": map[string]any{
				"type":        "string",
				"description": "Todo item ID (required for 'update' action)",
			},
			"status": map[string]any{
				"type":        "string",
				"description": "New status for 'update' action",
				"enum":        []string{"pending", "in_progress", "done", "cancelled"},
			},
		},
		Required: []string{"action"},
	}
}

func (t *todoTool) Run(ctx context.Context, call ToolCall) (ToolResponse, error) {
	var params TodoParams
	if err := json.Unmarshal([]byte(call.Input), &params); err != nil {
		return NewTextErrorResponse("invalid parameters"), nil
	}

	sessionID, _ := GetContextValues(ctx)
	if sessionID == "" {
		return NewTextErrorResponse("session ID required"), nil
	}

	action := TodoAction(params.Action)

	switch action {
	case TodoActionWrite:
		return t.write(sessionID, params.Items)
	case TodoActionRead:
		return t.read(sessionID)
	case TodoActionUpdate:
		return t.update(sessionID, params.ID, params.Status)
	default:
		return NewTextErrorResponse(fmt.Sprintf("unknown action: %s", params.Action)), nil
	}
}

func (t *todoTool) write(sessionID string, items []TodoItem) (ToolResponse, error) {
	now := time.Now().UnixMilli()
	for i := range items {
		if items[i].ID == "" {
			items[i].ID = fmt.Sprintf("todo-%d-%d", now, i)
		}
		if items[i].Status == "" {
			items[i].Status = TodoStatusPending
		}
		if items[i].Priority == 0 {
			items[i].Priority = 2
		}
		items[i].CreatedAt = now
		items[i].UpdatedAt = now
	}

	todoStoreMu.Lock()
	todoStore[sessionID] = items
	todoStoreMu.Unlock()

	return t.buildResponse(sessionID)
}

func (t *todoTool) read(sessionID string) (ToolResponse, error) {
	return t.buildResponse(sessionID)
}

func (t *todoTool) update(sessionID, id string, status TodoStatus) (ToolResponse, error) {
	if id == "" {
		return NewTextErrorResponse("id is required for update action"), nil
	}
	if status == "" {
		return NewTextErrorResponse("status is required for update action"), nil
	}

	todoStoreMu.Lock()
	defer todoStoreMu.Unlock()

	items, ok := todoStore[sessionID]
	if !ok {
		return NewTextErrorResponse("no todo list found for this session"), nil
	}

	found := false
	for i := range items {
		if items[i].ID == id {
			items[i].Status = status
			items[i].UpdatedAt = time.Now().UnixMilli()
			found = true
			break
		}
	}

	if !found {
		return NewTextErrorResponse(fmt.Sprintf("todo item %s not found", id)), nil
	}

	todoStore[sessionID] = items

	// Build output without calling buildResponse (already locked)
	return t.formatItems(items)
}

func (t *todoTool) buildResponse(sessionID string) (ToolResponse, error) {
	todoStoreMu.RLock()
	items := todoStore[sessionID]
	todoStoreMu.RUnlock()

	return t.formatItems(items)
}

func (t *todoTool) formatItems(items []TodoItem) (ToolResponse, error) {
	if len(items) == 0 {
		return NewTextResponse("No todos yet."), nil
	}

	var sb strings.Builder
	sb.WriteString("## Todo List\n\n")

	pending, inProgress, done, cancelled := 0, 0, 0, 0
	for _, item := range items {
		switch item.Status {
		case TodoStatusPending:
			pending++
		case TodoStatusInProgress:
			inProgress++
		case TodoStatusDone:
			done++
		case TodoStatusCancelled:
			cancelled++
		}
	}

	sb.WriteString(fmt.Sprintf("**Summary:** %d pending · %d in progress · %d done · %d cancelled\n\n",
		pending, inProgress, done, cancelled))

	priorityLabel := map[int]string{1: "🔴 high", 2: "🟡 medium", 3: "🟢 low"}
	statusIcon := map[TodoStatus]string{
		TodoStatusPending:    "○",
		TodoStatusInProgress: "◎",
		TodoStatusDone:       "✓",
		TodoStatusCancelled:  "✗",
	}

	for _, item := range items {
		icon := statusIcon[item.Status]
		if icon == "" {
			icon = "○"
		}
		pri := priorityLabel[item.Priority]
		if pri == "" {
			pri = "🟡 medium"
		}
		sb.WriteString(fmt.Sprintf("- [%s] **%s** `%s` (%s)\n",
			icon, item.Content, item.ID, pri))
	}

	meta := TodoResponse{
		Items:   items,
		Total:   len(items),
		Pending: pending,
		Done:    done,
	}

	return WithResponseMetadata(NewTextResponse(sb.String()), meta), nil
}
