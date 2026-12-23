package session

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type droppedSendClient struct {
	gateway.GatewayClient
	mu  sync.Mutex
	ids []string
	err error
}

func (c *droppedSendClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *droppedSendClient) OnDisconnect(func(error)) {}

func (c *droppedSendClient) Prompt(_ context.Context, sessionID, _, _, requestID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ids = append(c.ids, requestID)
	return nil, c.err
}

func TestResendAfterDroppedConnectionKeepsRequestID(t *testing.T) {
	client := &droppedSendClient{err: errors.New("gateway connection closed")}
	var mu sync.Mutex
	hub := NewHub(client, "", HubHooks{RunUI: func(fn func()) {
		mu.Lock()
		defer mu.Unlock()
		fn()
	}})
	mu.Lock()
	hub.ActiveSessionID = "s1"
	hub.Bucket("s1")
	mu.Unlock()

	send := func(text string, count int) string {
		t.Helper()
		mu.Lock()
		hub.Draft = ""
		hub.SubmitText(text)
		mu.Unlock()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			restored := hub.Draft == text
			mu.Unlock()
			client.mu.Lock()
			ids := slices.Clone(client.ids)
			client.mu.Unlock()
			if restored && len(ids) == count {
				return ids[count-1]
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("send %d was not restored to the draft", count)
		return ""
	}

	first := send("hello", 1)
	if first == "" {
		t.Fatal("prompt must carry a request id")
	}
	if again := send("hello", 2); again != first {
		t.Fatalf("resend id = %q, want %q", again, first)
	}
	if changed := send("hello world", 3); changed == first {
		t.Fatal("changed text must get a new request id")
	}
}

func TestContextHandoffRow(t *testing.T) {
	rows := BuildTimelineRows([]gateway.TranscriptItem{{
		ID:    "h1",
		Role:  "system",
		Event: &gateway.SystemEvent{Kind: "context_handoff", TokensBefore: 86200, Summary: "接着写"},
	}}, nil, nil, nil, false, false, false)
	if len(rows) != 1 || rows[0].Role != "event" || rows[0].EventTitle != "上下文交接" ||
		rows[0].EventDetail != "86.2k tokens" || rows[0].EventBody != "接着写" {
		t.Fatalf("handoff row = %+v", rows)
	}
}
