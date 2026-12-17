package session

import (
	"context"
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type olderPageClient struct {
	*stubCreateClient
	before []string
}

func (c *olderPageClient) TranscriptBefore(_ context.Context, _, before string) (*gateway.TranscriptPageResponse, error) {
	c.before = append(c.before, before)
	return &gateway.TranscriptPageResponse{
		Prepend: []gateway.TranscriptItem{{ID: "u0", Role: "user"}, {ID: "a0", Role: "assistant"}},
		Start:   0,
	}, nil
}

func TestLoadOlderHistoryPrependsAndKeepsLiveTail(t *testing.T) {
	client := &olderPageClient{stubCreateClient: &stubCreateClient{}}
	ui := make(chan func(), 8)
	h := NewHub(client, "", HubHooks{RunUI: func(fn func()) { ui <- fn }})

	h.HandleServerEvent(gateway.ServerEvent{Type: "session_history", SessionID: "s1", Page: &gateway.TranscriptPageResponse{
		Items:   []gateway.TranscriptItem{{ID: "u1", Role: "user"}, {ID: "a1", Role: "assistant"}},
		Start:   2,
		HasMore: true,
	}})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 1})
	h.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_finished", Item: &gateway.TranscriptItem{ID: "t1", Role: "tool", ToolCallID: "t1"}})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 2})

	b := h.PeekBucket("s1")
	if got := b.historyAnchor(); got != "4:a1" {
		t.Fatalf("anchor = %q, want the absolute end 4:a1", got)
	}

	h.LoadOlderHistory("s1")
	h.LoadOlderHistory("s1")
	(<-ui)()

	if !slices.Equal(client.before, []string{"2:u1"}) {
		t.Fatalf("before requests = %v, want one request for 2:u1", client.before)
	}
	if got := itemIDs(b.Items()); !slices.Equal(got, []string{"u0", "a0", "u1", "a1", "t1"}) {
		t.Fatalf("items = %v, want older page before the window and the live tail kept", got)
	}
	if b.HasMore || b.HistoryStart != 0 || b.LoadingOlder || b.historyAnchor() != "4:a1" {
		t.Fatalf("after the first page: hasMore=%v start=%d loading=%v anchor=%q", b.HasMore, b.HistoryStart, b.LoadingOlder, b.historyAnchor())
	}
}

func TestAppendPageKeepsOlderHistoryState(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	h.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: []gateway.TranscriptItem{{ID: "u1", Role: "user"}}, Start: 5, HasMore: true})
	h.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Append: []gateway.TranscriptItem{{ID: "a1", Role: "assistant"}}})

	b := h.PeekBucket("s1")
	if !b.HasMore || b.HistoryStart != 5 || b.historyAnchor() != "7:a1" {
		t.Fatalf("hasMore=%v start=%d anchor=%q", b.HasMore, b.HistoryStart, b.historyAnchor())
	}
}
