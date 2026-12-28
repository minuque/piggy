package session

import (
	"context"
	"time"
)

func (h *Hub) ReattachSessionsAfterConnect() {
	working := make(map[string]bool)
	for id := range h.runningSince {
		working[id] = true
	}
	for id := range h.Buckets {
		working[id] = h.ShouldStayAttached(id)
	}
	for id, attach := range working {
		if attach && id != h.ActiveSessionID && !IsDraftSessionID(id) {
			h.ReattachAfterConnect(id)
		}
	}
	if h.ActiveSessionID != "" && !(h.parent != nil && IsDraftSessionID(h.ActiveSessionID)) {
		h.ReattachAfterConnect(h.ActiveSessionID)
	}
	if h.side != nil {
		h.side.mirror()
		h.side.ReattachSessionsAfterConnect()
	}
}

func (h *Hub) ReattachAfterConnect(sessionID string) {
	if h.Client == nil || sessionID == "" {
		return
	}
	b := h.Bucket(sessionID)
	h.loadHistory(b, sessionID, func() { h.reattachAfterHistory(sessionID) })
}

func (h *Hub) reattachAfterHistory(sessionID string) {
	after := h.Bucket(sessionID).historyAnchor()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.Client.AttachSession(ctx, sessionID, after)
		if err != nil {
			h.RunUI(func() {
				if h.followExternal(sessionID, err) {
					return
				}
				h.SyncWatchedSession()
			})
			return
		}
		h.RunUI(func() {
			b := h.Bucket(sessionID)
			b.Attached = true
			h.ApplySessionSnapshot(*snap)
			if h.ActiveSessionID == sessionID {
				h.RefreshContextUsage(sessionID)
				h.RefreshWorkspaceCommands(snap.Cwd, sessionID)
			} else if !h.ShouldStayAttached(sessionID) {
				h.RetireBackgroundSession(sessionID)
			}
		})
	}()
}
