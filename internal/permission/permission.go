package permission

import (
	"errors"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
	"github.com/rzkyerl/ctrl-agent/internal/config"
	"github.com/rzkyerl/ctrl-agent/internal/pubsub"
)

var ErrorPermissionDenied = errors.New("permission denied")

type CreatePermissionRequest struct {
	SessionID   string `json:"session_id"`
	ToolName    string `json:"tool_name"`
	Description string `json:"description"`
	Action      string `json:"action"`
	Params      any    `json:"params"`
	Path        string `json:"path"`
}

type PermissionRequest struct {
	ID          string `json:"id"`
	SessionID   string `json:"session_id"`
	ToolName    string `json:"tool_name"`
	Description string `json:"description"`
	Action      string `json:"action"`
	Params      any    `json:"params"`
	Path        string `json:"path"`
}

type Service interface {
	pubsub.Subscriber[PermissionRequest]
	GrantPersistent(permission PermissionRequest)
	Grant(permission PermissionRequest)
	Deny(permission PermissionRequest)
	Request(opts CreatePermissionRequest) bool
	AutoApproveSession(sessionID string)
}

type permissionService struct {
	*pubsub.Broker[PermissionRequest]
	sessionPermissions  []PermissionRequest
	pendingRequests     sync.Map
	autoApproveSessions []string
}

func (s *permissionService) GrantPersistent(p PermissionRequest) {
	if ch, ok := s.pendingRequests.Load(p.ID); ok {
		ch.(chan bool) <- true
	}
	s.sessionPermissions = append(s.sessionPermissions, p)
}

func (s *permissionService) Grant(p PermissionRequest) {
	if ch, ok := s.pendingRequests.Load(p.ID); ok {
		ch.(chan bool) <- true
	}
}

func (s *permissionService) Deny(p PermissionRequest) {
	if ch, ok := s.pendingRequests.Load(p.ID); ok {
		ch.(chan bool) <- false
	}
}

func (s *permissionService) Request(opts CreatePermissionRequest) bool {
	if containsString(s.autoApproveSessions, opts.SessionID) {
		return true
	}

	dir := filepath.Dir(opts.Path)
	if dir == "." {
		dir = config.WorkingDirectory()
	}

	req := PermissionRequest{
		ID:          uuid.New().String(),
		SessionID:   opts.SessionID,
		ToolName:    opts.ToolName,
		Description: opts.Description,
		Action:      opts.Action,
		Params:      opts.Params,
		Path:        dir,
	}

	for _, p := range s.sessionPermissions {
		if p.ToolName == req.ToolName && p.Action == req.Action &&
			p.SessionID == req.SessionID && p.Path == req.Path {
			return true
		}
	}

	respCh := make(chan bool, 1)
	s.pendingRequests.Store(req.ID, respCh)
	defer s.pendingRequests.Delete(req.ID)

	s.Publish(pubsub.CreatedEvent, req)
	return <-respCh
}

func (s *permissionService) AutoApproveSession(sessionID string) {
	s.autoApproveSessions = append(s.autoApproveSessions, sessionID)
}

func containsString(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func NewPermissionService() Service {
	return &permissionService{
		Broker:             pubsub.NewBroker[PermissionRequest](),
		sessionPermissions: make([]PermissionRequest, 0),
	}
}
