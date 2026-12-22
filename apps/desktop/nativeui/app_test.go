package nativeui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type promptCaptureClient struct {
	gateway.GatewayClient
	mu       sync.Mutex
	prompts  []string
	aborts   int
	snapshot *gateway.ServerSnapshot
}

func (c *promptCaptureClient) Prompt(_ context.Context, _, message, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.prompts = append(c.prompts, message)
	c.mu.Unlock()
	return nil, nil
}

func (c *promptCaptureClient) Abort(_ context.Context, _, _ string) (*gateway.SessionSnapshot, *gateway.RestoredDraft, error) {
	c.mu.Lock()
	c.aborts++
	c.mu.Unlock()
	return nil, nil, nil
}

func (c *promptCaptureClient) Connect(_ context.Context) (*gateway.ServerSnapshot, error) {
	if c.snapshot != nil {
		return c.snapshot, nil
	}
	return &gateway.ServerSnapshot{}, nil
}

func (c *promptCaptureClient) SessionCards(_ context.Context) ([]gateway.SessionCard, error) {
	if c.snapshot == nil {
		return nil, nil
	}
	cards := make([]gateway.SessionCard, 0, len(c.snapshot.Sessions))
	for _, s := range c.snapshot.Sessions {
		cards = append(cards, gateway.SessionCard{ID: s.ID})
	}
	return cards, nil
}

func (c *promptCaptureClient) SessionArchives(_ context.Context) (map[string]int64, error) {
	return map[string]int64{}, nil
}

func (c *promptCaptureClient) Preferences(_ context.Context) (*gateway.UserPreferences, bool, error) {
	return nil, false, nil
}

func (c *promptCaptureClient) DoJSON(_ context.Context, _, _ string, _ any, _ any) error {
	return errors.New("stub: no JSON endpoints")
}

func (c *promptCaptureClient) SetHostCapabilities(_ []string) {}

func (c *promptCaptureClient) OnHostRequest(_ func(gateway.HostRequest) gateway.HostResponse) {}

func (c *promptCaptureClient) OnEvent(_ func(gateway.ServerEvent)) {}

func (c *promptCaptureClient) OnDisconnect(_ func(error)) {}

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
	wb.Start()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if wb.hub.Connected && len(wb.hub.Sessions) == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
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
			if _, ok := tt.Find("发送"); !ok {
				t.Fatalf("phase %s: expected send button", phase)
			}
			if _, ok := tt.Find("停止"); ok {
				t.Fatalf("phase %s: unexpected stop button", phase)
			}
		})
	}
}

func TestWorkbenchChineseIMECompositionDoesNotSubmit(t *testing.T) {
	stub := &promptCaptureClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话",
		Cwd:      `G:\AICode\piggy-mygo`,
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Revision: 1,
	})
	wb.hub.Client = stub

	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}

	tt.Compose("zhongwen", 8)
	tt.Key(0, ui.KeyEnter)
	stub.mu.Lock()
	gotDuringIME := len(stub.prompts)
	stub.mu.Unlock()
	if gotDuringIME != 0 {
		t.Fatalf("IME Enter during composition must not submit, got %d prompts", gotDuringIME)
	}

	tt.Compose("", 0)
	tt.Type("中文输入测试")
	tt.Key(0, ui.KeyEnter)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		done := len(stub.prompts) == 1 && stub.prompts[0] == "中文输入测试"
		stub.mu.Unlock()
		if done {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	t.Fatalf("expected committed Chinese prompt to submit, got %v", stub.prompts)
}

func BenchmarkWorkbenchLongSessionFrame(b *testing.B) {
	sessions := make([]gateway.SessionMetadata, 120)
	for i := range sessions {
		sessions[i] = gateway.SessionMetadata{
			ID:          fmt.Sprintf("sess-%d", i),
			SessionName: fmt.Sprintf("会话项目 #%d — 性能优化探讨", i),
			Cwd:         `G:\AICode\piggy-mygo`,
			UpdatedAt:   int64(10000 - i),
		}
	}
	items := make([]gateway.TranscriptItem, 0, 200)
	for i := 0; i < 100; i++ {
		items = append(items,
			gateway.TranscriptItem{
				ID:      fmt.Sprintf("u-%d", i),
				Role:    "user",
				Content: []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("第 %d 轮提问：分析一下当前虚拟列表与流式 Markdown 的帧耗时。", i)}},
			},
			gateway.TranscriptItem{
				ID:     fmt.Sprintf("a-%d", i),
				Role:   "assistant",
				Status: "complete",
				Content: []gateway.ContentPart{{
					Type: "text",
					Text: "### 分析结果\n\n1. 使用 `ui.List` 虚拟化后仅构建视口内行。\n2. `markdown.Stream` 只增量解析未闭合块。\n\n```go\nfunc fast(n int) int { return n * 2 }\n```",
				}},
			},
		)
	}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions})
	wb.hub.ActiveSessionID = "sess-0"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:         "sess-0",
		Name:       "长会话压测",
		Phase:      "idle",
		Model:      gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Transcript: items,
	})
	tt := ui.NewTester(wb.View, 1280, 800)
	tt.Advance(time.Second)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkWorkbenchStreamingDelta(b *testing.B) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:    "s1",
		Name:  "流式压测",
		Phase: "turn",
		Model: gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "写一篇架构分析"}}},
		},
	})
	wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
		Type: "item_started",
		Item: &gateway.TranscriptItem{
			ID:      "a1",
			Role:    "assistant",
			Status:  "streaming",
			Content: []gateway.ContentPart{{Type: "text", Text: "## 原生流式输出测试\n\n"}},
		},
	})
	tt := ui.NewTester(wb.View, 1280, 800)
	chunks := []string{"增量解析", "不会重排", "前面的段落，", "保持 **稳定 60fps**。\n\n"}

	b.ReportAllocs()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
			Type:         "assistant_delta",
			MessageID:    "a1",
			ContentIndex: 0,
			Kind:         "text",
			Delta:        chunks[i%len(chunks)],
		})
		tt.Frame()
		i++
	}
}

