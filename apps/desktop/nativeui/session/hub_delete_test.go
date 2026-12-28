package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type stubDeleteClient struct {
	gateway.GatewayClient
	deleted  chan error
	attached chan struct{}
}

func (c *stubDeleteClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubDeleteClient) OnDisconnect(func(error)) {}

func (c *stubDeleteClient) DetachSession(context.Context, string) error {
	return nil
}

func (c *stubDeleteClient) DeleteSessions(_ context.Context, ids []string, _ bool) (*gateway.DeleteSessionsResponse, error) {
	if err := <-c.deleted; err != nil {
		return nil, err
	}
	return &gateway.DeleteSessionsResponse{Deleted: ids[1:], Failed: []gateway.SessionFailure{{ID: ids[0], Message: "busy"}}}, nil
}

func (c *stubDeleteClient) AttachSession(_ context.Context, id, _ string) (*gateway.SessionSnapshot, error) {
	close(c.attached)
	return &gateway.SessionSnapshot{ID: id, Attached: true}, nil
}

func TestDeleteFailureReattachesSession(t *testing.T) {
	client := &stubDeleteClient{deleted: make(chan error, 1), attached: make(chan struct{})}
	client.deleted <- errors.New("session busy")
	ui := make(chan func(), 8)
	h := NewHub(client, "", HubHooks{RunUI: func(fn func()) { ui <- fn }})
	h.Sessions = []gateway.SessionMetadata{{ID: "s1"}}
	b := h.Bucket("s1")
	b.Attached = true
	b.HistoryReady = true

	h.DeleteSessions([]string{"s1"}, false, nil)
	if b.Attached {
		t.Fatal("delete should detach before asking the gateway")
	}

	select {
	case <-client.attached:
	case <-time.After(2 * time.Second):
		t.Fatal("delete failure must reattach the session")
	}
	deadline := time.After(2 * time.Second)
	for !b.Attached {
		select {
		case fn := <-ui:
			fn()
		case <-deadline:
			t.Fatal("attach state must be restored after delete failure")
		}
	}
}

func TestDeleteReportsWhyFilesBlockedIt(t *testing.T) {
	client := &stubDeleteClient{deleted: make(chan error, 1)}
	client.deleted <- &gateway.HTTPError{Status: 409, Body: `{"code":"SESSION_FILES","error":"3 files"}`}
	ui := make(chan func(), 8)
	h := NewHub(client, "", HubHooks{RunUI: func(fn func()) { ui <- fn }})
	h.Sessions = []gateway.SessionMetadata{{ID: "s1"}}
	out := DeleteOutcome{}
	h.DeleteSessions([]string{"s1"}, false, func(o DeleteOutcome) { out = o })
	(<-ui)()
	if !out.FilesRefused || len(h.Sessions) != 1 {
		t.Fatalf("outcome = %+v sessions = %d, a folder with files must ask before anything is deleted", out, len(h.Sessions))
	}
}

func TestPartialDeleteKeepsFailedSession(t *testing.T) {
	client := &stubDeleteClient{deleted: make(chan error, 1)}
	client.deleted <- nil
	ui := make(chan func(), 8)
	h := NewHub(client, "", HubHooks{RunUI: func(fn func()) { ui <- fn }})
	h.Sessions = []gateway.SessionMetadata{{ID: "s1"}, {ID: "s2"}}
	out := DeleteOutcome{}
	h.DeleteSessions([]string{"s1", "s2"}, false, func(o DeleteOutcome) { out = o })
	(<-ui)()
	if out.Failed != 1 || out.Reason != "busy" || len(h.Sessions) != 1 || h.Sessions[0].ID != "s1" {
		t.Fatalf("outcome = %+v sessions = %+v, only confirmed deletions may leave the list", out, h.Sessions)
	}
}
