package session

import (
	"cmp"
	"context"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/internal/benchprobe"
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
	attSnap, attErr := h.Client.AttachSession(ctx, sessionID, "")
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
	if sessionID == "" {
		return
	}
	if meta, ok := h.sideChat(sessionID); ok {
		if h.Hooks.OpenSideChat != nil {
			h.ClearFinished(sessionID)
			h.Hooks.OpenSideChat(meta.SideChatParentID, sessionID)
		}
		return
	}
	if sessionID == h.ActiveSessionID {
		return
	}
	benchprobe.Start("switch")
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
	b := h.Bucket(sessionID)
	b.lastViewed = time.Now().UnixNano()
	defer h.TrimBuckets()
	h.SyncActiveFromBucket()
	h.emitActiveChanged()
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
		benchprobe.End("switch")
		return
	}

	h.loadHistory(b, sessionID, nil)
	h.attachAfterHistory(sessionID)
}

func (h *Hub) attachAfterHistory(sessionID string) {
	after := h.Bucket(sessionID).historyAnchor()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := h.Client.AttachSession(ctx, sessionID, after)
		if err != nil {
			h.RunUI(func() {
				cur := h.Bucket(sessionID)
				if h.ActiveSessionID == sessionID {
					h.LoadingSession = false
					h.Attaching = false
				}
				if h.followExternal(sessionID, err) {
					return
				}
				if h.ActiveSessionID == sessionID {
					if !cur.HistoryFailed {
						if cur.historyPending > 0 {
							cur.pendingAttachErr = err.Error()
						} else {
							h.Notify("error", locales.ErrOpenSession(err.Error()))
						}
					}
					h.SyncWatchedSession()
					h.emitStateChanged()
				}
			})
			return
		}
		h.RunUI(func() {
			cur := h.Bucket(sessionID)
			cur.Attached = true
			cur.pendingAttachErr = ""
			if h.ActiveSessionID == sessionID {
				h.LoadingSession = false
				h.Attaching = false
				h.ApplySessionSnapshot(*snap)
				benchprobe.End("switch")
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

func (h *Hub) CreateSession(cwd string) {
	if h.Client == nil {
		return
	}
	if cwd == "" && h.ActiveNoProject() {
		h.OpenProjectDraft("")
		return
	}
	if cwd == "" {
		cwd = cmp.Or(h.ActiveCwd(), h.HomeTargetCwd())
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
			h.SyncActiveFromBucket()
			h.emitActiveChanged()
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
			for i := range h.SideChats {
				if h.SideChats[i].ID == id {
					h.SideChats[i].SessionName = trimmed
					break
				}
			}
			if b := h.PeekBucket(id); b != nil && b.Transcript != nil {
				b.Transcript.Snapshot.Name = trimmed
			}
			if h.Transcript != nil && h.Transcript.Snapshot.ID == id {
				h.Transcript.Snapshot.Name = trimmed
			}
			if h.side != nil {
				if b := h.side.PeekBucket(id); b != nil && b.Transcript != nil {
					b.Transcript.Snapshot.Name = trimmed
				}
				if h.side.Transcript != nil && h.side.Transcript.Snapshot.ID == id {
					h.side.Transcript.Snapshot.Name = trimmed
				}
			}
			h.emitSessionsChanged()
			h.emitStateChanged()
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
