package nativeui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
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

func TestWindowControlsMatchSidebarButtonSize(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{WindowControls: true})

	tt := ui.NewTester(wb.View, 1100, 720)

	ref, ok := tt.Find("新会话")
	if !ok {
		t.Fatalf("expected sidebar button 新会话")
	}
	if _, found := tt.Find("窗口置顶"); found {
		t.Fatal("window pin button must not be shown")
	}
	if r, _ := tt.Find("最大化"); tt.MaximizeButton() != r {
		t.Fatalf("maximize button region = %+v, want %+v", tt.MaximizeButton(), r)
	}
	for _, label := range []string{"最小化", "最大化", "关闭窗口"} {
		r, found := tt.Find(label)
		if !found {
			t.Fatalf("expected window control %q", label)
		}
		if r.W != ref.W || r.H != ref.H {
			t.Fatalf("window control %q size (%.1fx%.1f) must match sidebar button (%.1fx%.1f)", label, r.W, r.H, ref.W, ref.H)
		}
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

func TestHeaderRenameFlashFromSnapshot(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "旧名字", Cwd: `/repo/piggy`, UpdatedAt: 100},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "旧名字",
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 1,
	})
	wb.syncHeader()
	if wb.header.Flash.Peek() {
		t.Fatal("initial header sync must not flash")
	}

	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "插件生成的新名字",
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 2,
	})
	defer wb.header.StopFlash()
	if !wb.header.Flash.Peek() {
		t.Fatal("snapshot name change from plugin should flash header title")
	}
}

