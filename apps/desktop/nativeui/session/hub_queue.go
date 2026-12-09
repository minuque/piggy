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

func (h *Hub) EnqueuePrompt(sessionID, text, batch string, atts []StagedAttachment) {
	b := h.Bucket(sessionID)
	if b == nil {
		return
	}
	h.QueueSeq++
	b.QueuedPrompts = append(b.QueuedPrompts, PendingPrompt{
		ID:              fmt.Sprintf("q-%d", h.QueueSeq),
		Text:            text,
		AttachmentBatch: batch,
		Attachments:     slices.Clone(atts),
	})
	h.emitStateChanged()
}

func (h *Hub) RemoveQueuedPrompt(sessionID, queueID string, discard bool) *PendingPrompt {
	b := h.PeekBucket(sessionID)
	if b == nil {
		return nil
	}
	for i, item := range b.QueuedPrompts {
		if item.ID == queueID {
			removed := item
			b.QueuedPrompts = append(b.QueuedPrompts[:i], b.QueuedPrompts[i+1:]...)
			if discard && removed.AttachmentBatch != "" && h.Client != nil {
				go func(batch string) {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					_ = h.Client.DiscardAttachments(ctx, batch)
				}(removed.AttachmentBatch)
			}
			h.emitStateChanged()
			return &removed
		}
	}
	return nil
}

func (h *Hub) DrainNextQueuedPrompt(sessionID string) {
	if h.Client == nil || sessionID == "" {
		return
	}
	b := h.PeekBucket(sessionID)
	if b == nil || len(b.QueuedPrompts) == 0 || b.Phase() != "idle" {
		return
	}
	next := b.QueuedPrompts[0]
	b.QueuedPrompts = b.QueuedPrompts[1:]
	h.emitStateChanged()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.Prompt(context.Background(), sessionID, next.Text, next.AttachmentBatch)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrQueuedSend(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
				if h.ActiveSessionID == sessionID {
					h.RefreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (h *Hub) StartEditQueuedPrompt(sessionID, queueID string) {
	b := h.PeekBucket(sessionID)
	if b == nil {
		return
	}
	for _, item := range b.QueuedPrompts {
		if item.ID == queueID {
			h.EditingQueueID = queueID
			h.Draft = item.Text
			h.emitComposerReset()
			h.SaveActiveToBucket()
			h.emitStateChanged()
			return
		}
	}
}

func (h *Hub) CancelEditQueuedPrompt() {
	if h.EditingQueueID == "" {
		return
	}
	h.EditingQueueID = ""
	h.Draft = ""
	h.emitComposerReset()
	h.SaveActiveToBucket()
	h.emitStateChanged()
}

func (h *Hub) SteerQueuedPrompt(sessionID, queueID string) {
	removed := h.RemoveQueuedPrompt(sessionID, queueID, false)
	if removed == nil || h.Client == nil {
		return
	}
	if h.EditingQueueID == queueID {
		h.EditingQueueID = ""
		h.Draft = ""
		h.emitComposerReset()
	}
	msg := strings.TrimSpace(removed.Text)
	if msg == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.Steer(ctx, sessionID, msg)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrSteer(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
			})
		}
	}()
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
	if h.EditingQueueID != "" {
		if b := h.PeekBucket(sessionID); b != nil {
			for i := range b.QueuedPrompts {
				if b.QueuedPrompts[i].ID == h.EditingQueueID {
					if msg == "" && b.QueuedPrompts[i].AttachmentBatch == "" {
						h.RemoveQueuedPrompt(sessionID, h.EditingQueueID, true)
					} else {
						b.QueuedPrompts[i].Text = msg
					}
					break
				}
			}
		}
		h.EditingQueueID = ""
		h.Draft = ""
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.emitStateChanged()
		if h.CurrentPhase() == "idle" {
			h.DrainNextQueuedPrompt(sessionID)
		}
		return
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
	stagedAtts := slices.Clone(h.Attachments)
	if (!forceSteer || phase != "turn") && len(h.Attachments) > 0 {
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
	h.PushPromptHistory(sessionID, msg)
	h.Draft = ""
	h.emitComposerReset()
	if batch != "" {
		h.ClearAttachments(false)
	}
	h.SaveActiveToBucket()

	if isDraft {
		h.emitScrollToEnd()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			created, err := h.Client.CreateSession(ctx, draftCwd)
			if err != nil {
				h.RunUI(func() {
					h.Notify("error", locales.ErrCreateSession(err.Error()))
				})
				return
			}
			realID := created.ID
			h.RunUI(func() {
				delete(h.Drafts, sessionID)
				oldBucket := h.PeekBucket(sessionID)
				delete(h.Buckets, sessionID)
				h.upsertSessionFromSnapshot(*created)
				nb := h.Bucket(realID)
				nb.Attached = true
				nb.HistoryReady = true
				if oldBucket != nil {
					nb.PromptHistory = oldBucket.PromptHistory
				}
				if h.ActiveSessionID == sessionID {
					h.ActiveSessionID = realID
					h.emitActiveChanged()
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
					h.MarkFinished(realID, "error")
					h.Notify("error", locales.ErrSend(err.Error()))
					h.emitSessionsChanged()
				})
				return
			}
			if snap != nil {
				h.RunUI(func() {
					h.ApplySessionSnapshot(*snap)
					if h.ActiveSessionID == realID {
						h.RefreshContextUsage(realID)
					}
				})
			}
		}()
		return
	}

	if phase == "turn" && !forceSteer {
		h.EnqueuePrompt(sessionID, msg, batch, stagedAtts)
		return
	}
	h.emitScrollToEnd()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var (
			snap *gateway.SessionSnapshot
			err  error
		)
		if phase == "turn" {
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.Steer(ctx, sessionID, msg)
			})
		} else {
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.Prompt(context.Background(), sessionID, msg, batch)
			})
		}
		if err != nil {
			h.RunUI(func() {
				h.MarkFinished(sessionID, "error")
				h.Notify("error", locales.ErrSend(err.Error()))
				h.emitSessionsChanged()
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
				if h.ActiveSessionID == sessionID {
					h.RefreshContextUsage(sessionID)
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
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.Abort(ctx, sessionID)
		})
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrStop(err.Error()))
			})
			return
		}
		if snap != nil {
			h.RunUI(func() {
				h.ApplySessionSnapshot(*snap)
			})
		}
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
