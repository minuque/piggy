package session

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/internal/benchprobe"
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

func (h *Hub) InterruptQueued(queueID string) {
	h.runQueueCommand(func(ctx context.Context, sessionID string) (*gateway.SessionSnapshot, error) {
		return h.Client.InterruptQueued(ctx, sessionID, queueID)
	})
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
	h.restoreDraftAttachments(sessionID, restored.Text, restored.AttachmentBatch, atts)
}

func (h *Hub) restoreDraftAttachments(sessionID, text, batch string, atts []StagedAttachment) {
	join := func(draft string) string {
		return strings.TrimSpace(strings.Join(slices.DeleteFunc([]string{strings.TrimSpace(draft), text}, func(s string) bool { return s == "" }), "\n\n"))
	}
	if sessionID != h.ActiveSessionID {
		b := h.PeekBucket(sessionID)
		if b == nil {
			return
		}
		b.Draft = join(b.Draft)
		if batch != "" {
			b.AttachmentBatch = batch
			b.Attachments = append(b.Attachments, slices.Clone(atts)...)
		}
		return
	}
	if h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	h.Draft = join(h.Draft)
	if batch != "" {
		h.AttachmentBatch = batch
		h.Attachments = append(h.Attachments, slices.Clone(atts)...)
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
	b.sendingEcho = id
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

func (h *Hub) failSubmit(sessionID, echoID string, req sendRequest, atts []StagedAttachment) {
	h.keepFailedSend(sessionID, req)
	if b := h.PeekBucket(sessionID); b != nil {
		b.endSend(echoID)
		b.dropEchoByID(echoID)
	}
	h.refreshShowingItems(sessionID)
	h.restoreDraftAttachments(sessionID, req.message, req.batch, atts)
}

func (h *Hub) SubmitText(raw string) {
	h.SubmitTextWithMode(raw, false)
}

func (h *Hub) SubmitTextWithMode(raw string, forceSteer bool) {
	msg := strings.TrimSpace(raw)
	if h.Client == nil {
		return
	}
	if h.ActiveSessionID == "" {
		h.EnsureHomeDraftSilent()
	}
	if h.HasFailedAttachments() {
		return
	}
	if h.EditingQueue() {
		h.saveQueueEdit(raw)
		return
	}
	if h.parent != nil && h.CurrentPhase() != "idle" {
		return
	}
	if waiting := h.WaitingGenui(); waiting.CallID != "" {
		h.replyGenui(waiting.CallID, msg)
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
	if msg == "/tree" && h.parent == nil {
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.OpenTree(sessionID)
		return
	}
	if msg == "/clone" && h.parent == nil {
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.ForkSession("")
		return
	}
	if msg == "/export" && h.parent == nil {
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.ExportSession(sessionID, "html")
		return
	}
	if msg == "/new" && h.parent == nil {
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.OpenDraftSession("")
		return
	}
	if line, exclude, ok := ParseShellLine(msg); ok && len(h.Attachments) == 0 && h.parent == nil {
		if line == "" {
			h.Notify("warning", locales.ErrShellEmpty())
			return
		}
		h.PushPromptHistory(sessionID, msg)
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.RunShell(line, exclude)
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
	create := h.draftSessionCreator(sessionID, draftCwd)
	if h.parent != nil {
		draftModel, draftThinking = gateway.ModelRef{}, ""
	}
	echoAttachments := slices.Clone(h.Attachments)
	req, resend := h.beginSend(sessionID, msg, batch, echoAttachments)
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
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			sent, upErr := awaitUploads(ctx, echoAttachments, uploads)
			if upErr != nil {
				h.RunUI(func() {
					h.failSubmit(sessionID, echoID, req, sent)
				})
				return
			}
			created, err := create(ctx)
			if err != nil {
				h.RunUI(func() {
					h.failSubmit(sessionID, echoID, req, sent)
					h.Notify("error", locales.ErrCreateSession(err.Error()))
				})
				return
			}
			realID := created.ID
			h.RunUI(func() {
				h.adoptCreatedDraft(sessionID, created)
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
				return h.Client.Prompt(context.Background(), realID, msg, batch, req.id)
			})
			if err != nil {
				h.RunUI(func() {
					h.failSubmit(realID, echoID, req, sent)
					h.MarkFinished(realID, "error")
					h.Notify("error", sendError(err))
					h.emitSessionsChanged()
				})
				return
			}
			if snap != nil {
				h.RunUI(func() {
					if b := h.PeekBucket(realID); b != nil {
						b.settleEcho(echoID, snap.Transcript)
					}
					h.releaseStagedBytes(stagedKeys(echoAttachments)...)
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

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		sent, upErr := awaitUploads(ctx, echoAttachments, uploads)
		if upErr != nil {
			h.RunUI(func() {
				h.failSubmit(sessionID, echoID, req, sent)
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
				return h.Client.Steer(queueSendContext(ctx, resend), sessionID, msg, batch, req.id)
			})
		case phase != "idle":
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.FollowUp(queueSendContext(ctx, resend), sessionID, msg, batch, req.id)
			})
		default:
			benchprobe.Start("stream.firstToken")
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.Prompt(context.Background(), sessionID, msg, batch, req.id)
			})
		}
		if err != nil {
			h.RunUI(func() {
				h.failSubmit(sessionID, echoID, req, sent)
				if phase != "idle" {
					h.Notify("error", locales.ErrQueue(err.Error()))
					return
				}
				h.MarkFinished(sessionID, "error")
				h.Notify("error", sendError(err))
				h.emitSessionsChanged()
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				if b := h.PeekBucket(sessionID); b != nil {
					b.settleEcho(echoID, snap.Transcript)
				}
				h.releaseStagedBytes(stagedKeys(echoAttachments)...)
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

func (h *Hub) adoptCreatedDraft(draftID string, created *gateway.SessionSnapshot) {
	realID := created.ID
	delete(h.Drafts, draftID)
	delete(h.savedDrafts, draftID)
	oldBucket := h.PeekBucket(draftID)
	delete(h.Buckets, draftID)
	h.scheduleComposerPersist()
	h.upsertSessionFromSnapshot(*created)
	if IsNoProjectDraft(draftID) {
		for i := range h.Sessions {
			if h.Sessions[i].ID == realID {
				h.Sessions[i].Ephemeral = true
			}
		}
	}
	nb := h.Bucket(realID)
	nb.Attached = true
	nb.HistoryReady = true
	if oldBucket != nil {
		nb.PromptHistory = oldBucket.PromptHistory
		nb.PendingEchoes = oldBucket.PendingEchoes
		nb.sendingEcho = oldBucket.sendingEcho
	}
	if h.ActiveSessionID == draftID {
		h.ActiveSessionID = realID
		h.emitActive(true)
		h.SyncActiveFromBucket()
	}
	h.ApplySessionSnapshot(*created)
	h.RefreshWorkspaceCommands(created.Cwd, realID)
	h.emitSessionsChanged()
}

func (h *Hub) AbortTurn(onDone func(error)) {
	if h.ActiveSessionID == "" || h.Client == nil {
		onDone(nil)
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
			onDone(err)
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
