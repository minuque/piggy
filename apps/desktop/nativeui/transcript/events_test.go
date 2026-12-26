package transcript

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestNoticeTextLongTokenStaysInPanel(t *testing.T) {
	ts := theme.NewThemeState()
	body := `429: {"message":"Provider returned error","code":429,"metadata":{"raw":"meta/muse-ember-1.1:free is temporarily rate-limited upstream. Please retry shortly, or add your own provider key to use your own limits: https://openrouter.ai/workspaces/default/byok","provider_name":"Google","is_byok":false,"limit_source":"upstream_provider_shared_pool","remedy_hint":"Retry shortly, add your own provider key to use your own limits (https://openrouter.ai/workspaces/default/byok), or route to another provider with provider routing: https://openrouter.ai/docs/features/provider-routing."}}`

	var panel ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			panel = ui.Column().Style(
				style.Width(style.Fill),
				style.Padding(10, 12),
				style.Radius(8),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				viewNoticeText(ts, "copyerr:test", body)
			})
		})
	}, 700, 600)
	defer tt.Close()
	tt.Frame()

	pb := panel.LayoutBounds()
	textRect, ok := tt.Find(body)
	if !ok {
		t.Fatalf("notice text not found")
	}
	if pb.W != 640 {
		t.Fatalf("panel width = %v, want 640", pb.W)
	}
	if textRect.X+textRect.W > pb.X+pb.W-12 {
		t.Errorf("notice text overflows panel: text right=%v panel right=%v", textRect.X+textRect.W, pb.X+pb.W)
	}
}

func TestRetryRowShowsBadgeAndAttempts(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	slot := newRowSlot(session.TimelineRow{
		ID:          "r1",
		Role:        "retry",
		EventKind:   "retry_recovered",
		EventTitle:  "已重试 2 次后恢复",
		EventDetail: "429 · 上游限流",
		Count:       2,
		Attempts: []session.RetryAttempt{
			{Timestamp: 1000, ErrorMessage: "429 first"},
			{Timestamp: 2000, ErrorMessage: "429 second"},
		},
	})
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewRetryRow(ts, st, nil, slot)
		})
	}, 700, 400)
	defer tt.Close()
	tt.Frame()
	if _, ok := tt.Find("×2"); !ok {
		t.Fatalf("count badge missing")
	}
	if _, ok := tt.Find("429 first"); ok {
		t.Fatalf("attempts must stay collapsed")
	}
	if err := tt.Click("已重试 2 次后恢复 429 · 上游限流"); err != nil {
		t.Fatalf("expand retry row: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("429 first"); !ok {
		t.Fatalf("first attempt missing after expand")
	}
	if _, ok := tt.Find("429 second"); !ok {
		t.Fatalf("second attempt missing after expand")
	}
}

func TestContextHandoffRowExpandsSummary(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	slot := newRowSlot(session.TimelineRow{
		ID:          "h1",
		Role:        "event",
		EventKind:   "context_handoff",
		EventTitle:  "上下文交接",
		EventDetail: "86.2k tokens",
		EventBody:   "接着写报告",
	})
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewEventRow(ts, st, nil, slot)
		})
	}, 700, 400)
	defer tt.Close()
	tt.Frame()
	if _, ok := tt.Find("接着写报告"); ok {
		t.Fatal("handoff summary must start collapsed")
	}
	for _, shown := range []bool{true, false} {
		if err := tt.Click("上下文交接 86.2k tokens"); err != nil {
			t.Fatalf("toggle handoff row: %v", err)
		}
		tt.Advance(400 * time.Millisecond)
		if _, ok := tt.Find("接着写报告"); ok != shown {
			t.Fatalf("summary shown = %v, want %v", ok, shown)
		}
	}
}

func TestSpacingBetweenTimelineRolesAndExpandedTools(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	u1 := newRowSlot(session.TimelineRow{ID: "u1", Role: "user", Text: "hi"})
	t1 := newRowSlot(session.TimelineRow{ID: "g1", Role: "tools", SummaryLabel: "读 1 个文件"})
	t2 := newRowSlot(session.TimelineRow{ID: "g2", Role: "tools", SummaryLabel: "运行 1 条命令"})
	a1 := newRowSlot(session.TimelineRow{ID: "a1", Role: "assistant", Text: "ok", LastInTurn: true})
	t3 := newRowSlot(session.TimelineRow{ID: "g3", Role: "tools", SummaryLabel: "检查"})
	ask := newRowSlot(session.TimelineRow{ID: "q1", Role: "ask"})
	u2 := newRowSlot(session.TimelineRow{ID: "u2", Role: "user", Text: "next"})
	rows := []*RowSlot{u1, t1, t2, a1, t3, ask, u2}

	cases := []struct {
		idx  int
		want float32
	}{
		{0, 0},
		{1, theme.Space7},
		{2, theme.Space2},
		{3, theme.Space3},
		{4, theme.Space2},
		{5, theme.Space3},
		{6, theme.Space10},
	}
	for _, tc := range cases {
		if got := rowGapTop(hub, rows, rows[tc.idx], tc.idx); got != tc.want {
			t.Fatalf("row %s top gap = %v, want %v", rows[tc.idx].ID, got, tc.want)
		}
	}
	hub.ExpandedTools["g1"] = true
	if got := rowGapTop(hub, rows, t2, 2); got != theme.Space3 {
		t.Fatalf("after expanded tools gap = %v, want %v", got, theme.Space3)
	}
}