func TestDangerConfirmButtonRedAndCancelFocused(t *testing.T) {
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
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	img0 := tt.Image()
	tr, ok := tt.Find(locales.QuitTitle())
	if !ok {
		t.Fatalf("danger confirm title not found")
	}
	reddest := -1
	for y := tr.Y + 2; y < tr.Y+40; y++ {
		for x := tr.X + 2; x < tr.X+48; x++ {
			c := img0.RGBAAt(int(x), int(y))
			if d := int(c.R) - int(c.G); d > reddest {
				reddest = d
			}
		}
	}
	if reddest < 40 {
		t.Fatalf("danger confirm title must carry a red alert icon on its left, reddest diff=%d title=%+v", reddest, tr)
	}
	img := tt.Image()
	r, ok := tt.Find(locales.QuitInterrupt())
	if !ok {
		t.Fatalf("interrupt button not found")
	}
	if !isDangerRed(img, r.X+6, r.Y+r.H/2) {
		t.Fatalf("destructive button must be filled danger red")
	}
	cr, ok := tt.Find("取消")
	if !ok {
		t.Fatalf("cancel button not found")
	}
	if isDangerRed(img, cr.X+6, cr.Y+cr.H/2) {
		t.Fatalf("cancel button must not be filled danger red")
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if wb.closeConfirmOpen.Peek() || forced != 0 {
		t.Fatalf("escape must dismiss without closing, open=%v forced=%d", wb.closeConfirmOpen.Peek(), forced)
	}
}

func TestDockNoticeSources(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	order := func() []string {
		var keys []string
		for _, src := range wb.dockNoticeSources() {
			if n, ok := src(); ok {
				keys = append(keys, n.ActionKey)
			}
		}
		return keys
	}
	byKey := func() map[string]kit.DockNotice {
		out := map[string]kit.DockNotice{}
		for _, src := range wb.dockNoticeSources() {
			if n, ok := src(); ok {
				out[n.ActionKey] = n
			}
		}
		return out
	}

	if len(wb.dockNoticeSources()) != 3 {
		t.Fatalf("dock notice sources = %d, want retry, external and reload", len(wb.dockNoticeSources()))
	}
	if got := order(); len(got) != 0 {
		t.Fatalf("idle workbench shows dock notices %v", got)
	}

	wb.connError.Set("连接已断开")
	conn, ok := byKey()["banner-retry"]
	if !ok {
		t.Fatal("connection loss has no dock notice")
	}
	if conn.Tone != kit.NoticeDanger || conn.Icon != "circle-alert" {
		t.Fatalf("connection notice tone/icon = %v/%q", conn.Tone, conn.Icon)
	}
	if conn.Message != "连接已断开" || conn.ActionLabel != locales.CommonRetry() {
		t.Fatalf("connection notice text = %q/%q", conn.Message, conn.ActionLabel)
	}
	if conn.ActionBusy || conn.OnAction == nil {
		t.Fatal("connection notice must be enabled and retry on action")
	}
	wb.connError.Set("")
	if got := order(); len(got) != 0 {
		t.Fatalf("reconnected workbench still shows %v", got)
	}

	wb.hub.ActiveSessionID = "s1"
	bucket := session.NewBucket("s1")
	bucket.ExternalTurn = true
	wb.hub.Buckets = map[string]*session.Bucket{"s1": bucket}
	wb.board.SyncHub(wb.hub)
	external, ok := byKey()["external-fork"]
	if !ok {
		t.Fatal("external turn has no dock notice")
	}
	if external.Tone != kit.NoticeInfo || external.Icon != "eye" {
		t.Fatalf("unfinished notice tone/icon = %v/%q", external.Tone, external.Icon)
	}
	if external.Message != locales.ExternalTurnNotice() || external.ActionLabel != locales.ExternalTurnFork() {
		t.Fatalf("unfinished notice text = %q/%q", external.Message, external.ActionLabel)
	}
	if external.ActionBusy || external.OnAction == nil {
		t.Fatal("external notice must offer a fork")
	}

	bucket.ExternalTurn = false
	wb.board.SyncHub(wb.hub)
	if _, ok := byKey()["external-fork"]; ok {
		t.Fatal("finished turn still shows the external notice")
	}

	wb.board.Outdated.Set(board.Outdated{Show: true})
	reload, ok := byKey()["ext-reload"]
	if !ok {
		t.Fatal("outdated extensions have no dock notice")
	}
	if reload.Tone != kit.NoticeWarning || reload.Icon != "rotate-cw" {
		t.Fatalf("outdated notice tone/icon = %v/%q", reload.Tone, reload.Icon)
	}
	if reload.Message != locales.ExtOutdatedNotice() || reload.ActionLabel != locales.ExtReloadNow() {
		t.Fatalf("outdated notice text = %q/%q", reload.Message, reload.ActionLabel)
	}
	if reload.ActionBusy || reload.OnAction == nil {
		t.Fatal("outdated notice must be enabled and reload on action")
	}
	reload.OnAction()

	wb.board.Outdated.Set(board.Outdated{Show: true, Busy: true})
	busy, ok := byKey()["ext-reload"]
	if !ok {
		t.Fatal("busy outdated extensions lost their dock notice")
	}
	if !busy.ActionBusy {
		t.Fatal("outdated notice must disable its action while streaming")
	}
	if busy.Message != locales.ExtOutdatedStreaming() {
		t.Fatalf("busy outdated notice text = %q, want %q", busy.Message, locales.ExtOutdatedStreaming())
	}
	if busy.ActionLabel != locales.ExtReloadNow() {
		t.Fatalf("busy outdated action label = %q", busy.ActionLabel)
	}
	busy.OnAction()

	wb.board.Outdated.Set(board.Outdated{})
	if _, ok := byKey()["ext-reload"]; ok {
		t.Fatal("current extensions still show the reload notice")
	}

	wb.connError.Set("连接已断开")
	bucket.ExternalTurn = true
	wb.board.SyncHub(wb.hub)
	wb.board.Outdated.Set(board.Outdated{Show: true})
	got := order()
	want := []string{"banner-retry", "external-fork", "ext-reload"}
	if len(got) != len(want) {
		t.Fatalf("dock notice order = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("dock notice order = %v, want %v", got, want)
		}
	}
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
