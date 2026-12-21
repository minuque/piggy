package transcript

import (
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
	st.listEl.ScrollTo(0, style.Start)
	tt.Frame()
	tt.Frame()
	return hub, st, tt
}

func TestQueuedMessageEntrySticksToEnd(t *testing.T) {
	items := stickTranscriptItems(60)
	hub, st, tt := testScrolledUpTranscript(t, gateway.SessionSnapshot{
		ID: "s1", Phase: "turn", Attached: true, Transcript: items,
	})
	defer tt.Close()
	if st.listEl.AtEnd() {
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
	if !st.listEl.AtEnd() {
		first, last := st.listEl.Visible()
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
	if !st.listEl.AtEnd() {
		first, last := st.listEl.Visible()
		t.Fatalf("sent user row should stick to end, visible=[%d,%d)", first, last)
	}
}
