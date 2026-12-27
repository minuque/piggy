package nativeui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestWorkbenchStartLeavesNoSessionSelected(t *testing.T) {
	stub := &promptCaptureClient{snapshot: &gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s-pinned", SessionName: "置顶会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200},
			{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 100},
		},
	}}
	wb := NewWorkbench(WorkbenchOptions{Client: stub})
	tt := ui.NewTester(wb.View, 1100, 720)
	wb.Start()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if wb.hub.Connected && len(wb.hub.Sessions) == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	tt.Frame()
	if !wb.hub.Connected || len(wb.hub.Sessions) != 2 {
		t.Fatalf("expected connected workbench with 2 sessions, connected=%v sessions=%d", wb.hub.Connected, len(wb.hub.Sessions))
	}
	if wb.hub.ActiveSessionID != "" {
		t.Fatalf("start must leave the empty session page, active=%q", wb.hub.ActiveSessionID)
	}
}

func TestWorkbenchBusyPhasesShowStopButton(t *testing.T) {
	for _, phase := range []string{"turn", "retry", "compaction", "idle"} {
		t.Run(phase, func(t *testing.T) {
			stub := &promptCaptureClient{}
			wb := NewWorkbench(WorkbenchOptions{})
			wb.hub.Connected = true
			wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
				ServerID:        "srv-1",
				ProtocolVersion: gateway.ProtocolVersion,
				Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
			})
			wb.hub.ActiveSessionID = "s1"
			var activity *gateway.SessionActivity
			switch phase {
			case "retry":
				activity = &gateway.SessionActivity{Kind: "retry", Attempt: 1, MaxAttempts: 10, ErrorMessage: "429 rate limited"}
			case "compaction":
				activity = &gateway.SessionActivity{Kind: "compaction", Reason: "manual"}
			}
			wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
				ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: phase, Activity: activity,
				Attached: true, Revision: 1,
			})
			wb.hub.Client = stub

			busy := phase != "idle"
			if got := wb.composer.StreamingSig.Peek(); got != busy {
				t.Fatalf("phase %s: composer running=%v, want %v", phase, got, busy)
			}
			tt := ui.NewTester(wb.View, 1100, 720)
			if busy {
				if _, ok := tt.Find("停止"); !ok {
					t.Fatalf("phase %s: expected stop button", phase)
				}
				if err := tt.Click("停止"); err != nil {
					t.Fatalf("phase %s: click stop: %v", phase, err)
				}
				deadline := time.Now().Add(2 * time.Second)
				for time.Now().Before(deadline) {
					stub.mu.Lock()
					done := stub.aborts == 1
					stub.mu.Unlock()
					if done {
						return
					}
					time.Sleep(10 * time.Millisecond)
				}
				stub.mu.Lock()
				defer stub.mu.Unlock()
				t.Fatalf("phase %s: expected one abort call, got %d", phase, stub.aborts)
			}
			if send, ok := tt.AccessNamed("发送"); !ok || !send.Disabled {
				t.Fatalf("phase %s: send button must show disabled while empty", phase)
			}
			if _, ok := tt.Find("停止"); ok {
				t.Fatalf("phase %s: unexpected stop button", phase)
			}
			if err := tt.Focus("消息输入框"); err != nil {
				t.Fatalf("phase %s: focus composer: %v", phase, err)
			}
			tt.Type("你好")
			tt.Frame()
			if send, ok := tt.AccessNamed("发送"); !ok || send.Disabled {
				t.Fatalf("phase %s: expected send button enabled once input has text", phase)
			}
		})
	}
}

