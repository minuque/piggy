package transcript

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func stickTranscriptItems(n int) []gateway.TranscriptItem {
	items := make([]gateway.TranscriptItem, 0, n)
	for i := range n {
		items = append(items, gateway.TranscriptItem{
			ID:        fmt.Sprintf("u-%d", i),
			Role:      "user",
			Timestamp: time.Now().Add(-time.Hour).UnixMilli(),
			Content:   []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("旧消息 #%d", i)}},
		})
	}
	return items
}

func testScrolledUpTranscript(t *testing.T, snap gateway.SessionSnapshot) (*session.Hub, *State, *ui.Tester) {
	t.Helper()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.ApplySessionSnapshot(snap)
	st := NewState(nil, nil)
	st.SyncRows(hub)
	tt := ui.NewTester(func() {
		View(theme.NewThemeState(), st, hub, func() float32 { return 100 })
	}, 1100, 800)
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	st.ActivePane().listEl.ScrollTo(0, style.Start)
	tt.Frame()
	tt.Frame()
	return hub, st, tt
}

type autoOlderClient struct {
	gateway.GatewayClient
	calls chan string
}

func (c *autoOlderClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *autoOlderClient) OnDisconnect(func(error)) {}

func (c *autoOlderClient) TranscriptBefore(_ context.Context, _, before string) (*gateway.TranscriptPageResponse, error) {
	select {
	case c.calls <- before:
	default:
	}
	return &gateway.TranscriptPageResponse{
		Prepend: []gateway.TranscriptItem{{ID: "u-older", Role: "user", Timestamp: 1}},
		Start:   99,
		HasMore: false,
	}, nil
}

func topOfOlderTranscript(t *testing.T) (*session.Hub, *State, *ui.Tester, chan func(), chan string) {
	t.Helper()
	client := &autoOlderClient{calls: make(chan string, 4)}
	uiCh := make(chan func(), 16)
	hub := session.NewHub(client, "", session.HubHooks{RunUI: func(fn func()) { uiCh <- fn }})
	hub.ActiveSessionID = "s1"
	hub.ApplySessionHistory("s1", gateway.TranscriptPageResponse{
		Items: stickTranscriptItems(60), Start: 100, HasMore: true,
	})
	st := NewState(hub, nil)
	st.SyncRows(hub)
	tt := ui.NewTester(func() {
		View(theme.NewThemeState(), st, hub, func() float32 { return 100 })
	}, 1100, 800)
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	st.ActivePane().listEl.ScrollTo(0, style.Start)
	tt.Frame()
	tt.Frame()
	return hub, st, tt, uiCh, client.calls
}

func TestLoadOlderTriggersAfterTopDwell(t *testing.T) {
	_, _, tt, uiCh, calls := topOfOlderTranscript(t)
	defer tt.Close()

	select {
	case before := <-calls:
		t.Fatalf("loaded older page immediately: %q", before)
	case <-time.After(80 * time.Millisecond):
	}
	deadline := time.After(time.Second)
	for {
		select {
		case fn := <-uiCh:
			fn()
		case before := <-calls:
			if before != "100:u-0" {
				t.Fatalf("older anchor=%q, want 100:u-0", before)
			}
			return
		case <-deadline:
			t.Fatal("expected auto load older after 200ms at top")
		}
	}
}

func TestLeavingTopCancelsLoadOlder(t *testing.T) {
	_, st, tt, _, calls := topOfOlderTranscript(t)
	defer tt.Close()

	st.ActivePane().listEl.ScrollTo(0, style.End)
	tt.Frame()
	select {
	case before := <-calls:
		t.Fatalf("loaded older page after leaving top: %q", before)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestQueuedMessageEntrySticksToEnd(t *testing.T) {
	items := stickTranscriptItems(60)
	hub, st, tt := testScrolledUpTranscript(t, gateway.SessionSnapshot{
		ID: "s1", Phase: "turn", Attached: true, Transcript: items,
	})
	defer tt.Close()
	if st.ActivePane().listEl.AtEnd() {
		t.Fatal("setup: expected scrolled up")
	}

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Phase: "turn", Attached: true, Transcript: items,
		Queue: []gateway.QueuedMessage{{ID: "q1", Text: "排队消息"}},
	})
	st.SyncRows(hub)
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		first, last := st.ActivePane().listEl.Visible()
		t.Fatalf("queued row entry should stick to end, visible=[%d,%d)", first, last)
	}
}

func TestQueuedMessageBecomingUserRowSticksToEnd(t *testing.T) {
	items := stickTranscriptItems(60)
	queued := gateway.SessionSnapshot{
		ID: "s1", Phase: "turn", Attached: true, Transcript: items,
		Queue: []gateway.QueuedMessage{{ID: "q1", Text: "排队消息"}},
	}
	hub, st, tt := testScrolledUpTranscript(t, queued)
	defer tt.Close()

	next := append(items, gateway.TranscriptItem{
		ID:        "u-queued",
		Role:      "user",
		Timestamp: time.Now().UnixMilli(),
		Content:   []gateway.ContentPart{{Type: "text", Text: "排队消息"}},
	})
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Phase: "turn", Attached: true, Transcript: next,
	})
	st.SyncRows(hub)
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		first, last := st.ActivePane().listEl.Visible()
		t.Fatalf("sent user row should stick to end, visible=[%d,%d)", first, last)
	}
}

func TestNewUserRowAtEndStaysPinned(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	items := stickTranscriptItems(60)
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Phase: "idle", Attached: true, Revision: 1, Transcript: items,
	})
	st := NewState(nil, nil)
	st.SyncRows(hub)
	tt := ui.NewTester(func() {
		View(theme.NewThemeState(), st, nil, func() float32 { return 100 })
	}, 1100, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		t.Fatal("setup: expected at end")
	}

	next := append(items, gateway.TranscriptItem{
		ID: "u-sent", Role: "user", Timestamp: time.Now().UnixMilli(),
		Content: []gateway.ContentPart{{Type: "text", Text: "刚发送"}},
	})
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Phase: "idle", Attached: true, Revision: 2, Transcript: next,
	})
	st.SyncRows(hub)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		first, last := st.ActivePane().listEl.Visible()
		t.Fatalf("new user row at end must stay pinned, visible=[%d,%d)", first, last)
	}
}
