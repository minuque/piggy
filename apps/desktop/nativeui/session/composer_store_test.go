package session

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type storedUpload struct {
	name     string
	mimeType string
	data     []byte
}

type composerStubClient struct {
	gateway.GatewayClient
	mu      sync.Mutex
	uploads []storedUpload
	next    int
}

func (c *composerStubClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *composerStubClient) OnDisconnect(func(error)) {}

func (c *composerStubClient) Close() error { return nil }

func (c *composerStubClient) StageAttachment(_ context.Context, _ string, name, mimeType string, data []byte) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	c.uploads = append(c.uploads, storedUpload{name: name, mimeType: mimeType, data: slices.Clone(data)})
	return fmt.Sprintf("att-%d", c.next), nil
}

func (c *composerStubClient) DiscardAttachments(_ context.Context, _ string, _ ...string) error {
	return nil
}

func (c *composerStubClient) uploadsSnapshot() []storedUpload {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.uploads)
}

func waitCondition(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if check() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for condition")
}

func newStoreHub(client gateway.GatewayClient) *Hub {
	return NewHub(client, "", HubHooks{RunUI: func(fn func()) { fn() }})
}

func TestDraftStoreRoundTripAndRemoval(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	client := &composerStubClient{}
	hub := newStoreHub(client)
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	hub.Draft = "draft with @ref"
	hub.AddPasted("pasted\nblock")
	hub.StageBytes("note.txt", "text/plain", []byte("attachment bytes"))
	waitCondition(t, func() bool {
		return len(hub.Attachments) == 1 && hub.Attachments[0].ID != ""
	})
	hub.SaveActiveToBucket()
	hub.Close()

	client2 := &composerStubClient{}
	var composerDraft string
	var hub2 *Hub
	hub2 = NewHub(client2, "", HubHooks{
		RunUI:           func(fn func()) { fn() },
		ReadDraft:       func() string { return composerDraft },
		OnComposerReset: func() { composerDraft = hub2.Draft },
	})
	restored := hub2.Bucket("s1")
	if restored.Draft != "draft with @ref" {
		t.Fatalf("draft not restored: %q", restored.Draft)
	}
	if len(restored.Pasted) != 1 || restored.Pasted[0] != "pasted\nblock" {
		t.Fatalf("pasted not restored: %#v", restored.Pasted)
	}
	if len(restored.Attachments) != 1 || restored.Attachments[0].Name != "note.txt" {
		t.Fatalf("attachments not restored: %#v", restored.Attachments)
	}
	hub2.ActiveSessionID = "s1"
	hub2.SyncActiveFromBucket()
	hub2.emitComposerReset()
	hub2.restageRestoredAttachments(restored)
	waitCondition(t, func() bool {
		uploads := client2.uploadsSnapshot()
		return len(uploads) == 1 && string(uploads[0].data) == "attachment bytes"
	})
	if len(hub2.Attachments) != 1 || hub2.Attachments[0].Name != "note.txt" {
		t.Fatalf("attachments not restaged: %#v", hub2.Attachments)
	}
	if hub2.Draft != "draft with @ref" || len(hub2.Pasted) != 1 {
		t.Fatalf("restaging lost draft state: draft=%q pasted=%#v", hub2.Draft, hub2.Pasted)
	}

	hub2.Draft = ""
	composerDraft = ""
	hub2.Pasted = nil
	hub2.ClearAttachments(true)
	hub2.SaveActiveToBucket()
	hub2.Close()

	hub3 := newStoreHub(&composerStubClient{})
	empty := hub3.Bucket("s1")
	if hasDraftContent(empty.Draft, empty.Pasted, len(empty.Attachments)) {
		t.Fatalf("emptied draft should be removed: %#v", empty)
	}
}

