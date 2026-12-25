package session

import (
	"context"
	"slices"
	"sync"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type editCall struct {
	queueID string
	message string
	keep    []string
	batch   string
}

type stubEditClient struct {
	gateway.GatewayClient
	mu    sync.Mutex
	calls []editCall
	err   error
}

func (c *stubEditClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubEditClient) OnDisconnect(func(error)) {}

func (c *stubEditClient) Close() error { return nil }

func (c *stubEditClient) EditQueued(_ context.Context, _, queueID, message string, keep []string, batch string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, editCall{queueID: queueID, message: message, keep: slices.Clone(keep), batch: batch})
	return nil, c.err
}

func (c *stubEditClient) Calls() []editCall {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.calls)
}

func editHub(t *testing.T, client gateway.GatewayClient) (*Hub, *Bucket) {
	t.Helper()
	hub := NewHub(client, "", HubHooks{RunUI: func(fn func()) { fn() }})
	hub.ActiveSessionID = "s1"
	b := hub.Bucket("s1")
	b.Transcript = NewTranscriptState(gateway.SessionSnapshot{
		ID:    "s1",
		Phase: "turn",
		Queue: []gateway.QueuedMessage{
			{ID: "q1", Kind: "follow_up", Text: "first", Attachments: []gateway.QueuedAttachment{{ID: "img-1", Name: "a.png", MimeType: "image/png", Size: 3}}},
			{ID: "q2", Kind: "follow_up", Text: "second"},
		},
	})
	hub.Transcript = b.Transcript
	hub.Draft = "my draft"
	hub.Pasted = []string{"pasted block"}
	hub.SaveActiveToBucket()
	return hub, b
}

func queueUI(hub *Hub) func() {
	ui := make(chan func(), 8)
	hub.Hooks.RunUI = func(fn func()) { ui <- fn }
	return func() {
		for hub.EditingQueue() {
			(<-ui)()
		}
	}
}

func TestQueueEditParksDraftAndCancelRestoresIt(t *testing.T) {
	hub, _ := editHub(t, &stubEditClient{})

	hub.BeginQueueEdit("q1")
	if hub.EditingQueueID() != "q1" || hub.Draft != "first" || len(hub.Pasted) != 0 {
		t.Fatalf("edit should load the queued message, got draft=%q pasted=%v", hub.Draft, hub.Pasted)
	}
	if len(hub.Attachments) != 1 || !hub.Attachments[0].Queued || hub.Attachments[0].ID != "img-1" {
		t.Fatalf("edit should load the queued attachments, got %+v", hub.Attachments)
	}
	if snap := hub.composerSnapshot(); snap.Drafts["s1"].Draft != "first" || snap.Drafts["s1"].Parked == nil || snap.Drafts["s1"].Parked.Draft != "my draft" {
		t.Fatalf("persistence should keep the edit buffer and the parked draft, got %+v", snap.Drafts["s1"])
	}
	if hub.StashActiveDraft() {
		t.Fatal("stash should be disabled while editing")
	}

	hub.Draft = "changed"
	if !hub.CancelQueueEdit() {
		t.Fatal("cancel should end the edit")
	}
	if hub.EditingQueue() || hub.Draft != "my draft" || !slices.Equal(hub.Pasted, []string{"pasted block"}) {
		t.Fatalf("cancel should restore the parked draft, got draft=%q pasted=%v", hub.Draft, hub.Pasted)
	}
}

func TestQueueEditSaveReplacesInPlace(t *testing.T) {
	client := &stubEditClient{}
	hub, _ := editHub(t, client)
	settle := queueUI(hub)

	hub.BeginQueueEdit("q1")
	hub.RemoveAttachments(hub.Attachments[0].Key)
	hub.SubmitTextWithMode("first, revised", false)
	settle()

	calls := client.Calls()
	if len(calls) != 1 || calls[0].queueID != "q1" || calls[0].message != "first, revised" || len(calls[0].keep) != 0 || calls[0].batch != "" {
		t.Fatalf("save should replace the queued message, got %+v", calls)
	}
	if hub.Draft != "my draft" {
		t.Fatalf("save should bring the parked draft back, got %q", hub.Draft)
	}
}

func TestQueueEditKeepsAttachmentsOnSave(t *testing.T) {
	client := &stubEditClient{}
	hub, _ := editHub(t, client)
	settle := queueUI(hub)

	hub.BeginQueueEdit("q1")
	hub.SubmitTextWithMode("first", false)
	settle()
	if calls := client.Calls(); len(calls) != 1 || !slices.Equal(calls[0].keep, []string{"img-1"}) {
		t.Fatalf("unremoved attachments should be kept, got %+v", calls)
	}
}

func TestQueueEditLeavesQueue(t *testing.T) {
	cases := []struct {
		name   string
		parked string
		edit   string
		want   string
	}{
		{name: "unchanged edit closes", parked: "my draft", edit: "first", want: "my draft"},
		{name: "changed edit moves into an empty draft", parked: "", edit: "first, revised", want: "first, revised"},
		{name: "changed edit is dropped over other work", parked: "my draft", edit: "first, revised", want: "my draft"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hub, b := editHub(t, &stubEditClient{})
			hub.Draft = tc.parked
			hub.Pasted = nil
			hub.SaveActiveToBucket()

			hub.BeginQueueEdit("q1")
			hub.Draft = tc.edit
			hub.settleQueueEdit(b, []gateway.QueuedMessage{{ID: "q2", Kind: "follow_up", Text: "second"}})
			if hub.EditingQueue() {
				t.Fatal("edit should end when its message leaves the queue")
			}
			if hub.Draft != tc.want {
				t.Fatalf("draft = %q, want %q", hub.Draft, tc.want)
			}
			if slices.ContainsFunc(hub.Attachments, func(a StagedAttachment) bool { return a.Queued }) {
				t.Fatal("attachments of a delivered message should not stay in the draft")
			}
		})
	}
}
