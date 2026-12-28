package main

import (
	"context"
	"net/http"
	"slices"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (c *labClient) SessionRemoval(_ context.Context, ids []string) (gateway.SessionRemoval, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	removal := gateway.SessionRemoval{}
	for _, s := range c.world.sessions {
		if slices.Contains(ids, s.meta.ID) {
			removal.Files += s.folderFiles
			if s.folderFiles > 0 {
				removal.Folder = s.meta.Cwd
			}
		} else if s.meta.Subagent && slices.Contains(ids, s.meta.ParentSessionID) {
			removal.Subagents++
		} else if s.meta.SideChat && slices.Contains(ids, s.meta.SideChatParentID) {
			removal.SideChats++
		}
	}
	return removal, nil
}

func (c *labClient) DeleteSessions(ctx context.Context, ids []string, discardFiles bool) (*gateway.DeleteSessionsResponse, error) {
	if removal, _ := c.SessionRemoval(ctx, ids); removal.Files > 0 && !discardFiles {
		return nil, &gateway.HTTPError{Status: http.StatusConflict, Body: `{"code":"SESSION_FILES"}`}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	resp := &gateway.DeleteSessionsResponse{}
	c.world.sessions = slices.DeleteFunc(c.world.sessions, func(s *labSession) bool {
		gone := slices.Contains(ids, s.meta.ID) || s.meta.Subagent && slices.Contains(ids, s.meta.ParentSessionID) ||
			s.meta.SideChat && slices.Contains(ids, s.meta.SideChatParentID)
		if gone {
			resp.Deleted = append(resp.Deleted, s.meta.ID)
			delete(c.byID, s.meta.ID)
		}
		return gone
	})
	return resp, nil
}
