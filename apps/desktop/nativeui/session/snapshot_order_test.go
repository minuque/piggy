package session

import (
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