func TestDraftSessionMetadataPersists(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	id := DraftSessionID("/repo/piggy")
	hub := newStoreHub(&composerStubClient{})
	hub.Drafts[id] = gateway.SessionMetadata{ID: id, Cwd: "/repo/piggy", CreatedAt: 100, UpdatedAt: 200}
	hub.ActiveSessionID = id
	bucket := hub.Bucket(id)
	hub.Draft = "draft session body"
	bucket.DraftModel = gateway.ModelRef{Provider: "p", ID: "m"}
	bucket.DraftThinking = "high"
	hub.SaveActiveToBucket()
	hub.Close()

	hub2 := newStoreHub(&composerStubClient{})
	meta, ok := hub2.Drafts[id]
	if !ok || meta.Cwd != "/repo/piggy" || meta.CreatedAt != 100 || meta.UpdatedAt != 200 {
		t.Fatalf("draft session metadata not restored: %#v ok=%v", meta, ok)
	}
	restored := hub2.Bucket(id)
	if restored.Draft != "draft session body" || restored.DraftModel.ID != "m" || restored.DraftThinking != "high" {
		t.Fatalf("draft session fields not restored: %#v", restored)
	}
	if title := hub2.SessionTitle(meta); title != "draft session body" {
		t.Fatalf("restored draft title = %q", title)
	}
	hub2.DiscardDraft(id)
	hub2.persist.flush()
	hub3 := newStoreHub(&composerStubClient{})
	if _, exists := hub3.Drafts[id]; exists {
		t.Fatal("discarded draft session should not persist")
	}
}

func TestStashRoundTripAndRestore(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	client := &composerStubClient{}
	hub := newStoreHub(client)
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	hub.Draft = "stashed text"
	hub.AddPasted("stashed pasted")
	hub.StageBytes("stash.txt", "text/plain", []byte("stash bytes"))
	waitCondition(t, func() bool {
		return len(hub.Attachments) == 1 && hub.Attachments[0].ID != ""
	})
	if !hub.StashActiveDraft() {
		t.Fatal("expected draft to be stashed")
	}
	if hub.ActiveDraftHasContent() {
		t.Fatal("composer should be empty after stashing")
	}
	entries := hub.StashEntries()
	if len(entries) != 1 || entries[0].Draft != "stashed text" || entries[0].AttachmentCount != 1 {
		t.Fatalf("unexpected stash entries: %#v", entries)
	}
	hub.Close()

	client2 := &composerStubClient{}
	var composerDraft string
	var hub2 *Hub
	hub2 = NewHub(client2, "", HubHooks{
		RunUI:           func(fn func()) { fn() },
		ReadDraft:       func() string { return composerDraft },
		OnComposerReset: func() { composerDraft = hub2.Draft },
	})
	entries = hub2.StashEntries()
	if len(entries) != 1 || entries[0].Draft != "stashed text" || entries[0].AttachmentCount != 1 {
		t.Fatalf("stash not restored from disk: %#v", entries)
	}
	hub2.ActiveSessionID = "s1"
	hub2.Bucket("s1")
	hub2.Draft = "current draft"
	composerDraft = "current draft"
	if !hub2.RestoreStashEntry(entries[0].ID) {
		t.Fatal("expected stash restore")
	}
	if hub2.Draft != "current draft\n\nstashed text" {
		t.Fatalf("restored draft = %q", hub2.Draft)
	}
	if len(hub2.Pasted) != 1 || hub2.Pasted[0] != "stashed pasted" {
		t.Fatalf("restored pasted = %#v", hub2.Pasted)
	}
	waitCondition(t, func() bool {
		uploads := client2.uploadsSnapshot()
		return len(uploads) == 1 && string(uploads[0].data) == "stash bytes"
	})
	if len(hub2.StashEntries()) != 0 {
		t.Fatal("stash entry should be removed after restore")
	}
	if len(hub2.Attachments) != 1 || hub2.Attachments[0].Name != "stash.txt" {
		t.Fatalf("restored attachments = %#v", hub2.Attachments)
	}
	hub2.Close()

	hub3 := newStoreHub(&composerStubClient{})
	if len(hub3.StashEntries()) != 0 {
		t.Fatal("stash restore should persist removal")
	}
	restored := hub3.Bucket("s1")
	if restored.Draft != "current draft\n\nstashed text" {
		t.Fatalf("restored draft not persisted: %#v", restored)
	}
}
