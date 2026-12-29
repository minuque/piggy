package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	MaxAttachmentFileBytes  = 25 * 1024 * 1024
	MaxAttachmentImageBytes = 3 * 1024 * 1024
	MaxAttachmentBatchItems = 8
	localImageCap           = 48
	sentImagesCap           = 8
	sentImagesClockSkew     = 5000
	transcriptImageRef      = "/api/v1/"
)

var (
	ErrAttachmentEmpty     = errors.New("attachment empty")
	ErrAttachmentTooLarge  = errors.New("attachment too large")
	ErrAttachmentBatchFull = errors.New("attachment batch full")
	ErrAttachmentDuplicate = errors.New("attachment duplicate")
)

type localImage struct {
	data     []byte
	mimeType string
}

type stagedUpload struct {
	done    chan struct{}
	id      string
	err     error
	dropped bool
}

type sentImages struct {
	text   string
	keys   []string
	sentAt int64
}

func IsImageMime(mimeType string) bool {
	return strings.HasPrefix(strings.ToLower(mimeType), "image/")
}

func attachmentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func normalizeAttachmentMime(name, mimeType string, data []byte) string {
	mt := strings.TrimSpace(mimeType)
	if semi := strings.IndexByte(mt, ';'); semi >= 0 {
		mt = strings.TrimSpace(mt[:semi])
	}
	mt = strings.ToLower(mt)
	if mt != "" && mt != "application/octet-stream" {
		return mt
	}
	if ext := strings.TrimSpace(filepath.Ext(name)); ext != "" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			if semi := strings.IndexByte(byExt, ';'); semi >= 0 {
				byExt = strings.TrimSpace(byExt[:semi])
			}
			return strings.ToLower(byExt)
		}
	}
	if len(data) > 0 {
		detected := http.DetectContentType(data)
		if semi := strings.IndexByte(detected, ';'); semi >= 0 {
			detected = strings.TrimSpace(detected[:semi])
		}
		if detected != "" {
			return strings.ToLower(detected)
		}
	}
	return "application/octet-stream"
}

func (h *Hub) attachmentOwner() string {
	if h.Hooks.AttachmentOwner != nil {
		return h.Hooks.AttachmentOwner()
	}
	return ""
}

func (h *Hub) hasDuplicateAttachment(owner, name, sourceKey, hash string, size int) bool {
	for _, a := range h.Attachments {
		if a.Queued || a.Owner != owner {
			continue
		}
		if sourceKey != "" && a.SourceKey != "" && a.SourceKey == sourceKey {
			return true
		}
		if a.Name != name || a.Size != size {
			continue
		}
		existingHash := a.ContentHash
		if existingHash == "" {
			if raw, ok := h.stagedBytes[a.Key]; ok && len(raw) > 0 {
				existingHash = attachmentHash(raw)
			}
		}
		if existingHash != "" && existingHash == hash {
			return true
		}
	}
	return false
}

func (h *Hub) draftAttachmentCount(owner string) int {
	n := 0
	for _, a := range h.Attachments {
		if !a.Queued && a.Owner == owner {
			n++
		}
	}
	return n
}

func (h *Hub) StageAttachmentChecked(name, mimeType, sourceKey string, data []byte) error {
	if h.Client == nil {
		return errors.New("gateway disconnected")
	}
	if len(data) == 0 {
		return ErrAttachmentEmpty
	}
	mt := normalizeAttachmentMime(name, mimeType, data)
	limit := MaxAttachmentFileBytes
	if IsImageMime(mt) {
		limit = MaxAttachmentImageBytes
	}
	if len(data) > limit {
		return ErrAttachmentTooLarge
	}
	owner := h.attachmentOwner()
	if h.draftAttachmentCount(owner) >= MaxAttachmentBatchItems {
		return ErrAttachmentBatchFull
	}
	hash := attachmentHash(data)
	if h.hasDuplicateAttachment(owner, name, sourceKey, hash, len(data)) {
		return ErrAttachmentDuplicate
	}
	h.stageBytesWithMeta(name, mt, sourceKey, hash, data)
	return nil
}

