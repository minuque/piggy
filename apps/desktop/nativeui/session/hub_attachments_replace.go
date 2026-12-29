package session

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

var ErrAttachmentNotFound = errors.New("attachment not found")

func syncAttachmentExt(name, mimeType string) string {
	var wantExt string
	switch mimeType {
	case "image/png":
		wantExt = ".png"
	case "image/jpeg":
		wantExt = ".jpg"
	case "image/webp":
		wantExt = ".webp"
	case "image/gif":
		wantExt = ".gif"
	default:
		return name
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" {
		return name + wantExt
	}
	if ext == wantExt || (wantExt == ".jpg" && ext == ".jpeg") {
		return name
	}
	return strings.TrimSuffix(name, filepath.Ext(name)) + wantExt
}

func (h *Hub) ReplaceAttachmentBytes(key, name, mimeType string, data []byte) error {
	if h.Client == nil {
		return errors.New("gateway disconnected")
	}
	if len(data) == 0 {
		return ErrAttachmentEmpty
	}
	mt := normalizeAttachmentMime(name, mimeType, data)
	if len(data) > MaxAttachmentImageBytes {
		return ErrAttachmentTooLarge
	}
	idx := slices.IndexFunc(h.Attachments, func(a StagedAttachment) bool { return a.Key == key })
	if idx < 0 {
		if alias := h.localRefs[key]; alias != "" {
			idx = slices.IndexFunc(h.Attachments, func(a StagedAttachment) bool { return a.Key == alias })
		}
	}
	if idx < 0 || h.Attachments[idx].Queued {
		return ErrAttachmentNotFound
	}
	old := h.Attachments[idx]
	nextName := strings.TrimSpace(name)
	if nextName == "" {
		nextName = old.Name
	}
	nextName = syncAttachmentExt(nextName, mt)
	var ids []string
	h.dropAttachment(old, &ids)
	batch := h.ensureAttachmentBatch()
	h.attachmentSeq++
	newKey := fmt.Sprintf("local-attachment:%d", h.attachmentSeq)
	cloned := slices.Clone(data)
	h.rememberStagedBytes(newKey, cloned, mt)
	h.bindLocalRef(old.Key, newKey)
	if key != old.Key {
		h.bindLocalRef(key, newKey)
	}
	up := &stagedUpload{done: make(chan struct{})}
	if h.uploads == nil {
		h.uploads = make(map[string]*stagedUpload)
	}
	h.uploads[newKey] = up
	h.Attachments[idx] = StagedAttachment{
		Key:         newKey,
		Name:        nextName,
		MimeType:    mt,
		Size:        len(cloned),
		Owner:       old.Owner,
		SourceKey:   old.SourceKey,
		ContentHash: attachmentHash(cloned),
	}
	h.SaveActiveToBucket()
	h.emitStateChanged()
	if len(ids) > 0 {
		h.discardStaged(batch, ids)
	}
	h.launchUpload(newKey, batch, nextName, mt, cloned, up)
	return nil
}
