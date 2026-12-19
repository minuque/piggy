package session

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func hasDraftContent(draft string, pasted []string, attachments int) bool {
	return strings.TrimSpace(draft) != "" || len(pasted) > 0 || attachments > 0
}

func (h *Hub) initComposerStore() {
	h.savedDrafts = make(map[string]savedDraft)
	persist := newComposerPersist()
	if persist == nil {
		return
	}
	h.persist = persist
	loaded := persist.load()
	now := time.Now().UnixMilli()
	for id, saved := range loaded.Drafts {
		saved.Attachments = slices.DeleteFunc(saved.Attachments, func(att savedAttachment) bool {
			return !persist.attachmentAvailable(att)
		})
		if parked := saved.Parked; parked != nil {
			saved.Parked = nil
			h.restoreParkedToStash(persist, *parked, saved.UpdatedAt, now)
		}
		if !hasDraftContent(saved.Draft, saved.Pasted, len(saved.Attachments)) {
			continue
		}
		if IsDraftSessionID(id) {
			cwd := strings.TrimSpace(saved.Cwd)
			if cwd == "" {
				cwd = DraftSessionCwd(id)
			}
			created := saved.CreatedAt
			if created <= 0 {
				created = now
			}
			updated := saved.UpdatedAt
			if updated <= 0 {
				updated = created
			}
			if h.Drafts == nil {
				h.Drafts = make(map[string]gateway.SessionMetadata)
			}
			h.Drafts[id] = gateway.SessionMetadata{ID: id, CreatedAt: created, UpdatedAt: updated, Cwd: cwd}
		}
		h.savedDrafts[id] = saved
	}
	for _, entry := range loaded.Stash {
		if entry.ID == "" || len(h.stash) >= MaxStashEntries {
			continue
		}
		entry.Attachments = slices.DeleteFunc(entry.Attachments, func(att savedAttachment) bool {
			return !persist.attachmentAvailable(att)
		})
		if !hasDraftContent(entry.Draft, entry.Pasted, len(entry.Attachments)) {
			continue
		}
		h.stash = append(h.stash, stashRecord{
			ID:          entry.ID,
			CreatedAt:   entry.CreatedAt,
			Draft:       entry.Draft,
			Pasted:      slices.Clone(entry.Pasted),
			Attachments: slices.Clone(entry.Attachments),
		})
	}
}

func (h *Hub) restoreParkedToStash(persist *composerPersist, parked savedDraft, updatedAt, now int64) {
	parked.Attachments = slices.DeleteFunc(parked.Attachments, func(att savedAttachment) bool {
		return !persist.attachmentAvailable(att)
	})
	if !hasDraftContent(parked.Draft, parked.Pasted, len(parked.Attachments)) || len(h.stash) >= MaxStashEntries {
		return
	}
	created := updatedAt
	if created <= 0 {
		created = now
	}
	h.stash = append(h.stash, stashRecord{
		ID:          newStoreID("stash"),
		CreatedAt:   created,
		Draft:       parked.Draft,
		Pasted:      slices.Clone(parked.Pasted),
		Attachments: slices.Clone(parked.Attachments),
	})
}

func (h *Hub) scheduleComposerPersist() {
	if h.persist == nil {
		return
	}
	h.persist.schedule(h.composerSnapshot())
}

func (h *Hub) composerSnapshot() *persistedComposer {
	snap := &persistedComposer{Version: composerStoreVersion, Drafts: make(map[string]savedDraft)}
	for id, saved := range h.savedDrafts {
		snap.Drafts[id] = saved
	}
	for id, bucket := range h.Buckets {
		draft := bucket.Draft
		pasted := bucket.Pasted
		attachments := bucket.Attachments
		if id == h.ActiveSessionID {
			draft = h.Draft
			pasted = h.Pasted
			attachments = h.Attachments
		}
		savedAtts := h.persistAttachments(attachments, bucket.restoredRefs)
		var parked *savedDraft
		if edit := bucket.QueueEdit; edit != nil {
			p := edit.parked
			if parkedAtts := h.persistAttachments(p.Attachments, nil); hasDraftContent(p.Draft, p.Pasted, len(parkedAtts)) {
				parked = &savedDraft{Draft: p.Draft, Pasted: slices.Clone(p.Pasted), Attachments: parkedAtts}
			}
		}
		if parked == nil && !hasDraftContent(draft, pasted, len(savedAtts)) {
			continue
		}
		entry := savedDraft{
			Draft:       draft,
			Pasted:      slices.Clone(pasted),
			Attachments: savedAtts,
			Parked:      parked,
		}
		if IsDraftSessionID(id) {
			meta := h.Drafts[id]
			cwd := strings.TrimSpace(meta.Cwd)
			if cwd == "" {
				cwd = DraftSessionCwd(id)
			}
			entry.Cwd = cwd
			entry.CreatedAt = meta.CreatedAt
			entry.UpdatedAt = meta.UpdatedAt
			entry.DraftModel = bucket.DraftModel
			entry.DraftThinking = bucket.DraftThinking
		}
		snap.Drafts[id] = entry
	}
	for _, record := range h.stash {
		entry := savedStashEntry{
			ID:        record.ID,
			CreatedAt: record.CreatedAt,
			Draft:     record.Draft,
			Pasted:    slices.Clone(record.Pasted),
		}
		entry.Attachments = append(entry.Attachments, record.Attachments...)
		snap.Stash = append(snap.Stash, entry)
	}
	return snap
}