func (h *Hub) StageBytes(name, mimeType string, data []byte) {
	if h.Client == nil || len(data) == 0 {
		return
	}
	h.stageBytesWithMeta(name, mimeType, "", attachmentHash(data), data)
}

func (h *Hub) stageBytesWithMeta(name, mimeType, sourceKey, hash string, data []byte) {
	if h.Client == nil || len(data) == 0 {
		return
	}
	if h.AttachmentBatch == "" {
		h.AttachmentBatch = fmt.Sprintf("batch-%d", time.Now().UnixNano())
	}
	batch := h.AttachmentBatch
	owner := h.attachmentOwner()
	h.attachmentSeq++
	key := fmt.Sprintf("local-attachment:%d", h.attachmentSeq)
	h.rememberStagedBytes(key, data, mimeType)
	up := &stagedUpload{done: make(chan struct{})}
	if h.uploads == nil {
		h.uploads = make(map[string]*stagedUpload)
	}
	h.uploads[key] = up
	h.Attachments = append(h.Attachments, StagedAttachment{
		Key:         key,
		Name:        name,
		MimeType:    mimeType,
		Size:        len(data),
		Owner:       owner,
		SourceKey:   sourceKey,
		ContentHash: hash,
	})
	h.SaveActiveToBucket()
	h.emitStateChanged()
	h.launchUpload(key, batch, name, mimeType, data, up)
}

func (h *Hub) launchUpload(key, batch, name, mimeType string, data []byte, up *stagedUpload) {
	client := h.Client
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		up.id, up.err = client.StageAttachment(ctx, batch, name, mimeType, data)
		h.RunUI(func() { h.finishUpload(key, batch, up) })
		close(up.done)
	}()
}

func (h *Hub) HasFailedAttachments() bool {
	return slices.ContainsFunc(h.Attachments, func(a StagedAttachment) bool { return a.Error != "" })
}

func (h *Hub) RetryAttachment(key string) {
	if h.Client == nil {
		return
	}
	if h.uploads[key] != nil {
		return
	}
	idx := slices.IndexFunc(h.Attachments, func(a StagedAttachment) bool { return a.Key == key })
	if idx < 0 {
		return
	}
	att := h.Attachments[idx]
	if att.Error == "" || att.Retrying {
		return
	}
	data, ok := h.stagedBytes[key]
	if !ok || len(data) == 0 {
		return
	}
	batch := h.ensureAttachmentBatch()
	h.Attachments[idx].Retrying = true
	up := &stagedUpload{done: make(chan struct{})}
	if h.uploads == nil {
		h.uploads = make(map[string]*stagedUpload)
	}
	h.uploads[key] = up
	h.SaveActiveToBucket()
	h.emitStateChanged()
	h.launchUpload(key, batch, att.Name, att.MimeType, data, up)
}

func (h *Hub) StageFilePaths(paths []string) {
	if len(paths) == 0 {
		return
	}
	go func() {
		for _, p := range paths {
			data, readErr := os.ReadFile(p)
			if readErr != nil || len(data) == 0 {
				continue
			}
			mimeType := mime.TypeByExtension(filepath.Ext(p))
			if mimeType == "" {
				mimeType = "application/octet-stream"
			}
			name := filepath.Base(p)
			h.RunUI(func() {
				h.StageBytes(name, mimeType, data)
			})
		}
	}()
}

