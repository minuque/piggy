package session

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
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

func isNotAttachedError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "not attached to session")
}

func (h *Hub) runAttachedSessionCommand(ctx context.Context, sessionID string, fn func() (*gateway.SessionSnapshot, error)) (*gateway.SessionSnapshot, error) {
	snap, err := fn()
	if !isNotAttachedError(err) || h.Client == nil || sessionID == "" {
		return snap, err
	}
	attSnap, attErr := h.Client.AttachSession(ctx, sessionID, false, "")
	if attErr != nil {
		return nil, err
	}
	if attSnap != nil {
		h.RunUI(func() {
			if b := h.Bucket(sessionID); b != nil {
				b.Attached = true
			}
			h.ApplySessionSnapshot(*attSnap)
		})
	}
	return fn()
}

func (h *Hub) SelectSession(sessionID string) {
	if sessionID == "" || sessionID == h.ActiveSessionID {
		return
	}
	h.SwitchSeq++
	prev := h.ActiveSessionID
	h.SaveActiveToBucket()
	h.cleanupEmptyDraft(prev)
	h.ClearFinished(sessionID)

	detachPrev := false
	if prev != "" && !IsDraftSessionID(prev) {
		prevBucket := h.PeekBucket(prev)
		if prevBucket != nil && prevBucket.Attached && !prevBucket.ShouldStayAttached() {
			prevBucket.Attached = false
			detachPrev = true
		}
	}

	h.ActiveSessionID = sessionID
	h.emitActiveChanged()

	b := h.Bucket(sessionID)
	b.lastViewed = time.Now().UnixNano()
	defer h.TrimBuckets()
	h.SyncActiveFromBucket()
	h.emitComposerReset()
	h.restageRestoredAttachments(b)
	if IsDraftSessionID(sessionID) {
		b.HistoryReady = true
		h.LoadingSession = false
		h.Attaching = false
		h.SyncWatchedSession()
		h.emitTimelineChanged()
		h.emitSessionsChanged()
		h.emitStateChanged()
		if detachPrev && h.Client != nil {
			go func(id string) {
				ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
				defer cancel()
				_ = h.Client.DetachSession(ctx, id)
			}(prev)
		}
		h.RefreshWorkspaceCommands(DraftSessionCwd(sessionID), "")
		return
	}
	alreadyAttached := b.Attached
	h.LoadingSession = !b.HistoryReady && len(h.TranscriptItems) == 0
	h.Attaching = !alreadyAttached
	h.emitTimelineChanged()
	h.emitSessionsChanged()
	h.emitStateChanged()

	if h.Client == nil {
		h.LoadingSession = false
		h.Attaching = false
		h.emitStateChanged()
		return
	}

	if detachPrev {
		go func(id string) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_ = h.Client.DetachSession(ctx, id)
		}(prev)
	}
	if alreadyAttached {
		h.LoadSessionHistory(sessionID, true)
		h.Attaching = false
		h.SyncWatchedSession()
		h.RefreshContextUsage(sessionID)
		if b.Transcript != nil {
			h.RefreshWorkspaceCommands(b.Transcript.Snapshot.Cwd, sessionID)
		}
		return
	}

	h.loadHistory(b, sessionID, func() { h.attachAfterHistory(sessionID) })
}

func (h *Hub) attachAfterHistory(sessionID string) {
	after := h.Bucket(sessionID).historyAnchor()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.Client.AttachSession(ctx, sessionID, false, after)
		if err != nil {
			h.RunUI(func() {
				if h.ActiveSessionID == sessionID {
					h.LoadingSession = false
					h.Attaching = false
					h.Notify("error", locales.ErrOpenSession(err.Error()))
					h.SyncWatchedSession()
					h.emitStateChanged()
				}
			})
			return
		}
		h.RunUI(func() {
			cur := h.Bucket(sessionID)
			cur.Attached = true
			if h.ActiveSessionID == sessionID {
				h.LoadingSession = false
				h.Attaching = false
				h.ApplySessionSnapshot(*snap)
				h.RefreshContextUsage(sessionID)
				h.RefreshWorkspaceCommands(snap.Cwd, sessionID)
			} else {
				h.ApplySessionSnapshot(*snap)
				if !cur.ShouldStayAttached() {
					h.RetireBackgroundSession(sessionID)
				}
			}
		})
	}()
}

func (h *Hub) TakeoverSession(sessionID string) {
	if h.Client == nil || sessionID == "" || IsDraftSessionID(sessionID) {
		return
	}
	after := h.Bucket(sessionID).historyAnchor()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.Client.AttachSession(ctx, sessionID, true, after)
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrOpenSession(err.Error()))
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
			}
			h.SyncWatchedSession()
			h.emitStateChanged()
		})
	}()
}

func (h *Hub) CreateSession(cwd string) {
	if h.Client == nil {
		return
	}
	if cwd == "" {
		cwd = h.ActiveCwd()
	}
	h.startSession(func(ctx context.Context) (*gateway.SessionSnapshot, error) {
		return h.Client.CreateSession(ctx, cwd)
	}, locales.ErrCreateSession)
}

func (h *Hub) ForkSession(entryID string) {
	sourceID := h.ActiveSessionID
	if h.Client == nil || sourceID == "" || IsDraftSessionID(sourceID) {
		return
	}
	h.startSession(func(ctx context.Context) (*gateway.SessionSnapshot, error) {
		return h.Client.ForkSession(ctx, sourceID, entryID)
	}, locales.ErrForkSession)
}