func TestCloseConfirmOffersCancelInterruptAndBackground(t *testing.T) {
	var calls []string
	wb := NewWorkbench(WorkbenchOptions{
		ForceClose:     func() { calls = append(calls, "background") },
		InterruptClose: func() { calls = append(calls, "interrupt") },
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	for _, step := range []struct{ button, want string }{
		{"取消", ""},
		{locales.QuitInterrupt(), "interrupt"},
		{locales.QuitBackground(), "background"},
	} {
		calls = nil
		wb.RequestCloseConfirm()
		tt.Frame()
		if err := tt.Click(step.button); err != nil {
			t.Fatalf("click %s: %v", step.button, err)
		}
		tt.Frame()
		if got := strings.Join(calls, ","); wb.closeConfirmOpen.Peek() || got != step.want {
			t.Fatalf("%s: open=%v calls=%q want %q", step.button, wb.closeConfirmOpen.Peek(), got, step.want)
		}
	}
}

func TestGatewayOutdatedDialogStaysUntilGatewayIsReplaced(t *testing.T) {
	stopped := make(chan struct{})
	quits := 0
	wb := NewWorkbench(WorkbenchOptions{
		ForceClose:  func() { quits++ },
		StopGateway: func() { close(stopped) },
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	wb.SetGatewayOutdated(true)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.Find(locales.GatewayOutdatedTitle()); !ok || quits != 0 {
		t.Fatalf("escape dismissed the dialog, quits=%d", quits)
	}
	if err := tt.Click(locales.GatewayOutdatedInterrupt()); err != nil {
		t.Fatal(err)
	}
	<-stopped
	wb.SetGatewayOutdated(false)
	tt.Frame()
	if wb.outdatedOpen.Peek() {
		t.Fatal("dialog must close once the gateway is replaced")
	}
}

func TestCloseConfirmFocusesCancelAndEscapeKeepsTheWindow(t *testing.T) {
	forced := 0
	wb := NewWorkbench(WorkbenchOptions{
		ForceClose: func() { forced++ },
	})
	tt := ui.NewTester(wb.View, 1100, 720)

	wb.RequestCloseConfirm()
	tt.Frame()
	tt.Frame()
	if !wb.closeConfirmOpen.Peek() {
		t.Fatalf("close confirmation did not open")
	}
	if !tt.Focused("取消") {
		t.Fatalf("cancel must hold focus when the confirmation opens")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if wb.closeConfirmOpen.Peek() || forced != 0 {
		t.Fatalf("escape must dismiss without closing, open=%v forced=%d", wb.closeConfirmOpen.Peek(), forced)
	}
}

func TestDockNoticeSources(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	shown := func() (keys []string, busy map[string]bool) {
		busy = map[string]bool{}
		for _, src := range wb.dockNoticeSources() {
			if n, ok := src(); ok {
				keys = append(keys, n.ActionKey)
				busy[n.ActionKey] = n.ActionBusy
				if n.OnAction == nil {
					t.Fatalf("%s offers no action", n.ActionKey)
				}
			}
		}
		return keys, busy
	}
	want := func(step string, keys ...string) {
		t.Helper()
		if got, _ := shown(); !slices.Equal(got, keys) {
			t.Fatalf("%s: notices %v, want %v", step, got, keys)
		}
	}
	want("idle")

	wb.hub.ActiveSessionID = "s1"
	bucket := session.NewBucket("s1")
	bucket.ExternalTurn = true
	wb.hub.Buckets = map[string]*session.Bucket{"s1": bucket}
	wb.board.SyncHub(wb.hub)
	wb.connError.Set("连接已断开")
	wb.board.Outdated.Set(board.Outdated{Show: true})
	want("all", "banner-retry", "external-fork", "ext-reload")

	wb.board.Outdated.Set(board.Outdated{Show: true, Busy: true})
	if _, busy := shown(); !busy["ext-reload"] {
		t.Fatal("reload must be disabled while streaming")
	}

	wb.connError.Set("")
	bucket.ExternalTurn = false
	wb.board.SyncHub(wb.hub)
	wb.board.Outdated.Set(board.Outdated{})
	want("cleared")
}

func TestAttentionBarOnlyShownInDispatcher(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Dispatcher = &gateway.SessionMetadata{ID: "s-disp", Dispatcher: true}
	wb.board.Attention.Rows.Set([]session.AttentionRow{
		{SessionID: "t1", Title: "任务一", Group: session.AttentionWaiting},
	})

	wb.activeSessionID.Set("s-normal")
	if wb.attentionShown() {
		t.Fatal("attention bar must stay hidden in normal sessions")
	}
	wb.activeSessionID.Set("s-disp")
	if !wb.attentionShown() {
		t.Fatal("attention bar must show in the dispatcher session")
	}
	wb.daily.Open.Set(true)
	if wb.attentionShown() {
		t.Fatal("attention bar must stay hidden while daily notes are open")
	}
}
