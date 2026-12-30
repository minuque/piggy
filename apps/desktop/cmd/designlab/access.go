package main

import (
	"context"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (c *labClient) SetSessionAccess(_ context.Context, id, access string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, err := c.session(id)
	if err != nil {
		return nil, err
	}
	s.readonly = access == gateway.AccessReadonly
	snap := c.snapshotLocked(s)
	return &snap, nil
}

func (c *labClient) HandoffWorktree(_ context.Context, id string) (*gateway.WorktreeHandoff, error) {
	return &gateway.WorktreeHandoff{SessionID: id, Cwd: labCwdOther, WorktreePath: labCwdOther}, nil
}
