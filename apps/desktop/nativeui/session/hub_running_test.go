package session

import (
	"context"
	"errors"
	"slices"
	"sync"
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

func TestRunsLostWithTheGatewayAreReportedAsInterrupted(t *testing.T) {
	var events []string
	h := NewHub(nil, "", HubHooks{
		OnSessionEvent: func(kind, id, _, _ string) { events = append(events, kind+":"+id) },
	})
	sessions := []gateway.SessionMetadata{{ID: "s1"}, {ID: "s2"}}
	h.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions, RunningSessions: map[string]int64{"s1": 100}})
	h.MarkRunsLost()
	h.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions, RunningSessions: map[string]int64{"s2": 200}})
	h.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions})
	if !slices.Equal(events, []string{"error:s1", "complete:s2"}) || h.SessionState("s1") != "error" {
		t.Fatalf("events=%v state=%q", events, h.SessionState("s1"))
	}
}

func TestLostConnectionIsHandedToTheReconnectHook(t *testing.T) {
	var calls []bool
	h := NewHub(nil, "", HubHooks{Reconnect: func(manual bool) { calls = append(calls, manual) }})
	h.Connected = true
	h.resetConnection(errors.New("EOF"))
	if h.Connected || !h.Connecting || h.ConnError != "" {
		t.Fatalf("connected=%v connecting=%v error=%q", h.Connected, h.Connecting, h.ConnError)
	}
	h.Reconnect()
	h.ShowConnectionLost("gone")
	h.Reconnect()
	if !slices.Equal(calls, []bool{false, true}) {
		t.Fatalf("reconnect calls = %v", calls)
	}
}

type attachClient struct {
	gateway.GatewayClient
	attached chan string
}

func (c *attachClient) OnEvent(func(gateway.ServerEvent)) {}
func (c *attachClient) OnDisconnect(func(error))          {}
func (c *attachClient) WorkspaceCommands(context.Context, string, string) (*gateway.WorkspaceCommandsResponse, error) {
	return nil, nil
}
func (c *attachClient) TranscriptPage(context.Context, string, string, string) (*gateway.TranscriptPageResponse, error) {
	return &gateway.TranscriptPageResponse{}, nil
}
func (c *attachClient) AttachSession(_ context.Context, id, _ string) (*gateway.SessionSnapshot, error) {
	c.attached <- id
	return &gateway.SessionSnapshot{ID: id, Phase: "turn", Attached: true}, nil
}

func TestReconnectAttachesRunningSessionsNeverOpened(t *testing.T) {
	client := &attachClient{attached: make(chan string, 1)}
	var mu sync.Mutex
	h := NewHub(client, "", HubHooks{RunUI: func(fn func()) {
		mu.Lock()
		defer mu.Unlock()
		fn()
	}})
	h.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:        []gateway.SessionMetadata{{ID: "s1"}, {ID: "s2"}},
		RunningSessions: map[string]int64{"s2": 100},
	})
	mu.Lock()
	h.ReattachSessionsAfterConnect()
	mu.Unlock()
	if id := <-client.attached; id != "s2" {
		t.Fatalf("attached %q", id)
	}
}

func TestReconnectDropsItemsThatWereStillRunning(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	h.ActiveSessionID = "s1"
	h.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: []gateway.TranscriptItem{{ID: "u1", Role: "user"}}})
	running := gateway.SessionSnapshot{ID: "s1", Phase: "shell", Revision: 7, Transcript: []gateway.TranscriptItem{{ID: "shell:1", Role: "shell", Status: "running"}}}
	h.ApplySessionSnapshot(running)
	running.Revision++
	h.ApplySessionSnapshot(running)
	h.resetConnection(nil)
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle", Revision: 1})
	if len(h.TranscriptItems) != 1 || h.TranscriptItems[0].ID != "u1" || h.CurrentPhase() != "idle" {
		t.Fatalf("items=%+v phase=%q", h.TranscriptItems, h.CurrentPhase())
	}
}
