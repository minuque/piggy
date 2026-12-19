package session

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type parkedDraft struct {
	Draft           string
	Pasted          []string
	AttachmentBatch string
	Attachments     []StagedAttachment
}

type QueueEdit struct {
	QueueID      string
	originalText string
	originalAtts []string
	parked       parkedDraft
	saving       bool
}

func (h *Hub) EditingQueueID() string {
	if b := h.PeekBucket(h.ActiveSessionID); b != nil && b.QueueEdit != nil {
		return b.QueueEdit.QueueID
	}
	return ""
}

func (h *Hub) EditingQueue() bool {
	return h.EditingQueueID() != ""
}

func (h *Hub) QueueEditSaving() bool {
	b := h.PeekBucket(h.ActiveSessionID)
	return b != nil && b.QueueEdit != nil && b.QueueEdit.saving
}

func (h *Hub) BeginQueueEdit(queueID string) {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return
	}
	if b.QueueEdit != nil {
		if b.QueueEdit.QueueID == queueID {
			return
		}
		if b.QueueEdit.saving {
			return
		}
		h.endQueueEdit(b, false)
	}
	if h.Hooks.Answering != nil && h.Hooks.Answering() {
		h.Notify("info", locales.QueueEditBlocked())
		return
	}
	idx := slices.IndexFunc(h.ActiveQueue(), func(q gateway.QueuedMessage) bool { return q.ID == queueID })
	if idx < 0 {
		return
	}
	q := h.ActiveQueue()[idx]
	if h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	edit := &QueueEdit{
		QueueID:      queueID,
		originalText: q.Text,
		parked: parkedDraft{
			Draft:           h.Draft,
			Pasted:          slices.Clone(h.Pasted),
			AttachmentBatch: h.AttachmentBatch,
			Attachments:     slices.Clone(h.Attachments),
		},
	}
	atts := make([]StagedAttachment, 0, len(q.Attachments))
	for _, a := range q.Attachments {
		edit.originalAtts = append(edit.originalAtts, a.ID)
		atts = append(atts, StagedAttachment{Key: h.AttachmentKey(a.ID), ID: a.ID, Name: a.Name, MimeType: a.MimeType, Size: a.Size, Queued: true})
	}
	b.QueueEdit = edit
	b.HistoryCursor = -1
	h.Draft = q.Text
	h.Pasted = nil
	h.AttachmentBatch = ""
	h.Attachments = atts
	h.emitComposerReset()
	h.SaveActiveToBucket()
	h.emitStateChanged()
	h.emitTimelineChanged()
}

func (h *Hub) EditLastQueued() bool {
	queue := h.ActiveQueue()
	for i := len(queue) - 1; i >= 0; i-- {
		if queue[i].Kind == "follow_up" {
			h.BeginQueueEdit(queue[i].ID)
			return true
		}
	}
	return false
}

func (h *Hub) CancelQueueEdit() bool {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil || b.QueueEdit == nil || b.QueueEdit.saving {
		return false
	}
	h.endQueueEdit(b, false)
	return true
}

func (h *Hub) endQueueEdit(b *Bucket, keepBuffer bool) {
	edit := b.QueueEdit
	if edit == nil {
		return
	}
	b.QueueEdit = nil
	active := b.ID == h.ActiveSessionID
	if active && h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	buffer := parkedDraft{Draft: b.Draft, Pasted: b.Pasted, AttachmentBatch: b.AttachmentBatch, Attachments: b.Attachments}
	if active {
		buffer = parkedDraft{Draft: h.Draft, Pasted: h.Pasted, AttachmentBatch: h.AttachmentBatch, Attachments: h.Attachments}
	}
	next := edit.parked
	if keepBuffer {
		next = buffer
		next.Attachments = slices.DeleteFunc(slices.Clone(buffer.Attachments), func(a StagedAttachment) bool { return a.Queued })
		if len(next.Attachments) == 0 {
			next.AttachmentBatch = ""
		}
	} else {
		h.discardEditAttachments(buffer)
	}
	if active {
		h.Draft = next.Draft
		h.Pasted = slices.Clone(next.Pasted)
		h.AttachmentBatch = next.AttachmentBatch
		h.Attachments = slices.Clone(next.Attachments)
		h.emitComposerReset()
		h.SaveActiveToBucket()
		h.emitStateChanged()
		h.emitTimelineChanged()
		return
	}
	b.Draft = next.Draft
	b.Pasted = slices.Clone(next.Pasted)
	b.AttachmentBatch = next.AttachmentBatch
	b.Attachments = slices.Clone(next.Attachments)
	h.scheduleComposerPersist()
}

