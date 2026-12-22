package session

import (
	"context"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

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
		if prevBucket != nil && prevBucket.Attached && !h.ShouldStayAttached(prev) {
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
		if !b.HistoryReady {
			h.LoadSessionHistory(sessionID, false)
		}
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
				if !h.ShouldStayAttached(sessionID) {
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
	h.startSession(func(ctx context.Context) (*gateway.SessionSnapshot, string, error) {
		snap, err := h.Client.CreateSession(ctx, cwd)
		return snap, "", err
	}, locales.ErrCreateSession)
}

func (h *Hub) ForkSession(entryID string) {
	sourceID := h.ActiveSessionID
	if h.Client == nil || sourceID == "" || IsDraftSessionID(sourceID) {
		return
	}
	h.startSession(func(ctx context.Context) (*gateway.SessionSnapshot, string, error) {
		return h.Client.ForkSession(ctx, sourceID, entryID)
	}, locales.ErrForkSession)
}

func (h *Hub) startSession(open func(context.Context) (*gateway.SessionSnapshot, string, error), failure func(string) string) {
	h.SwitchSeq++
	seq := h.SwitchSeq
	prev := h.ActiveSessionID
	h.SaveActiveToBucket()
	detachPrev := false
	if prev != "" {
		prevBucket := h.PeekBucket(prev)
		if prevBucket != nil && prevBucket.Attached && !h.ShouldStayAttached(prev) {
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
		snap, editorText, err := open(ctx)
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
				if editorText != "" {
					b.Draft = editorText
				}
				h.ApplySessionSnapshot(*snap)
				if !h.ShouldStayAttached(snap.ID) {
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
			if editorText != "" {
				b.Draft = editorText
			}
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