func (h *Hub) finishUpload(key, batch string, up *stagedUpload) {
	delete(h.uploads, key)
	if up.err == nil {
		h.bindLocalRef(up.id, key)
	}
	if up.dropped {
		if up.err == nil {
			h.discardStaged(batch, []string{up.id})
		}
		return
	}
	active := h.AttachmentBatch == batch
	atts := &h.Attachments
	if !active {
		atts = nil
		for _, b := range h.Buckets {
			if b.AttachmentBatch == batch && b.ID != h.ActiveSessionID {
				atts = &b.Attachments
				break
			}
		}
	}
	if atts == nil {
		return
	}
	idx := slices.IndexFunc(*atts, func(a StagedAttachment) bool { return a.Key == key })
	if idx < 0 {
		return
	}
	if up.err != nil {
		(*atts)[idx].ID = ""
		(*atts)[idx].Error = up.err.Error()
		(*atts)[idx].Retrying = false
	} else {
		(*atts)[idx].ID = up.id
		(*atts)[idx].Error = ""
		(*atts)[idx].Retrying = false
	}
	if !active {
		return
	}
	if len(h.Attachments) == 0 {
		h.ClearAttachments(true)
		return
	}
	h.SaveActiveToBucket()
	h.emitStateChanged()
}

func (h *Hub) RemoveAttachments(keys ...string) {
	if len(keys) == 0 {
		return
	}
	var ids []string
	h.Attachments = slices.DeleteFunc(h.Attachments, func(a StagedAttachment) bool {
		if !slices.Contains(keys, a.Key) {
			return false
		}
		if a.Queued {
			return true
		}
		h.dropAttachment(a, &ids)
		return true
	})
	if len(h.Attachments) == 0 {
		h.ClearAttachments(true)
		return
	}
	h.SaveActiveToBucket()
	h.emitStateChanged()
	if len(ids) > 0 {
		h.discardStaged(h.AttachmentBatch, ids)
	}
}

func (h *Hub) ClearAttachments(discard bool) {
	batch := h.AttachmentBatch
	if discard {
		for _, a := range h.Attachments {
			if !a.Queued {
				h.dropAttachment(a, nil)
			}
		}
	}
	h.AttachmentBatch = ""
	h.Attachments = nil
	h.SaveActiveToBucket()
	h.emitStateChanged()
	if discard && batch != "" {
		h.discardStaged(batch, nil)
	}
}

func (h *Hub) dropAttachment(a StagedAttachment, ids *[]string) {
	if up := h.uploads[a.Key]; up != nil {
		up.dropped = true
	} else if ids != nil && a.ID != "" {
		*ids = append(*ids, a.ID)
	}
	h.forgetStagedBytes(a.Key)
}

func (h *Hub) discardStaged(batch string, ids []string) {
	if batch == "" || h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = h.Client.DiscardAttachments(ctx, batch, ids...)
	}()
}

func (h *Hub) pendingUploads(atts []StagedAttachment) []*stagedUpload {
	ups := make([]*stagedUpload, len(atts))
	for i, a := range atts {
		ups[i] = h.uploads[a.Key]
	}
	return ups
}

func awaitUploads(ctx context.Context, atts []StagedAttachment, ups []*stagedUpload) ([]StagedAttachment, error) {
	out := make([]StagedAttachment, 0, len(atts))
	var errs []error
	for i, a := range atts {
		if up := ups[i]; up != nil {
			select {
			case <-up.done:
			case <-ctx.Done():
				return out, ctx.Err()
			}
			if up.err != nil {
				errs = append(errs, up.err)
				a.ID = ""
				a.Error = up.err.Error()
				a.Retrying = false
				out = append(out, a)
				continue
			}
			a.ID = up.id
			a.Error = ""
			a.Retrying = false
		}
		out = append(out, a)
	}
	return out, errors.Join(errs...)
}

func (h *Hub) rememberLocalImage(key string, data []byte, mimeType string) {
	if h.localImages == nil {
		h.localImages = make(map[string]localImage)
	}
	h.localImages[key] = localImage{data: data, mimeType: mimeType}
	h.localImageOrder = append(h.localImageOrder, key)
	for len(h.localImageOrder) > localImageCap {
		delete(h.localImages, h.localImageOrder[0])
		h.localImageOrder = h.localImageOrder[1:]
	}
}

func (h *Hub) forgetLocalImage(key string) {
	if _, ok := h.localImages[key]; !ok {
		return
	}
	delete(h.localImages, key)
	h.localImageOrder = slices.DeleteFunc(h.localImageOrder, func(k string) bool { return k == key })
}

