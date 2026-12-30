package session

import (
	"context"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const worktreeTimeout = 2 * time.Minute

func (h *Hub) ActiveReadonly() bool {
	return h.Transcript != nil && h.Transcript.Snapshot.ID == h.ActiveSessionID &&
		h.Transcript.Snapshot.Readonly
}

func (h *Hub) CanMoveToWorktree(id string) bool {
	s, ok := h.SessionByID(id)
	if !ok || s.Subagent || s.Ephemeral {
		return false
	}
	key := CanonicalProjectKey(s.Cwd)
	for cwd := range h.WorkspaceGit {
		if CanonicalProjectKey(cwd) == key {
			return true
		}
	}
	return false
}

func (h *Hub) MakeSessionWritable(id string) {
	if h.Client == nil || id == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, id, func() (*gateway.SessionSnapshot, error) {
			return h.Client.SetSessionAccess(ctx, id, gateway.AccessWrite)
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrSessionAccess(ErrorText(err.Error())))
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
		})
	}()
}

func (h *Hub) MoveSessionToWorktree(id string) {
	if h.Client == nil || id == "" {
		return
	}
	seq := h.SwitchSeq
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), worktreeTimeout)
		defer cancel()
		moved, err := h.Client.HandoffWorktree(ctx, id)
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrSessionWorktree(ErrorText(err.Error())))
				return
			}
			if moved.DirtySource {
				h.Notify("info", locales.SessionMovedDirty())
			}
			if h.SwitchSeq == seq {
				h.SelectSession(moved.SessionID)
			}
		})
	}()
}
