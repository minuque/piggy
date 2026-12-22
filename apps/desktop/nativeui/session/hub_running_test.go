package session

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestGatewayRunningStateCoversSessionsNeverOpened(t *testing.T) {
	var guarded bool
	var events []string
	h := NewHub(nil, "", HubHooks{
		OnCloseGuard:   func(on bool) { guarded = on },
		OnSessionEvent: func(kind, id, _, _ string) { events = append(events, kind+":"+id) },
	})
	sessions := []gateway.SessionMetadata{{ID: "s1"}, {ID: "s2"}}

	h.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions, RunningSessions: map[string]int64{"s1": 100}})
	if !h.IsSessionRunning("s1") || h.RunningSince("s1") != 100 || h.CanDeleteSession("s1") || !guarded {
		t.Fatalf("running session was not taken from the gateway: since=%d guarded=%v", h.RunningSince("s1"), guarded)
	}
	if h.PeekBucket("s1") != nil {
		t.Fatal("running state must not require opening the session")
	}

	h.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "s2", RunningSince: 200})
	h.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "s1"})
	if h.IsSessionRunning("s1") || !guarded || h.SessionState("s1") != "unread" {
		t.Fatalf("s1 state=%q guarded=%v", h.SessionState("s1"), guarded)
	}

	h.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions})
	if h.AnySessionRunning() || guarded || !slices.Equal(events, []string{"complete:s1", "complete:s2"}) {
		t.Fatalf("running=%v guarded=%v events=%v", h.AnySessionRunning(), guarded, events)
	}
}
