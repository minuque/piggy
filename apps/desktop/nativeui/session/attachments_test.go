package session

import (
	"context"
	"slices"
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
