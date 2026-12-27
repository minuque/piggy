package session

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func sessionDeleteError(err error) string {
	var httpErr *gateway.HTTPError
	if !errors.As(err, &httpErr) {
		return err.Error()
	}
	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal([]byte(httpErr.Body), &body) == nil && body.Message != "" {
		return body.Message
	}
	return err.Error()
}

func (h *Hub) DeleteSession(id string, onDeleted func(id string)) {
	if id == "" {
		return
	}
	if IsDraftSessionID(id) {
		h.DiscardDraft(id)
		if onDeleted != nil {
			onDeleted(id)
		}
		return
	}
	if h.Client == nil {
		return
	}
	detach := false
	after := ""
	if b := h.PeekBucket(id); b != nil && b.Attached {
		b.Attached = false
		detach = true
		after = b.historyAnchor()
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if detach {
			if err := h.Client.DetachSession(ctx, id); err != nil && !isNotAttachedError(err) {
				h.RunUI(func() {
					h.Notify("error", locales.ErrDeleteSession(sessionDeleteError(err)))
				})
				return
			}
		}
		if err := h.Client.DeleteSession(ctx, id); err != nil {
			if detach {
				h.restoreAttachment(id, after)
			}
			h.RunUI(func() {
				h.Notify("error", locales.ErrDeleteSession(sessionDeleteError(err)))
			})
			return
		}
		h.RunUI(func() {
			delete(h.Archives, id)
			delete(h.Cards, id)
			delete(h.Buckets, id)
			delete(h.savedDrafts, id)
			delete(h.Finished, id)
			h.scheduleComposerPersist()
			next := h.Sessions[:0]
			for _, s := range h.Sessions {
				if s.ID != id {
					next = append(next, s)
				}
			}
			h.Sessions = next
			h.Subagents = slices.DeleteFunc(h.Subagents, func(s gateway.SessionMetadata) bool { return s.ID == id })
			if h.ActiveSessionID == id {
				h.ActiveSessionID = ""
				h.SyncActiveFromBucket()
				h.SyncWatchedSession()
				h.emitTimelineChanged()
				h.emitStateChanged()
			}
			h.SyncCloseGuard()
			if onDeleted != nil {
				onDeleted(id)
			}
			h.emitSessionsChanged()
		})
	}()
}

func (h *Hub) ProjectSessionCount(cwd string) int {
	key := CanonicalProjectKey(cwd)
	if key == "" {
		return 0
	}
	count := 0
	for _, s := range h.Sessions {
		if CanonicalProjectKey(s.ProjectDir()) == key {
			count++
		}
	}
	for _, d := range h.Drafts {
		if CanonicalProjectKey(d.Cwd) == key {
			count++
		}
	}
	return count
}

func (h *Hub) DeleteProjectSessions(cwd string, onDone func(deletedIDs []string, failed int)) {
	key := CanonicalProjectKey(cwd)
	if key == "" {
		if onDone != nil {
			onDone(nil, 0)
		}
		return
	}
	var draftIDs, persistedIDs []string
	for id, d := range h.Drafts {
		if CanonicalProjectKey(d.Cwd) == key {
			draftIDs = append(draftIDs, id)
		}
	}
	skipped := 0
	for _, s := range h.Sessions {
		if CanonicalProjectKey(s.ProjectDir()) != key {
			continue
		}
		if !h.CanDeleteSession(s.ID) {
			skipped++
			continue
		}
		persistedIDs = append(persistedIDs, s.ID)
	}
	attached := make(map[string]string)
	for _, id := range persistedIDs {
		if b := h.PeekBucket(id); b != nil && b.Attached {
			b.Attached = false
			attached[id] = b.historyAnchor()
		}
	}

	activeCleared := false
	for _, id := range draftIDs {
		delete(h.Drafts, id)
		delete(h.Buckets, id)
		delete(h.savedDrafts, id)
		if h.ActiveSessionID == id {
			h.ActiveSessionID = ""
			activeCleared = true
		}
	}
	if len(draftIDs) > 0 {
		h.scheduleComposerPersist()
	}

	if len(persistedIDs) == 0 || h.Client == nil {
		if activeCleared {
			h.SyncActiveFromBucket()
			h.SyncWatchedSession()
			h.emitComposerReset()
			h.emitTimelineChanged()
			h.emitStateChanged()
		}
		if onDone != nil {
			onDone(draftIDs, skipped)
		}
		h.emitSessionsChanged()
		return
	}

	go func() {
		deleted := make([]string, 0, len(persistedIDs))
		failed := 0
		for _, id := range persistedIDs {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			after, wasAttached := attached[id]
			detached := false
			var err error
			if wasAttached {
				if err = h.Client.DetachSession(ctx, id); isNotAttachedError(err) {
					err = nil
				}
				detached = err == nil
			}
			if err == nil {
				err = h.Client.DeleteSession(ctx, id)
			}
			cancel()
			if err != nil {
				failed++
				if detached {
					h.restoreAttachment(id, after)
				}
				continue
			}
			deleted = append(deleted, id)
		}
		h.RunUI(func() {
			deletedSet := make(map[string]struct{}, len(deleted))
			for _, id := range deleted {
				deletedSet[id] = struct{}{}
				delete(h.Archives, id)
				delete(h.Cards, id)
				delete(h.Buckets, id)
				delete(h.savedDrafts, id)
				delete(h.Finished, id)
				if h.ActiveSessionID == id {
					h.ActiveSessionID = ""
					activeCleared = true
				}
			}
			if len(deletedSet) > 0 {
				next := h.Sessions[:0]
				for _, s := range h.Sessions {
					if _, removed := deletedSet[s.ID]; !removed {
						next = append(next, s)
					}
				}
				h.Sessions = next
			}
			if activeCleared {
				h.SyncActiveFromBucket()
				h.SyncWatchedSession()
				h.emitComposerReset()
				h.emitTimelineChanged()
				h.emitStateChanged()
			}
			if len(deleted) > 0 {
				h.scheduleComposerPersist()
			}
			h.SyncCloseGuard()
			allDeleted := append(draftIDs, deleted...)
			if onDone != nil {
				onDone(allDeleted, failed+skipped)
			}
			h.emitSessionsChanged()
		})
	}()
}

func (h *Hub) restoreAttachment(sessionID, after string) {
	if h.Client == nil || sessionID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := h.Client.AttachSession(ctx, sessionID, after)
		if err != nil {
			return
		}
		h.RunUI(func() {
			b := h.PeekBucket(sessionID)
			if b == nil {
				return
			}
			b.Attached = true
			h.ApplySessionSnapshot(*snap)
			h.SyncWatchedSession()
			h.emitSessionsChanged()
			h.emitStateChanged()
		})
	}()
}