func TestAbortedTurnStatusAndNoDuplicateAfterAbortedTools(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	tsNow := time.Now().UnixMilli()
	abortedTools := newRowSlot(session.TimelineRow{ID: "g1", Role: "tools", SummaryLabel: "已停止", Aborted: true})
	emptyAborted := newRowSlot(session.TimelineRow{ID: "a1", Role: "assistant", Text: "", Aborted: true, Timestamp: tsNow})
	aloneAborted := newRowSlot(session.TimelineRow{ID: "a2", Role: "assistant", Text: "", Aborted: true, Timestamp: tsNow})
	replyAborted := newRowSlot(session.TimelineRow{ID: "a3", Role: "assistant", Text: "我先看这里。", Aborted: true, Timestamp: tsNow, LastInTurn: true})

	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewTimelineSlotWithContext(ts, st, nil, emptyAborted, nil, func() *RowSlot { return abortedTools })
			viewTimelineSlotWithContext(ts, st, nil, aloneAborted, nil, nil)
			viewTimelineSlotWithContext(ts, st, nil, replyAborted, nil, nil)
		})
	}, 700, 400)
	defer tt.Close()
	tt.Frame()

	if count := len(tt.Texts()); count == 0 {
		t.Fatal("expected texts rendered")
	}
	var stoppedCount int
	for _, txt := range tt.Texts() {
		if strings.HasPrefix(txt, "已停止 · ") {
			stoppedCount++
		}
	}
	if stoppedCount != 2 {
		t.Fatalf("expected exactly 2 stopped labels (alone + reply, not duplicate after aborted tools), got %d in %q", stoppedCount, tt.Texts())
	}
}

func TestAskRecordJoinsPickedAndCollapsesLongAnswer(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	longLines := make([]string, 16)
	for i := range longLines {
		longLines[i] = "长答案第行内容说明。"
	}
	longBody := ""
	for i, l := range longLines {
		if i > 0 {
			longBody += "\n"
		}
		longBody += l
	}
	slot := newRowSlot(session.TimelineRow{
		ID:   "ask1",
		Role: "ask",
		AskLines: []session.AskRecordLine{
			{Question: "要覆盖哪些？", Picked: []string{"工作台", "引导页"}},
			{Question: "还有啥要求？", Custom: longBody},
			{Question: "要不要导出？"},
		},
	})
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewAskRecordRow(ts, st, nil, slot)
		})
	}, 700, 600)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if !tt.HasText("工作台、引导页") {
		t.Fatalf("expected joined multi-select with 、, got %q", tt.Texts())
	}
	if !tt.HasText("跳过") {
		t.Fatalf("expected skipped answer, got %q", tt.Texts())
	}
	if _, ok := tt.Find("显示全部"); !ok {
		t.Fatalf("expected expand toggle on 16-line answer, got %q", tt.Texts())
	}
}

func TestLoadOlderDisabledWhileLoading(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.OlderLoading.Set(true)
	tt := ui.NewTester(func() {
		viewOlderHistoryRow(ts, st, hub)
	}, 700, 120)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("正在加载更早的轮次…") {
		t.Fatalf("expected loading text, got %q", tt.Texts())
	}
	node, ok := tt.AccessNamed("正在加载更早的轮次…")
	if !ok || !node.Disabled {
		t.Fatalf("expected load-older button disabled while loading, got ok=%v node=%+v", ok, node)
	}
}

func TestPartLinkColorsMatchSpec(t *testing.T) {
	if c, ok := partLinkColor(userPartDest("session", "s1")); !ok || c != theme.Cyan {
		t.Fatalf("session ref color = (%v, %v), want (%v, true)", c, ok, theme.Cyan)
	}
	if c, ok := partLinkColor("https://example.com"); !ok || c != theme.AccentInk {
		t.Fatalf("web link color = (%v, %v), want (%v, true)", c, ok, theme.AccentInk)
	}
}
