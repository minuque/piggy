package session

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (h *Hub) PushPromptHistory(sessionID, text string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || sessionID == "" {
		return
	}
	b := h.Bucket(sessionID)
	if len(b.PromptHistory) > 0 && b.PromptHistory[len(b.PromptHistory)-1] == trimmed {
		b.HistoryCursor = -1
		return
	}
	b.PromptHistory = append(b.PromptHistory, trimmed)
	if len(b.PromptHistory) > MaxPromptHistory {
		b.PromptHistory = b.PromptHistory[len(b.PromptHistory)-MaxPromptHistory:]
	}
	b.HistoryCursor = -1
	b.HistorySavedDraft = ""
}

func (h *Hub) NavigatePromptHistory(dir int) (string, bool) {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil || len(b.PromptHistory) == 0 {
		return "", false
	}
	if dir < 0 {
		if b.HistoryCursor == -1 {
			b.HistorySavedDraft = h.Draft
			b.HistoryCursor = len(b.PromptHistory) - 1
		} else if b.HistoryCursor > 0 {
			b.HistoryCursor--
		} else {
			return "", false
		}
		return b.PromptHistory[b.HistoryCursor], true
	}
	if b.HistoryCursor == -1 {
		return "", false
	}
	if b.HistoryCursor < len(b.PromptHistory)-1 {
		b.HistoryCursor++
		return b.PromptHistory[b.HistoryCursor], true
	}
	b.HistoryCursor = -1
	return b.HistorySavedDraft, true
}

func (h *Hub) ActiveQueue() []gateway.QueuedMessage {
	if h.Transcript == nil {
		return nil
	}
	return h.Transcript.Snapshot.Queue
}

func (h *Hub) MoveQueued(queueID string, index int) {
	h.reorderQueueLocally(queueID, index)
	h.runQueueCommand(func(ctx context.Context, sessionID string) (*gateway.SessionSnapshot, error) {
		return h.Client.MoveQueued(ctx, sessionID, queueID, index)
	})
}

func (h *Hub) reorderQueueLocally(queueID string, index int) {
	if h.Transcript == nil {
		return
	}
	queue := h.Transcript.Snapshot.Queue
	var slots []int
	var follows []gateway.QueuedMessage
	for i, q := range queue {
		if q.Kind != "steer" {
			slots = append(slots, i)
			follows = append(follows, q)
		}
	}
	from := slices.IndexFunc(follows, func(q gateway.QueuedMessage) bool { return q.ID == queueID })
	if from < 0 {
		return
	}
	moved := follows[from]
	follows = slices.Delete(follows, from, from+1)
	follows = slices.Insert(follows, min(max(index, 0), len(follows)), moved)
	next := slices.Clone(queue)
	for k, at := range slots {
		next[at] = follows[k]
	}
	h.Transcript.Snapshot.Queue = next
	h.emitTimelineChanged()
}

func (h *Hub) RemoveQueued(queueID string) {
	h.runQueueCommand(func(ctx context.Context, sessionID string) (*gateway.SessionSnapshot, error) {
		return h.Client.RemoveQueued(ctx, sessionID, queueID)
	})
}

func (h *Hub) SteerQueued(queueID string) {
	h.runQueueCommand(func(ctx context.Context, sessionID string) (*gateway.SessionSnapshot, error) {
		return h.Client.SteerQueued(ctx, sessionID, queueID)
	})
}

func (h *Hub) PullQueued(queueID string) {
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	batch := h.ensureAttachmentBatch()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var restored *gateway.RestoredDraft
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			snap, r, err := h.Client.PullQueued(ctx, sessionID, queueID, batch)
			restored = r
			return snap, err
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrQueue(err.Error()))
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
			h.restoreDraft(sessionID, restored)
		})
	}()
}

func (h *Hub) FirstSteerableQueued() string {
	for _, q := range h.ActiveQueue() {
		if q.Kind != "steer" && q.Text != "" {
			return q.ID
		}
	}
	return ""
}

func (h *Hub) SteerFirstQueued() bool {
	id := h.FirstSteerableQueued()
	if id == "" {
		return false
	}
	h.SteerQueued(id)
	return true
}

func (h *Hub) PullLastQueued() bool {
	queue := h.ActiveQueue()
	if len(queue) == 0 {
		return false
	}
	h.PullQueued(queue[len(queue)-1].ID)
	return true
}

func (h *Hub) runQueueCommand(run func(ctx context.Context, sessionID string) (*gateway.SessionSnapshot, error)) {
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return run(ctx, sessionID)
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrQueue(err.Error()))
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
		})
	}()
}

func (h *Hub) ensureAttachmentBatch() string {
	if h.AttachmentBatch == "" {
		h.AttachmentBatch = fmt.Sprintf("batch-%d", time.Now().UnixNano())
		h.SaveActiveToBucket()
	}
	return h.AttachmentBatch
}

