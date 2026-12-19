package session

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type discardCall struct {
	batch string
	ids   []string
}

type stubDiscardClient struct {
	gateway.GatewayClient
	calls chan discardCall
}

func (c *stubDiscardClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubDiscardClient) OnDisconnect(func(error)) {}

func (c *stubDiscardClient) DiscardAttachments(_ context.Context, batch string, ids ...string) error {
	c.calls <- discardCall{batch: batch, ids: ids}
	return nil
}

func nextDiscard(t *testing.T, client *stubDiscardClient) discardCall {
	t.Helper()
	select {
	case call := <-client.calls:
		return call
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for DiscardAttachments")
		return discardCall{}
	}
}

func TestRemoveAttachmentsDiscardsOnGateway(t *testing.T) {
	client := &stubDiscardClient{calls: make(chan discardCall, 4)}
	hub := NewHub(client, "", HubHooks{RunUI: func(fn func()) { fn() }})
	hub.AttachmentBatch = "b1"
	hub.Attachments = []StagedAttachment{{Key: "a", ID: "a"}, {Key: "b", ID: "b"}, {Key: "c", ID: "c"}}

	hub.RemoveAttachments("b")
	if call := nextDiscard(t, client); call.batch != "b1" || !slices.Equal(call.ids, []string{"b"}) {
		t.Fatalf("removing one attachment should discard only it, got %+v", call)
	}
	if hub.AttachmentBatch != "b1" || len(hub.Attachments) != 2 {
		t.Fatalf("remaining attachments should keep the batch, got batch=%q atts=%+v", hub.AttachmentBatch, hub.Attachments)
	}

	hub.RemoveAttachments("a", "c")
	if call := nextDiscard(t, client); call.batch != "b1" || len(call.ids) != 0 {
		t.Fatalf("removing the last attachments should discard the whole batch, got %+v", call)
	}
	if hub.AttachmentBatch != "" || len(hub.Attachments) != 0 {
		t.Fatalf("batch should be cleared, got batch=%q atts=%+v", hub.AttachmentBatch, hub.Attachments)
	}
}

type uploadCall struct {
	batch    string
	name     string
	mimeType string
	data     []byte
}

type stubUploadClient struct {
	gateway.GatewayClient
	mu      sync.Mutex
	calls   []uploadCall
	results []error
	hold    []chan struct{}
	started chan uploadCall
}

func (c *stubUploadClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubUploadClient) OnDisconnect(func(error)) {}

func (c *stubUploadClient) StageAttachment(ctx context.Context, batch, name, mimeType string, data []byte) (string, error) {
	c.mu.Lock()
	call := uploadCall{batch: batch, name: name, mimeType: mimeType, data: slices.Clone(data)}
	index := len(c.calls)
	c.calls = append(c.calls, call)
	var err error
	if len(c.results) > 0 {
		err = c.results[0]
		c.results = c.results[1:]
	}
	var hold chan struct{}
	if index < len(c.hold) {
		hold = c.hold[index]
	}
	started := c.started
	c.mu.Unlock()
	if started != nil {
		started <- call
	}
	if hold != nil {
		select {
		case <-hold:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("att-%d", index+1), nil
}

func (c *stubUploadClient) Calls() []uploadCall {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.calls)
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for condition")
}

func TestFailedImageStaysInComposerAndRetries(t *testing.T) {
	client := &stubUploadClient{results: []error{errors.New("boom")}}
	notices := 0
	hub := NewHub(client, "", HubHooks{
		RunUI:    func(fn func()) { fn() },
		OnNotice: func(string, string) { notices++ },
	})
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	data := []byte("image-bytes")
	hub.StageBytes("shot.png", "image/png", data)
	key := hub.Attachments[0].Key
	waitFor(t, func() bool { return len(hub.Attachments) == 1 && hub.Attachments[0].Error == "boom" })
	batch := hub.AttachmentBatch
	if batch == "" {
		t.Fatal("failed upload should keep the attachment batch")
	}
	if !hub.HasFailedAttachments() {
		t.Fatal("failed upload should block sending")
	}
	if notices != 0 {
		t.Fatalf("failed upload should not raise a toast, got %d notices", notices)
	}
	if _, got, _, ok := hub.LocalImage(key); !ok || !slices.Equal(got, data) {
		t.Fatal("failed image should keep its local bytes for preview and retry")
	}
	hub.Draft = "keep me"
	hub.SubmitTextWithMode("keep me", false)
	if len(hub.Attachments) != 1 || hub.AttachmentBatch != batch || hub.Draft != "keep me" {
		t.Fatal("sending should do nothing while an attachment failed")
	}
	release := make(chan struct{})
	client.mu.Lock()
	client.hold = []chan struct{}{nil, release}
	client.mu.Unlock()
	hub.RetryAttachment(key)
	waitFor(t, func() bool { return len(client.Calls()) == 2 && hub.Attachments[0].Retrying })
	if !hub.HasFailedAttachments() {
		t.Fatal("retrying a failed upload should still block sending")
	}
	close(release)
	waitFor(t, func() bool {
		return len(hub.Attachments) == 1 && hub.Attachments[0].Error == "" && hub.Attachments[0].ID == "att-2"
	})
	calls := client.Calls()
	if calls[0].batch != batch || calls[1].batch != batch {
		t.Fatalf("retry should reuse the attachment batch, got %q then %q", calls[0].batch, calls[1].batch)
	}
	if !slices.Equal(calls[1].data, data) {
		t.Fatal("retry should upload the locally kept bytes")
	}
	if hub.HasFailedAttachments() {
		t.Fatal("successful retry should unblock sending")
	}
	if _, ok := hub.uploadData[key]; ok {
		t.Fatal("successful upload should release its retry bytes")
	}
}

func TestUploadFailureAfterSendRestoresFailedAttachment(t *testing.T) {
	release := make(chan struct{})
	client := &stubUploadClient{
		results: []error{errors.New("late failure")},
		hold:    []chan struct{}{release},
	}
	notices := 0
	hub := NewHub(client, "", HubHooks{
		RunUI:    func(fn func()) { fn() },
		OnNotice: func(string, string) { notices++ },
	})
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	hub.StageBytes("notes.txt", "text/plain", []byte("payload"))
	key := hub.Attachments[0].Key
	batch := hub.AttachmentBatch
	waitFor(t, func() bool { return len(client.Calls()) == 1 })
	hub.SubmitTextWithMode("send it", false)
	if len(hub.Attachments) != 0 || hub.Draft != "" {
		t.Fatal("submitting should clear the draft while uploads finish")
	}
	close(release)
	waitFor(t, func() bool { return len(hub.Attachments) == 1 && hub.Attachments[0].Error == "late failure" })
	if hub.Draft != "send it" {
		t.Fatalf("failed upload should restore the draft text, got %q", hub.Draft)
	}
	if hub.Attachments[0].Key != key || hub.AttachmentBatch != batch {
		t.Fatal("restored failed attachment should keep its key and batch")
	}
	if !hub.HasFailedAttachments() {
		t.Fatal("restored failed attachment should block sending")
	}
	if notices != 0 {
		t.Fatalf("failed upload after send should not raise a toast, got %d notices", notices)
	}
	hub.RetryAttachment(key)
	waitFor(t, func() bool {
		return len(hub.Attachments) == 1 && hub.Attachments[0].Error == "" && hub.Attachments[0].ID == "att-2"
	})
	if hub.Draft != "send it" || hub.AttachmentBatch != batch {
		t.Fatal("retry after restore should keep the draft and batch")
	}
}