func (h *Hub) startSession(open func(context.Context) (*gateway.SessionSnapshot, error), failure func(string) string) {
	h.SwitchSeq++
	seq := h.SwitchSeq
	prev := h.ActiveSessionID
	h.SaveActiveToBucket()
	detachPrev := false
	if prev != "" {
		prevBucket := h.PeekBucket(prev)
		if prevBucket != nil && prevBucket.Attached && !prevBucket.ShouldStayAttached() {
			prevBucket.Attached = false
			detachPrev = true
		}
	}
	h.LoadingSession = true
	h.emitStateChanged()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if detachPrev {
			_ = h.Client.DetachSession(ctx, prev)
		}
		snap, err := open(ctx)
		if err != nil {
			h.RunUI(func() {
				if h.SwitchSeq == seq {
					h.LoadingSession = false
					h.emitStateChanged()
				}
				h.Notify("error", failure(err.Error()))
			})
			return
		}
		h.RunUI(func() {
			if h.SwitchSeq != seq {
				b := h.Bucket(snap.ID)
				b.Attached = true
				h.ApplySessionSnapshot(*snap)
				if !b.ShouldStayAttached() {
					h.RetireBackgroundSession(snap.ID)
				}
				return
			}
			h.LoadingSession = false
			h.Attaching = false
			h.ActiveSessionID = snap.ID
			h.upsertSessionFromSnapshot(*snap)
			b := h.Bucket(snap.ID)
			b.Attached = true
			b.HistoryReady = true
			h.emitActiveChanged()
			h.SyncActiveFromBucket()
			h.emitComposerReset()
			h.ApplySessionSnapshot(*snap)
			h.RefreshWorkspaceCommands(snap.Cwd, snap.ID)
			h.emitSessionsChanged()
		})
	}()
}

func (h *Hub) RenameSession(id, name string) {
	if h.Client == nil || id == "" || IsDraftSessionID(id) {
		return
	}
	trimmed := strings.TrimSpace(name)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := h.Client.RenameSession(ctx, id, trimmed); err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrRename(err.Error()))
			})
			return
		}
		h.RunUI(func() {
			for i := range h.Sessions {
				if h.Sessions[i].ID == id {
					h.Sessions[i].SessionName = trimmed
					break
				}
			}
			if b := h.PeekBucket(id); b != nil && b.Transcript != nil {
				b.Transcript.Snapshot.Name = trimmed
			}
			if h.Transcript != nil && h.Transcript.Snapshot.ID == id {
				h.Transcript.Snapshot.Name = trimmed
			}
			h.emitSessionsChanged()
			h.emitStateChanged()
		})
	}()
}

type archiveNoticeMode int

const (
	archiveNoticeAction archiveNoticeMode = iota
	archiveNoticePlain
)

func (h *Hub) ToggleArchiveSession(id string) {
	h.toggleArchiveSession(id, archiveNoticeAction)
}

func (h *Hub) toggleArchiveSession(id string, mode archiveNoticeMode) {
	if h.Client == nil || id == "" || IsDraftSessionID(id) {
		return
	}
	_, isArchived := h.Archives[id]
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var (
			next map[string]int64
			err  error
		)
		if isArchived {
			next, err = h.Client.PatchSessionArchives(ctx, nil, []string{id})
		} else {
			next, err = h.Client.PatchSessionArchives(ctx, []string{id}, nil)
		}
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrArchive(err.Error()))
			})
			return
		}
		h.RunUI(func() {
			if next != nil {
				h.Archives = next
			}
			h.emitSessionsChanged()
			text := locales.SessionArchived()
			if isArchived {
				text = locales.SessionRestored()
			}
			switch mode {
			case archiveNoticePlain:
				h.Notify("success", text)
			case archiveNoticeAction:
				if h.Hooks.OnActionNotice != nil {
					sid := id
					h.Hooks.OnActionNotice("success", text, locales.CommonUndo(), func() {
						h.toggleArchiveSession(sid, archiveNoticePlain)
					})
				}
			}
		})
	}()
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
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := h.Client.DeleteSession(ctx, id); err != nil {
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
			h.scheduleComposerPersist()
			next := h.Sessions[:0]
			for _, s := range h.Sessions {
				if s.ID != id {
					next = append(next, s)
				}
			}
			h.Sessions = next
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
		if CanonicalProjectKey(s.Cwd) == key {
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
		if CanonicalProjectKey(s.Cwd) != key {
			continue
		}
		if !h.CanDeleteSession(s.ID) {
			skipped++
			continue
		}
		persistedIDs = append(persistedIDs, s.ID)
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
			err := h.Client.DeleteSession(ctx, id)
			cancel()
			if err != nil {
				failed++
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

func (h *Hub) RemoveExtDialog(id string) {
	filtered := h.ExtDialogs[:0]
	for _, d := range h.ExtDialogs {
		if d.Request.ID != id {
			filtered = append(filtered, d)
		}
	}
	h.ExtDialogs = filtered
	h.emitStateChanged()
}

func (h *Hub) RespondExtDialog(d *PendingExtensionDialog, resp gateway.ExtensionUIResponse) {
	sessionID := d.SessionID
	h.answeredExt[d.Request.ID] = sessionID
	h.RemoveExtDialog(d.Request.ID)
	if h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := h.Client.RespondExtensionUI(ctx, sessionID, resp); err != nil {
			h.RunUI(func() {
				delete(h.answeredExt, resp.ID)
				h.Notify("error", locales.ErrExtensionReply(err.Error()))
			})
		}
	}()
}