func (h *Hub) restoreDraft(sessionID string, restored *gateway.RestoredDraft) {
	if restored == nil {
		return
	}
	atts := make([]StagedAttachment, 0, len(restored.Attachments))
	for _, a := range restored.Attachments {
		atts = append(atts, StagedAttachment{Key: h.AttachmentKey(a.ID), ID: a.ID, Name: a.Name, MimeType: a.MimeType, Size: a.Size})
	}
	join := func(draft string) string {
		return strings.TrimSpace(strings.Join(slices.DeleteFunc([]string{strings.TrimSpace(draft), restored.Text}, func(s string) bool { return s == "" }), "\n\n"))
	}
	if sessionID != h.ActiveSessionID {
		b := h.PeekBucket(sessionID)
		if b == nil {
			return
		}
		b.Draft = join(b.Draft)
		if restored.AttachmentBatch != "" {
			b.AttachmentBatch = restored.AttachmentBatch
			b.Attachments = append(b.Attachments, atts...)
		}
		return
	}
	if h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	h.Draft = join(h.Draft)
	if restored.AttachmentBatch != "" {
		h.AttachmentBatch = restored.AttachmentBatch
		h.Attachments = append(h.Attachments, atts...)
	}
	h.emitComposerReset()
	h.SaveActiveToBucket()
	h.emitStateChanged()
}

func (h *Hub) pushEcho(sessionID, msg string, atts []StagedAttachment) string {
	b := h.PeekBucket(sessionID)
	if b == nil {
		return ""
	}
	keys := make([]string, len(atts))
	for i, a := range atts {
		keys[i] = a.Key
	}
	id := fmt.Sprintf("echo-%d", time.Now().UnixNano())
	b.PendingEchoes = append(b.PendingEchoes, pendingEcho{
		item: gateway.TranscriptItem{
			ID:        id,
			Role:      "user",
			Content:   echoContent(msg, atts, h.imageKeys(atts)),
			Timestamp: time.Now().UnixMilli(),
		},
		text:           msg,
		attachmentKeys: keys,
	})
	return id
}

func (h *Hub) refreshShowingItems(sessionID string) {
	if sessionID != h.ActiveSessionID {
		return
	}
	b := h.PeekBucket(sessionID)
	if b == nil {
		return
	}
	h.TranscriptItems = b.Items()
	h.emitTimelineChanged()
}

func (h *Hub) failSubmit(sessionID, echoID, msg, batch string, atts []StagedAttachment) {
	if b := h.PeekBucket(sessionID); b != nil {
		b.dropEchoByID(echoID)
	}
	h.refreshShowingItems(sessionID)
	restored := make([]gateway.QueuedAttachment, 0, len(atts))
	for _, a := range atts {
		restored = append(restored, gateway.QueuedAttachment{ID: a.ID, Name: a.Name, MimeType: a.MimeType, Size: a.Size})
	}
	h.restoreDraft(sessionID, &gateway.RestoredDraft{Text: msg, AttachmentBatch: batch, Attachments: restored})
}

func (h *Hub) SubmitText(raw string) {
	h.SubmitTextWithMode(raw, false)
}

