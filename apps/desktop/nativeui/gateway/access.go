package gateway

import (
	"context"
	"errors"
)

const (
	AccessReadonly = "readonly"
	AccessWrite    = "write"
)

type WorktreeHandoff struct {
	SessionID    string `json:"sessionId"`
	Cwd          string `json:"cwd"`
	WorktreePath string `json:"worktreePath"`
	DirtySource  bool   `json:"dirtySource"`
}

func (c *WSGatewayClient) SetSessionAccess(ctx context.Context, sessionID, access string) (*SessionSnapshot, error) {
	return c.sessionCommand(ctx, map[string]any{"command": "set_session_access", "sessionId": sessionID, "access": access})
}

func (c *WSGatewayClient) HandoffWorktree(ctx context.Context, sessionID string) (*WorktreeHandoff, error) {
	res, err := c.request(ctx, map[string]any{"command": "handoff_session_worktree", "sessionId": sessionID})
	if err != nil {
		return nil, err
	}
	if res == nil || res.Handoff == nil {
		return nil, errors.New("empty worktree handoff")
	}
	return res.Handoff, nil
}
