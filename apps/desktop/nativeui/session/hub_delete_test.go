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

func (c *stubDeleteClient) DeleteSession(context.Context, string) error {
	return <-c.deleted
}

func (c *stubDeleteClient) AttachSession(_ context.Context, id string, _ bool, _ string) (*gateway.SessionSnapshot, error) {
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

	h.DeleteSession("s1", nil)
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