func (h *Hub) attachmentLocalBytes(key string) ([]byte, bool) {
	data, ok := h.stagedBytes[key]
	return data, ok
}

func (h *Hub) attachmentBlobID(key string) string {
	if h.attachmentBlobs == nil {
		h.attachmentBlobs = make(map[string]string)
	}
	if id := h.attachmentBlobs[key]; id != "" {
		return id
	}
	id := newStoreID("blob")
	h.attachmentBlobs[key] = id
	return id
}

func (h *Hub) persistAttachments(attachments []StagedAttachment, restored map[string]savedAttachment) []savedAttachment {
	out := make([]savedAttachment, 0, len(attachments))
	used := 0
	for _, att := range attachments {
		if sa, ok := restored[att.Key]; ok {
			size := sa.Size
			if size <= 0 {
				size = len(sa.Data)
			}
			if used+size > maxStoredAttachmentBytes {
				continue
			}
			used += size
			sa.Name = att.Name
			sa.MimeType = att.MimeType
			sa.Owner = att.Owner
			if sa.Size <= 0 {
				sa.Size = size
			}
			if sa.Blob == "" && len(sa.Data) > 0 {
				sa.Blob = h.attachmentBlobID(att.Key)
			}
			out = append(out, sa)
			continue
		}
		data, ok := h.attachmentLocalBytes(att.Key)
		if !ok || len(data) == 0 {
			continue
		}
		if used+len(data) > maxStoredAttachmentBytes {
			continue
		}
		used += len(data)
		out = append(out, savedAttachment{
			Name:     att.Name,
			MimeType: att.MimeType,
			Size:     len(data),
			Owner:    att.Owner,
			Blob:     h.attachmentBlobID(att.Key),
			Data:     data,
		})
	}
	return out
}

func (h *Hub) restoreBucketDraft(bucket *Bucket) {
	saved, ok := h.savedDrafts[bucket.ID]
	if !ok {
		return
	}
	delete(h.savedDrafts, bucket.ID)
	bucket.Draft = saved.Draft
	bucket.Pasted = slices.Clone(saved.Pasted)
	bucket.DraftModel = saved.DraftModel
	bucket.DraftThinking = saved.DraftThinking
	if len(saved.Attachments) == 0 {
		return
	}
	bucket.restoredRefs = make(map[string]savedAttachment, len(saved.Attachments))
	for i, att := range saved.Attachments {
		if h.persist != nil && !h.persist.attachmentAvailable(att) {
			continue
		}
		if h.persist == nil && len(att.Data) == 0 && att.Path == "" {
			continue
		}
		key := fmt.Sprintf("saved-attachment:%s:%d", bucket.ID, i)
		bucket.Attachments = append(bucket.Attachments, StagedAttachment{
			Key:      key,
			Name:     att.Name,
			MimeType: att.MimeType,
			Size:     att.Size,
			Owner:    att.Owner,
		})
		bucket.restoredRefs[key] = att
	}
	if len(bucket.Attachments) == 0 {
		bucket.restoredRefs = nil
	}
}

func (h *Hub) savedAttachmentBytes(sa savedAttachment) []byte {
	if len(sa.Data) > 0 {
		return sa.Data
	}
	if h.persist == nil {
		if sa.Path != "" {
			data, err := os.ReadFile(sa.Path)
			if err == nil {
				return data
			}
		}
		return nil
	}
	return h.persist.readAttachment(sa)
}

func (h *Hub) restageRestoredAttachments(bucket *Bucket) {
	if bucket == nil || len(bucket.restoredRefs) == 0 || h.Client == nil {
		return
	}
	saved := make([]savedAttachment, 0, len(bucket.Attachments))
	for _, att := range bucket.Attachments {
		if sa, ok := bucket.restoredRefs[att.Key]; ok {
			saved = append(saved, sa)
		}
	}
	bucket.restoredRefs = nil
	bucket.Attachments = nil
	bucket.AttachmentBatch = ""
	h.Attachments = nil
	h.AttachmentBatch = ""
	for _, att := range saved {
		data := h.savedAttachmentBytes(att)
		if len(data) == 0 {
			continue
		}
		h.StageBytes(att.Name, att.MimeType, data)
	}
	if h.ActiveSessionID == bucket.ID {
		h.SaveActiveToBucket()
	}
}