func TestFormatMetricsText(t *testing.T) {
	cases := []struct {
		usage ProcessUsage
		ok    bool
		lag   time.Duration
		want  string
	}{
		{ProcessUsage{CPU: 3.14, Memory: 412 << 20}, true, 4 * time.Millisecond, "CPU 3.1% · RAM 412MB · UI 4ms"},
		{ProcessUsage{CPU: -1, Memory: 1536 << 20}, true, 0, "RAM 1.50GB · UI 0ms"},
		{ProcessUsage{}, false, 12 * time.Millisecond, "UI 12ms"},
	}
	for _, c := range cases {
		if got := formatMetricsText(c.usage, c.ok, c.lag); got != c.want {
			t.Fatalf("got %q, want %q", got, c.want)
		}
	}
}

func TestWindowControlsPin(t *testing.T) {
	var pinnedCalls []bool
	wb := NewWorkbench(WorkbenchOptions{WindowControls: true})
	wb.window.SetAlwaysOnTop = func(v bool) {
		pinnedCalls = append(pinnedCalls, v)
	}

	tt := ui.NewTester(wb.View, 1100, 720)

	ref, ok := tt.Find("新会话")
	if !ok {
		t.Fatalf("expected sidebar button 新会话")
	}
	for _, label := range []string{"窗口置顶", "最小化", "最大化", "关闭窗口"} {
		r, found := tt.Find(label)
		if !found {
			t.Fatalf("expected window control %q", label)
		}
		if r.W != ref.W || r.H != ref.H {
			t.Fatalf("window control %q size (%.1fx%.1f) must match sidebar button (%.1fx%.1f)", label, r.W, r.H, ref.W, ref.H)
		}
	}

	if err := tt.Click("窗口置顶"); err != nil {
		t.Fatalf("click pin button: %v", err)
	}
	if !wb.alwaysOnTop.Peek() || len(pinnedCalls) != 1 || !pinnedCalls[0] {
		t.Fatalf("expected pin on, signal=%v calls=%v", wb.alwaysOnTop.Peek(), pinnedCalls)
	}
	if err := tt.Click("取消置顶"); err != nil {
		t.Fatalf("click unpin button: %v", err)
	}
	if wb.alwaysOnTop.Peek() || len(pinnedCalls) != 2 || pinnedCalls[1] {
		t.Fatalf("expected pin off, signal=%v calls=%v", wb.alwaysOnTop.Peek(), pinnedCalls)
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

func TestWorkbenchPastedMarkdownSendsAsPasted(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy-mygo`, Phase: "idle", Attached: true, Revision: 1})

	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	pasted := "找到了两处调用。\n\n- `main.go` 负责创建窗口\n- `nativeui/app.go` 定义 `Workbench`\n\n**结论**：a_b_c 与 2*3 照原样。"
	tt.SetClipboard(pasted)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if got := wb.composer.Draft(); got != pasted {
		t.Fatalf("pasted Markdown changed:\n got %q\nwant %q", got, pasted)
	}
	if !wb.composer.Multiline.Peek() {
		t.Fatal("multi-paragraph paste should switch the composer to multiline")
	}
}

func TestWorkbenchLongPasteCollapsesAndSendsInFull(t *testing.T) {
	stub := &promptCaptureClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy-mygo`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy-mygo`, Phase: "idle", Attached: true, Revision: 1})
	wb.hub.Client = stub

	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	lines := make([]string, 30)
	for i := range lines {
		lines[i] = fmt.Sprintf("log line %d *keep*", i)
	}
	pasted := strings.Join(lines, "\n")
	tt.SetClipboard(pasted)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if got := wb.composer.PlainDraft(); got != "" {
		t.Fatalf("long paste should not land in the editor, got %q", got)
	}
	if _, ok := tt.Find("已粘贴 30 行"); !ok {
		t.Fatal("expected a pasted-lines chip")
	}
	if err := tt.Click("展开到输入框"); err != nil {
		t.Fatalf("expand pasted chip: %v", err)
	}
	if got := wb.composer.Draft(); got != pasted {
		t.Fatalf("expanded paste should land in the editor as pasted:\n got %q\nwant %q", got, pasted)
	}
	if _, ok := tt.Find("已粘贴 30 行"); ok {
		t.Fatal("pasted chip should go once expanded")
	}
	wb.hub.Draft = ""
	wb.composer.Reset("")
	tt.Frame()
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("refocus composer: %v", err)
	}
	tt.SetClipboard(pasted)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	tt.Type("看下这段日志")
	tt.Key(0, ui.KeyEnter)
	want := "看下这段日志\n\n" + pasted
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		done := len(stub.prompts) == 1 && stub.prompts[0] == want
		stub.mu.Unlock()
		if done {
			tt.Frame()
			if _, ok := tt.Find("已粘贴 30 行"); ok {
				t.Fatal("pasted chip should clear after sending")
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	t.Fatalf("expected draft and pasted text sent together, got %q", stub.prompts)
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
	if wb.headerFlash.Peek() {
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
	if wb.headerTimer != nil {
		defer wb.headerTimer.Stop()
	}
	if !wb.headerFlash.Peek() {
		t.Fatal("snapshot name change from plugin should flash header title")
	}
}
