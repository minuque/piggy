package session

import (
	"context"
	"slices"
)

type sendRequest struct {
	id          string
	message     string
	batch       string
	attachments []string
}

func (h *Hub) beginSend(sessionID, message, batch string, atts []StagedAttachment) (req sendRequest, resend bool) {
	req = sendRequest{message: message, batch: batch, attachments: stagedKeys(atts)}
	failed, ok := h.failedSends[sessionID]
	delete(h.failedSends, sessionID)
	if ok && failed.message == message && failed.batch == batch && slices.Equal(failed.attachments, req.attachments) {
		return failed, true
	}
	req.id = newStoreID("send")
	return req, false
}

func (h *Hub) keepFailedSend(sessionID string, req sendRequest) {
	if h.failedSends == nil {
		h.failedSends = make(map[string]sendRequest)
	}
	h.failedSends[sessionID] = req
}

func queueSendContext(ctx context.Context, resend bool) context.Context {
	if resend {
		return context.WithoutCancel(ctx)
	}
	return ctx
}
