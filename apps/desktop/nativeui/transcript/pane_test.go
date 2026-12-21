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

func TestKeepAlivePanePreservesScrollAndIdentity(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	itemsA := stickTranscriptItems(60)
	itemsB := stickTranscriptItems(60)
	for i := range itemsA {
		itemsA[i].ID = fmt.Sprintf("a-%d", i)
		itemsA[i].Content[0].Text = fmt.Sprintf("会话A消息 #%d", i)
		itemsB[i].ID = fmt.Sprintf("b-%d", i)
		itemsB[i].Content[0].Text = fmt.Sprintf("会话B消息 #%d", i)
	}
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "sA", Phase: "idle", Attached: true, Revision: 1, Transcript: itemsA})
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "sB", Phase: "idle", Attached: true, Revision: 1, Transcript: itemsB})

	st := NewState(hub, nil)
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 100 })
	}, 900, 600)
	defer tt.Close()

	hub.ActiveSessionID = "sA"
	st.ActivateSession(hub, "sA")
	hub.SyncActiveFromBucket()
	st.SyncRows(hub)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	paneA := st.ActivePane()
	listA := paneA.listEl
	paneA.listEl.ScrollTo(18, style.Start)
	tt.Frame()
	paneA.listEl.ScrollBy(17)
	tt.Frame()
	wantFirst, wantLast := paneA.listEl.Visible()
	wantRect, ok := tt.Find(fmt.Sprintf("会话A消息 #%d", wantFirst))
	if !ok || paneA.listEl.AtEnd() {
		t.Fatalf("setup: expected scrolled middle in sA, first=%d ok=%v atEnd=%v", wantFirst, ok, paneA.listEl.AtEnd())
	}

	hub.ActiveSessionID = "sB"
	st.ActivateSession(hub, "sB")
	hub.SyncActiveFromBucket()
	st.SyncRows(hub)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		t.Fatalf("expected sB to start at end")
	}

	hub.ActiveSessionID = "sA"
	st.ActivateSession(hub, "sA")
	hub.SyncActiveFromBucket()
	st.SyncRows(hub)
	tt.Frame()

	if st.ActivePane() != paneA || st.ActivePane().listEl != listA {
		t.Fatal("warm switch destroyed and rebuilt sA pane/list")
	}
	gotFirst, gotLast := paneA.listEl.Visible()
	gotRect, ok := tt.Find(fmt.Sprintf("会话A消息 #%d", wantFirst))
	if !ok || gotFirst != wantFirst || gotLast != wantLast || gotRect.Y != wantRect.Y {
		t.Fatalf("scroll position lost across switch: want [%d,%d) y=%v, got [%d,%d) y=%v ok=%v",
			wantFirst, wantLast, wantRect.Y, gotFirst, gotLast, gotRect.Y, ok)
	}
	if paneA.listEl.AtEnd() {
		t.Fatal("sA unexpectedly jumped to end on return")
	}
}

func TestPanePoolTrimsIdleLRU(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	st := NewState(hub, nil)
	for i := range 9 {
		id := fmt.Sprintf("s-%d", i)
		hub.ActiveSessionID = id
		st.ActivateSession(hub, id)
	}
	if got := len(st.panes); got != maxKeepAlivePanes+1 {
		t.Fatalf("expected active + %d idle panes, got %d", maxKeepAlivePanes, got)
	}
	if _, ok := st.panes["s-0"]; ok {
		t.Fatal("expected oldest idle pane s-0 to be evicted")
	}
	if _, ok := st.panes["s-8"]; !ok {
		t.Fatal("expected active pane s-8 to remain")
	}
}