func (h *Hub) rememberStagedBytes(key string, data []byte, mimeType string) {
	if IsImageMime(mimeType) {
		h.rememberLocalImage(key, data, mimeType)
	}
	if h.stagedBytes == nil {
		h.stagedBytes = make(map[string][]byte)
	}
	h.stagedBytes[key] = data
}

func (h *Hub) forgetStagedBytes(key string) {
	h.forgetLocalImage(key)
	h.releaseStagedBytes(key)
}

func stagedKeys(atts []StagedAttachment) []string {
	keys := make([]string, len(atts))
	for i, a := range atts {
		keys[i] = a.Key
	}
	return keys
}

func (h *Hub) releaseStagedBytes(keys ...string) {
	for _, key := range keys {
		delete(h.stagedBytes, key)
		delete(h.attachmentBlobs, key)
	}
}

func (h *Hub) activeDraftContent() (string, []string, []StagedAttachment) {
	if h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	return h.Draft, h.Pasted, h.Attachments
}

func (h *Hub) ActiveDraftHasContent() bool {
	draft, pasted, attachments := h.activeDraftContent()
	return hasDraftContent(draft, pasted, len(attachments))
}

func (h *Hub) StashEntries() []StashEntry {
	out := make([]StashEntry, len(h.stash))
	for i, entry := range h.stash {
		out[i] = StashEntry{
			ID:              entry.ID,
			CreatedAt:       entry.CreatedAt,
			Draft:           entry.Draft,
			AttachmentCount: len(entry.Attachments),
		}
	}
	return out
}

func (h *Hub) StashActiveDraft() bool {
	if h.EditingQueue() {
		return false
	}
	draft, pasted, attachments := h.activeDraftContent()
	if !hasDraftContent(draft, pasted, len(attachments)) {
		return false
	}
	if len(h.stash) >= MaxStashEntries {
		h.Notify("warning", locales.ErrStashFull())
		return false
	}
	trimmed := strings.TrimRight(draft, " \t\r\n")
	saved := h.persistAttachments(attachments, nil)
	if !hasDraftContent(trimmed, pasted, len(saved)) {
		return false
	}
	record := stashRecord{
		ID:          newStoreID("stash"),
		CreatedAt:   time.Now().UnixMilli(),
		Draft:       trimmed,
		Pasted:      slices.Clone(pasted),
		Attachments: saved,
	}
	h.stash = append([]stashRecord{record}, h.stash...)
	if len(h.stash) > MaxStashEntries {
		h.stash = h.stash[:MaxStashEntries]
	}
	h.Draft = ""
	h.Pasted = nil
	h.emitComposerReset()
	h.ClearAttachments(true)
	h.StashPulse++
	h.scheduleComposerPersist()
	h.emitStateChanged()
	return true
}

func (h *Hub) DeleteStashEntry(id string) {
	if id == "" {
		return
	}
	idx := slices.IndexFunc(h.stash, func(entry stashRecord) bool { return entry.ID == id })
	if idx < 0 {
		return
	}
	h.stash = slices.Delete(h.stash, idx, idx+1)
	h.scheduleComposerPersist()
	h.emitStateChanged()
}

func (h *Hub) RestoreStashEntry(id string) bool {
	if h.EditingQueue() {
		return false
	}
	idx := slices.IndexFunc(h.stash, func(entry stashRecord) bool { return entry.ID == id })
	if idx < 0 {
		return false
	}
	record := h.stash[idx]
	record.Attachments = slices.Clone(record.Attachments)
	record.Pasted = slices.Clone(record.Pasted)
	h.stash = slices.Delete(h.stash, idx, idx+1)
	if h.Hooks.ReadDraft != nil {
		h.Draft = h.Hooks.ReadDraft()
	}
	next := h.Draft
	if record.Draft != "" {
		if strings.TrimSpace(next) != "" {
			next = strings.TrimRight(next, " \t\r\n") + "\n\n" + record.Draft
		} else {
			next = record.Draft
		}
	}
	h.Draft = next
	h.Pasted = append(slices.Clone(h.Pasted), record.Pasted...)
	h.emitComposerReset()
	for _, att := range record.Attachments {
		if h.persist != nil && !h.persist.attachmentAvailable(att) {
			continue
		}
		data := h.savedAttachmentBytes(att)
		if len(data) == 0 {
			continue
		}
		h.StageBytes(att.Name, att.MimeType, data)
	}
	h.SaveActiveToBucket()
	h.scheduleComposerPersist()
	h.emitStateChanged()
	return true
}
