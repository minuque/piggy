package session

import "slices"

func (h *Hub) Bucket(id string) *Bucket {
	if id == "" {
		return nil
	}
	if b, ok := h.Buckets[id]; ok {
		return b
	}
	b := NewBucket(id)
	h.Buckets[id] = b
	h.restoreBucketDraft(b)
	return b
}

func (h *Hub) PeekBucket(id string) *Bucket {
	if id == "" {
		return nil
	}
	return h.Buckets[id]
}

func (h *Hub) ActiveBucket() *Bucket {
	return h.Bucket(h.ActiveSessionID)
}

func (h *Hub) SaveActiveToBucket() {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return
	}
	if h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	b.Draft = h.Draft
	b.AttachmentBatch = h.AttachmentBatch
	b.Attachments = slices.Clone(h.Attachments)
	b.Pasted = slices.Clone(h.Pasted)
	b.ExtStatus = h.ExtStatus
	b.ExtWidgets = h.ExtWidgets
	b.ExtTitle = h.ExtTitle
	b.ExtWorking = h.ExtWorkingMessage
	b.ExtOutdated = h.ExtensionsOutdated
	b.ExpandedTools = h.ExpandedTools
	b.ExpandedThink = h.ExpandedThinking
	if h.Transcript != nil && h.Transcript.Snapshot.ID == b.ID {
		b.Transcript = h.Transcript
	}
	b.ContextUsage = h.ContextUsage
	h.scheduleComposerPersist()
}

func (h *Hub) SyncActiveFromBucket() {
	b := h.ActiveBucket()
	if b == nil {
		h.Draft = ""
		h.AttachmentBatch = ""
		h.Attachments = nil
		h.Pasted = nil
		h.Transcript = nil
		h.TranscriptItems = nil
		h.ContextUsage = nil
		h.mirrorExtensionUI(nil)
		h.ExpandedTools = make(map[string]bool)
		h.ExpandedThinking = make(map[string]bool)
		return
	}
	h.Draft = b.Draft
	h.AttachmentBatch = b.AttachmentBatch
	h.Attachments = slices.Clone(b.Attachments)
	h.Pasted = slices.Clone(b.Pasted)
	h.Transcript = b.Transcript
	h.TranscriptItems = b.Items()
	h.ContextUsage = b.ContextUsage
	h.mirrorExtensionUI(b)
	h.ExpandedTools = b.ExpandedTools
	h.ExpandedThinking = b.ExpandedThink
}