func (h *Hub) discardEditAttachments(buffer parkedDraft) {
	for _, a := range buffer.Attachments {
		if a.Queued {
			continue
		}
		h.dropAttachment(a, nil)
	}
	h.discardStaged(buffer.AttachmentBatch, nil)
}

func queueEditChanged(edit *QueueEdit, buffer parkedDraft) bool {
	if strings.TrimSpace(buffer.Draft) != strings.TrimSpace(edit.originalText) || len(buffer.Pasted) > 0 {
		return true
	}
	var kept []string
	for _, a := range buffer.Attachments {
		if !a.Queued {
			return true
		}
		kept = append(kept, a.ID)
	}
	return !slices.Equal(kept, edit.originalAtts)
}

func (h *Hub) settleQueueEdit(b *Bucket, queue []gateway.QueuedMessage) {
	edit := b.QueueEdit
	if edit == nil || edit.saving {
		return
	}
	if slices.ContainsFunc(queue, func(q gateway.QueuedMessage) bool { return q.ID == edit.QueueID && q.Kind == "follow_up" }) {
		return
	}
	h.recoverQueueEdit(b)
}

func (h *Hub) recoverQueueEdit(b *Bucket) {
	edit := b.QueueEdit
	if edit == nil {
		return
	}
	active := b.ID == h.ActiveSessionID
	if active && h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	buffer := parkedDraft{Draft: b.Draft, Pasted: b.Pasted, Attachments: b.Attachments}
	if active {
		buffer = parkedDraft{Draft: h.Draft, Pasted: h.Pasted, Attachments: h.Attachments}
	}
	if !queueEditChanged(edit, buffer) {
		h.endQueueEdit(b, false)
		return
	}
	parked := edit.parked
	if hasDraftContent(parked.Draft, parked.Pasted, len(parked.Attachments)) {
		h.endQueueEdit(b, false)
		h.Notify("warning", locales.QueueEditDiscarded())
		return
	}
	h.endQueueEdit(b, true)
	h.Notify("info", locales.QueueEditKept())
}

func (h *Hub) saveQueueEdit(raw string) {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil || b.QueueEdit == nil || h.Client == nil {
		return
	}
	edit := b.QueueEdit
	if edit.saving {
		return
	}
	msg := strings.TrimSpace(strings.Join(slices.DeleteFunc(append([]string{strings.TrimSpace(raw)}, h.Pasted...), func(s string) bool {
		return strings.TrimSpace(s) == ""
	}), "\n\n"))
	var keep []string
	var added []StagedAttachment
	for _, a := range h.Attachments {
		if a.Queued {
			keep = append(keep, a.ID)
			continue
		}
		added = append(added, a)
	}
	if msg == "" && len(keep) == 0 && len(added) == 0 {
		return
	}
	batch := ""
	if len(added) > 0 {
		batch = h.AttachmentBatch
	}
	sessionID := b.ID
	queueID := edit.QueueID
	uploads := h.pendingUploads(added)
	edit.saving = true
	h.emitStateChanged()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, upErr := awaitUploads(ctx, added, uploads)
		var (
			snap *gateway.SessionSnapshot
			err  = upErr
		)
		if err == nil {
			snap, err = h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
				return h.Client.EditQueued(ctx, sessionID, queueID, msg, keep, batch)
			})
		}
		h.RunUI(func() {
			bk := h.PeekBucket(sessionID)
			if bk == nil || bk.QueueEdit != edit {
				return
			}
			edit.saving = false
			if err != nil {
				var gerr *gateway.ProtocolError
				if errors.As(err, &gerr) && gerr.Code == "not_found" {
					h.recoverQueueEdit(bk)
					return
				}
				h.Notify("error", locales.ErrQueue(err.Error()))
				h.emitStateChanged()
				return
			}
			h.releaseStagedBytes(stagedKeys(added)...)
			onlyQueued := func(a StagedAttachment) bool { return !a.Queued }
			if sessionID == h.ActiveSessionID {
				h.Attachments = slices.DeleteFunc(h.Attachments, onlyQueued)
				h.AttachmentBatch = ""
			}
			bk.Attachments = slices.DeleteFunc(bk.Attachments, onlyQueued)
			bk.AttachmentBatch = ""
			h.endQueueEdit(bk, false)
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
		})
	}()
}
