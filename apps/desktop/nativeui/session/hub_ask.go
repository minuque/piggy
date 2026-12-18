package session

import (
	"context"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (h *Hub) DeclineAsk(toolCallID string) {
	if h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.DeclineAsk(ctx, sessionID, toolCallID)
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrBoardSubmit(err.Error()))
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
		})
	}()
}

func (h *Hub) SubmitAskAnswers(toolCallID, formatted string, structured []gateway.AskAnswer) {
	if h.Client == nil {
		return
	}
	sessionID := h.ActiveSessionID
	prevPasted := h.Pasted
	if len(h.Pasted) > 0 {
		formatted = strings.TrimSpace(strings.Join(append([]string{formatted}, h.Pasted...), "\n\n"))
		h.Pasted = nil
	}
	batch := ""
	prevAtts := h.Attachments
	prevBatch := h.AttachmentBatch
	if len(h.Attachments) > 0 {
		batch = h.AttachmentBatch
		h.Attachments = nil
		h.AttachmentBatch = ""
	}
	if len(prevPasted) > 0 || len(prevAtts) > 0 {
		h.SaveActiveToBucket()
		h.emitStateChanged()
	}
	uploads := h.pendingUploads(prevAtts)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := awaitUploads(ctx, prevAtts, uploads); err != nil {
			h.RunUI(func() { h.Notify("error", locales.ErrAttachment(err.Error())) })
		}
		_, _ = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.RecordAskAnswers(ctx, sessionID, toolCallID, structured)
		})
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.Prompt(context.Background(), sessionID, formatted, batch)
		})
		if err != nil {
			h.RunUI(func() {
				if h.ActiveSessionID == sessionID && len(h.Attachments) == 0 && len(prevAtts) > 0 {
					h.Attachments = prevAtts
					h.AttachmentBatch = prevBatch
				}
				if h.ActiveSessionID == sessionID && len(h.Pasted) == 0 && len(prevPasted) > 0 {
					h.Pasted = prevPasted
				}
				h.SaveActiveToBucket()
				h.emitStateChanged()
				h.Notify("error", locales.ErrBoardSubmit(err.Error()))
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
