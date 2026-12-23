package transcript

import (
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
