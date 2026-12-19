package session

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	composerStoreName          = "native-composer.json"
	composerBlobDirName        = "native-composer-blobs"
	composerStoreVersion       = 1
	composerSaveDelay          = 300 * time.Millisecond
	maxStoredAttachmentBytes   = 50 * 1024 * 1024
	MaxStashEntries            = 100
	persistedBlobFileExtension = ".bin"
)

type savedAttachment struct {
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	Size     int    `json:"size,omitempty"`
	Owner    string `json:"owner,omitempty"`
	Path     string `json:"path,omitempty"`
	Blob     string `json:"blob,omitempty"`
	Data     []byte `json:"-"`
}

type savedDraft struct {
	Draft         string            `json:"draft,omitempty"`
	Pasted        []string          `json:"pasted,omitempty"`
	Attachments   []savedAttachment `json:"attachments,omitempty"`
	DraftModel    gateway.ModelRef  `json:"draftModel,omitempty"`
	DraftThinking string            `json:"draftThinking,omitempty"`
	Cwd           string            `json:"cwd,omitempty"`
	CreatedAt     int64             `json:"createdAt,omitempty"`
	UpdatedAt     int64             `json:"updatedAt,omitempty"`
	Parked        *savedDraft       `json:"parked,omitempty"`
}

type savedStashEntry struct {
	ID          string            `json:"id"`
	CreatedAt   int64             `json:"createdAt"`
	Draft       string            `json:"draft,omitempty"`
	Pasted      []string          `json:"pasted,omitempty"`
	Attachments []savedAttachment `json:"attachments,omitempty"`
}

type persistedComposer struct {
	Version int                   `json:"version"`
	Drafts  map[string]savedDraft `json:"drafts,omitempty"`
	Stash   []savedStashEntry     `json:"stash,omitempty"`
}

type stashRecord struct {
	ID          string
	CreatedAt   int64
	Draft       string
	Pasted      []string
	Attachments []savedAttachment
}

type StashEntry struct {
	ID              string
	CreatedAt       int64
	Draft           string
	AttachmentCount int
}

type composerPersist struct {
	path       string
	blobDir    string
	mu         sync.Mutex
	writeMu    sync.Mutex
	timer      *time.Timer
	pending    *persistedComposer
	closed     bool
	wroteBlobs map[string]bool
}

func newStoreID(prefix string) string {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err == nil {
		return prefix + "-" + hex.EncodeToString(raw[:])
	}
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func newComposerPersist() *composerPersist {
	path := theme.StateFilePath(composerStoreName)
	if path == "" {
		return nil
	}
	return &composerPersist{
		path:       path,
		blobDir:    filepath.Join(filepath.Dir(path), composerBlobDirName),
		wroteBlobs: make(map[string]bool),
	}
}

func validBlobID(id string) bool {
	if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return false
	}
	return true
}

func (p *composerPersist) blobPath(id string) string {
	return filepath.Join(p.blobDir, id+persistedBlobFileExtension)
}

func (p *composerPersist) load() persistedComposer {
	raw, err := os.ReadFile(p.path)
	if err != nil {
		return persistedComposer{}
	}
	var out persistedComposer
	if json.Unmarshal(raw, &out) != nil {
		return persistedComposer{}
	}
	return out
}

func (p *composerPersist) attachmentAvailable(sa savedAttachment) bool {
	if len(sa.Data) > 0 {
		return true
	}
	if sa.Blob != "" && validBlobID(sa.Blob) && p != nil {
		if _, err := os.Stat(p.blobPath(sa.Blob)); err == nil {
			return true
		}
	}
	if sa.Path != "" {
		if _, err := os.Stat(sa.Path); err == nil {
			return true
		}
	}
	return false
}

func (p *composerPersist) readAttachment(sa savedAttachment) []byte {
	if len(sa.Data) > 0 {
		return sa.Data
	}
	if sa.Blob != "" && validBlobID(sa.Blob) && p != nil {
		if data, err := os.ReadFile(p.blobPath(sa.Blob)); err == nil && len(data) > 0 {
			return data
		}
	}
	if sa.Path != "" {
		if data, err := os.ReadFile(sa.Path); err == nil && len(data) > 0 {
			return data
		}
	}
	return nil
}

func (p *composerPersist) schedule(snap *persistedComposer) {
	if p == nil || snap == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.pending = snap
	if p.timer != nil {
		p.timer.Stop()
	}
	p.timer = time.AfterFunc(composerSaveDelay, p.flushPending)
}

func (p *composerPersist) flushPending() {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.timer = nil
	snap := p.pending
	p.pending = nil
	p.mu.Unlock()
	if snap == nil {
		return
	}
	p.write(snap)
}

func (p *composerPersist) flush() {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	snap := p.pending
	p.pending = nil
	p.closed = true
	p.mu.Unlock()
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if snap != nil {
		p.writeLocked(snap)
	}
}

func (p *composerPersist) write(snap *persistedComposer) {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	p.writeLocked(snap)
}

func (p *composerPersist) writeLocked(snap *persistedComposer) {
	if err := os.MkdirAll(p.blobDir, 0o755); err != nil {
		return
	}
	referenced := make(map[string]bool)
	writeAttachments := func(atts []savedAttachment) bool {
		for _, att := range atts {
			if att.Blob == "" || !validBlobID(att.Blob) {
				continue
			}
			referenced[att.Blob] = true
			if len(att.Data) == 0 || p.wroteBlobs[att.Blob] {
				continue
			}
			if err := writeFileAtomic(p.blobPath(att.Blob), att.Data); err != nil {
				return false
			}
			p.wroteBlobs[att.Blob] = true
		}
		return true
	}
	for _, draft := range snap.Drafts {
		if !writeAttachments(draft.Attachments) {
			return
		}
		if draft.Parked != nil && !writeAttachments(draft.Parked.Attachments) {
			return
		}
	}
	for _, entry := range snap.Stash {
		if !writeAttachments(entry.Attachments) {
			return
		}
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(p.path), 0o755); err != nil {
		return
	}
	if err := writeFileAtomic(p.path, raw); err != nil {
		return
	}
	p.collectBlobs(referenced)
}

func (p *composerPersist) collectBlobs(referenced map[string]bool) {
	entries, err := os.ReadDir(p.blobDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), persistedBlobFileExtension) {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), persistedBlobFileExtension)
		if referenced[id] {
			continue
		}
		delete(p.wroteBlobs, id)
		_ = os.Remove(filepath.Join(p.blobDir, entry.Name()))
	}
}

func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}