func (h *Hub) SubmitTextWithMode(raw string, forceSteer bool) {
	msg := strings.TrimSpace(raw)
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	if len(h.Pasted) > 0 {
		msg = strings.TrimSpace(strings.Join(append([]string{msg}, h.Pasted...), "\n\n"))
		h.Pasted = nil
		defer h.emitStateChanged()
	}
	if msg == "/compact" {
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.RunCompact("")
		return
	}
	if msg == "/reload" {
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.RunReload()
		return
	}
	if msg == "/new" {
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.OpenDraftSession("")
		return
	}
	phase := h.CurrentPhase()
	batch := ""
	if len(h.Attachments) > 0 {
		batch = h.AttachmentBatch
	}
	if msg == "" && batch == "" {
		return
	}
	isDraft := IsDraftSessionID(sessionID)
	draftCwd := DraftSessionCwd(sessionID)
	var draftModel gateway.ModelRef
	var draftThinking string
	if b := h.PeekBucket(sessionID); isDraft && b != nil {
		draftModel, draftThinking = b.DraftModel, b.DraftThinking
	}
	echoAttachments := slices.Clone(h.Attachments)
	uploads := h.pendingUploads(echoAttachments)
	h.noteSentImages(sessionID, msg, echoAttachments)
	h.PushPromptHistory(sessionID, msg)
	h.Draft = ""
	h.emitComposerReset()
	if batch != "" {
		h.ClearAttachments(false)
	}
	h.SaveActiveToBucket()
	echoID := ""
	if isDraft || phase == "idle" {
		echoID = h.pushEcho(sessionID, msg, echoAttachments)
	}
	if echoID != "" {
		h.refreshShowingItems(sessionID)
	}

	if isDraft {
		h.emitScrollToEnd()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			sent, upErr := awaitUploads(ctx, echoAttachments, uploads)
			if upErr != nil {
				h.RunUI(func() {
					h.failSubmit(sessionID, echoID, msg, batch, sent)
					h.Notify("error", locales.ErrAttachment(upErr.Error()))
				})
				return
			}
			created, err := h.Client.CreateSession(ctx, draftCwd)
			if err != nil {
				h.RunUI(func() {
					h.failSubmit(sessionID, echoID, msg, batch, sent)
					h.Notify("error", locales.ErrCreateSession(err.Error()))
				})
				return
			}
			realID := created.ID
			h.RunUI(func() {
				delete(h.Drafts, sessionID)
				delete(h.savedDrafts, sessionID)
				oldBucket := h.PeekBucket(sessionID)
				delete(h.Buckets, sessionID)
				h.scheduleComposerPersist()
				h.upsertSessionFromSnapshot(*created)
				nb := h.Bucket(realID)
				nb.Attached = true
				nb.HistoryReady = true
				if oldBucket != nil {
					nb.PromptHistory = oldBucket.PromptHistory
					nb.PendingEchoes = oldBucket.PendingEchoes
				}
				if h.ActiveSessionID == sessionID {
					h.ActiveSessionID = realID
					h.emitActive(true)
					h.SyncActiveFromBucket()
				}
				h.ApplySessionSnapshot(*created)
				h.RefreshWorkspaceCommands(created.Cwd, realID)
				h.emitSessionsChanged()
			})
			if draftModel.ID != "" && draftModel != created.Model {
				h.applyDraftSetting(ctx, realID, func() (*gateway.SessionSnapshot, error) {
					return h.Client.SetModel(ctx, realID, draftModel)
				}, locales.ErrSwitchModel)
			}
			if draftThinking != "" && draftThinking != created.ThinkingLevel {
				h.applyDraftSetting(ctx, realID, func() (*gateway.SessionSnapshot, error) {
					return h.Client.SetThinkingLevel(ctx, realID, draftThinking)
				}, locales.ErrSwitchThinking)
			}
			snap, err := h.runAttachedSessionCommand(ctx, realID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.Prompt(context.Background(), realID, msg, batch)
			})
			if err != nil {
				h.RunUI(func() {
					h.failSubmit(realID, echoID, msg, batch, sent)
					h.MarkFinished(realID, "error")
					h.Notify("error", locales.ErrSend(err.Error()))
					h.emitSessionsChanged()
				})
				return
			}
			if snap != nil {
				h.RunUI(func() {
					if b := h.PeekBucket(realID); b != nil {
						b.dropEchoByID(echoID)
					}
					h.ApplySessionSnapshot(*snap)
					if h.ActiveSessionID == realID {
						h.RefreshContextUsage(realID)
					}
					if strings.HasPrefix(msg, "/") {
						h.LoadSessionHistory(realID, true)
					}
				})
			}
		}()
		return
	}

	h.emitScrollToEnd()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		sent, upErr := awaitUploads(ctx, echoAttachments, uploads)
		if upErr != nil {
			h.RunUI(func() {
				h.failSubmit(sessionID, echoID, msg, batch, sent)
				h.Notify("error", locales.ErrAttachment(upErr.Error()))
			})
			return
		}
		var (
			snap *gateway.SessionSnapshot
			err  error
		)
		switch {
		case phase != "idle" && forceSteer:
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.Steer(ctx, sessionID, msg, batch)
			})
		case phase != "idle":
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.FollowUp(ctx, sessionID, msg, batch)
			})
		default:
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.Prompt(context.Background(), sessionID, msg, batch)
			})
		}
		if err != nil {
			h.RunUI(func() {
				h.failSubmit(sessionID, echoID, msg, batch, sent)
				if phase != "idle" {
					h.Notify("error", locales.ErrQueue(err.Error()))
					return
				}
				h.MarkFinished(sessionID, "error")
				h.Notify("error", locales.ErrSend(err.Error()))
				h.emitSessionsChanged()
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				if b := h.PeekBucket(sessionID); b != nil {
					b.dropEchoByID(echoID)
				}
				h.ApplySessionSnapshot(*snap)
				if h.ActiveSessionID == sessionID {
					h.RefreshContextUsage(sessionID)
				}
				if strings.HasPrefix(msg, "/") {
					h.LoadSessionHistory(sessionID, true)
				}
			})
		}
	}()
}

func (h *Hub) AbortTurn() {
	if h.ActiveSessionID == "" || h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	batch := h.ensureAttachmentBatch()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var restored *gateway.RestoredDraft
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			snap, r, err := h.Client.Abort(ctx, sessionID, batch)
			restored = r
			return snap, err
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrStop(err.Error()))
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
			h.restoreDraft(sessionID, restored)
		})
	}()
}

func (h *Hub) applyDraftSetting(ctx context.Context, sessionID string, run func() (*gateway.SessionSnapshot, error), errText func(string) string) {
	snap, err := h.runAttachedSessionCommand(ctx, sessionID, run)
	h.RunUI(func() {
		if err != nil {
			h.Notify("error", errText(err.Error()))
			return
		}
		if snap != nil {
			h.ApplySessionSnapshot(*snap)
		}
	})
}
