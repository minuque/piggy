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

type disconnectClient struct {
	*stubCreateClient
	onDisconnect func(error)
}

func (c *disconnectClient) OnDisconnect(fn func(error)) { c.onDisconnect = fn }

func TestStaleSessionSnapshotIsDroppedWhole(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	h.ActiveSessionID = "s1"
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 5})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle", Revision: 3, UnfinishedTurn: true})

	b := h.PeekBucket("s1")
	if h.CurrentPhase() != "turn" || !b.LiveRunning || b.ExternalTurn {
		t.Fatalf("stale snapshot leaked: phase=%q live=%v external=%v", h.CurrentPhase(), b.LiveRunning, b.ExternalTurn)
	}
}

func TestDisconnectForgetsSnapshotRevision(t *testing.T) {
	client := &disconnectClient{stubCreateClient: &stubCreateClient{}}
	h := NewHub(client, "", HubHooks{RunUI: func(fn func()) { fn() }})
	h.ActiveSessionID = "s1"
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle", Revision: 900})

	client.onDisconnect(errors.New("gateway restarted"))
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 2})

	if h.CurrentPhase() != "turn" || !h.PeekBucket("s1").LiveRunning {
		t.Fatalf("snapshot from the new gateway was dropped: phase=%q", h.CurrentPhase())
	}
}

func TestReconnectReattachesRunningBackgroundSessions(t *testing.T) {
	var mu sync.Mutex
	stub := &stubCreateClient{}
	h := NewHub(stub, "", HubHooks{RunUI: func(fn func()) {
		mu.Lock()
		defer mu.Unlock()
		fn()
	}})
	mu.Lock()
	h.ActiveSessionID = "active"
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "active", Phase: "idle", Revision: 1})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "running", Phase: "turn", Revision: 1})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "idle", Phase: "idle", Revision: 1})
	h.ReattachSessionsAfterConnect()
	mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for {
		stub.mu.Lock()
		attached := slices.Clone(stub.attached)
		stub.mu.Unlock()
		slices.Sort(attached)
		mu.Lock()
		running := h.PeekBucket("running").LiveRunning
		mu.Unlock()
		if slices.Equal(attached, []string{"active", "running"}) && !running {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("reattached %v (running=%v), want active and running reattached and settled", attached, running)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type slowPageClient struct {
	*stubCreateClient
	release chan struct{}
}

func (c *slowPageClient) TranscriptPage(context.Context, string, string, string) (*gateway.TranscriptPageResponse, error) {
	<-c.release
	return &gateway.TranscriptPageResponse{Items: []gateway.TranscriptItem{{ID: "u1", Role: "user"}}}, nil
}

func itemIDs(items []gateway.TranscriptItem) []string {
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	return ids
}

func TestHistoryBaselineKeepsLaterProgressAndDropsLateHTTPPage(t *testing.T) {
	client := &slowPageClient{stubCreateClient: &stubCreateClient{}, release: make(chan struct{})}
	ui := make(chan func(), 8)
	h := NewHub(client, "", HubHooks{RunUI: func(fn func()) { ui <- fn }})
	h.LoadSessionHistory("s1", true)

	h.HandleServerEvent(gateway.ServerEvent{Type: "session_history", SessionID: "s1", Page: &gateway.TranscriptPageResponse{
		Items: []gateway.TranscriptItem{{ID: "u1", Role: "user"}, {ID: "a1", Role: "assistant"}},
	}})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 1})
	h.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_finished", Item: &gateway.TranscriptItem{ID: "t1", Role: "tool", ToolCallID: "t1"}})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 2})

	close(client.release)
	(<-ui)()

	if got := itemIDs(h.PeekBucket("s1").Items()); !slices.Equal(got, []string{"u1", "a1", "t1"}) {
		t.Fatalf("items = %v, want baseline plus later progress", got)
	}
}