func (h *Hub) bindLocalRef(ref, key string) {
	if h.localRefs == nil || len(h.localRefs) >= 4*localImageCap {
		h.localRefs = make(map[string]string)
	}
	h.localRefs[ref] = key
}

func (h *Hub) AttachmentKey(id string) string {
	if key, ok := h.localRefs[id]; ok {
		return key
	}
	return "attachment:" + id
}

func (h *Hub) LocalImage(ref string) (key string, data []byte, mimeType string, ok bool) {
	key = ref
	if alias, found := h.localRefs[ref]; found {
		key = alias
	}
	img, ok := h.localImages[key]
	return key, img.data, img.mimeType, ok
}

func (h *Hub) imageKeys(atts []StagedAttachment) []string {
	var keys []string
	for _, a := range atts {
		if _, ok := h.localImages[a.Key]; ok {
			keys = append(keys, a.Key)
		}
	}
	return keys
}

func (h *Hub) noteSentImages(sessionID, text string, atts []StagedAttachment) {
	keys := h.imageKeys(atts)
	b := h.PeekBucket(sessionID)
	if len(keys) == 0 || b == nil {
		return
	}
	b.sentImages = append(b.sentImages, sentImages{text: text, keys: keys, sentAt: time.Now().UnixMilli()})
	if len(b.sentImages) > sentImagesCap {
		b.sentImages = b.sentImages[len(b.sentImages)-sentImagesCap:]
	}
}

func (h *Hub) claimSentImages(b *Bucket, items []gateway.TranscriptItem) {
	if b == nil || len(b.sentImages) == 0 {
		return
	}
	for i := len(items) - 1; i >= 0 && len(b.sentImages) > 0; i-- {
		it := items[i]
		if it.Role != "user" {
			continue
		}
		if it.Timestamp > 0 && it.Timestamp < b.sentImages[0].sentAt-sentImagesClockSkew {
			return
		}
		var refs []string
		for _, p := range it.Content {
			if p.Type == "image" && strings.HasPrefix(p.Data, transcriptImageRef) {
				refs = append(refs, p.Data)
			}
		}
		if len(refs) == 0 || h.localRefs[refs[0]] != "" {
			continue
		}
		text := JoinTextParts(it.Content)
		at := slices.IndexFunc(b.sentImages, func(s sentImages) bool {
			return len(s.keys) == len(refs) && strings.HasPrefix(text, s.text) && (it.Timestamp == 0 || it.Timestamp >= s.sentAt-sentImagesClockSkew)
		})
		if at < 0 {
			continue
		}
		for j, ref := range refs {
			h.bindLocalRef(ref, b.sentImages[at].keys[j])
		}
		b.sentImages = slices.Delete(b.sentImages, at, at+1)
	}
}

func (h *Hub) ReplacedFrom(id string) string {
	if h.Transcript != nil {
		if old := h.Transcript.ReplacedFrom(id); old != "" {
			return old
		}
	}
	if b := h.PeekBucket(h.ActiveSessionID); b != nil {
		return b.echoReplaced[id]
	}
	return ""
}

func echoContent(msg string, atts []StagedAttachment, imageKeys []string) []gateway.ContentPart {
	text := msg
	if len(atts) > 0 {
		lines := make([]string, len(atts))
		for i, a := range atts {
			lines[i] = fmt.Sprintf("- %s — %s — %d", a.Name, a.MimeType, a.Size)
		}
		block := "<attached_files>\n" + strings.Join(lines, "\n") + "\n</attached_files>"
		if text != "" {
			text += "\n\n" + block
		} else {
			text = block
		}
	}
	parts := []gateway.ContentPart{{Type: "text", Text: text}}
	for _, key := range imageKeys {
		for _, a := range atts {
			if a.Key == key {
				parts = append(parts, gateway.ContentPart{Type: "image", Data: key, MimeType: a.MimeType})
			}
		}
	}
	return parts
}
