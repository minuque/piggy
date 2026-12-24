package transcript

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestOpeningAReportAtTheBottomScrollsItIntoView(t *testing.T) {
	const dock = 120
	for _, c := range []struct {
		name  string
		lines int
	}{{"放得下就整张露出来", 6}, {"放不下就从标题看起", 80}} {
		t.Run(c.name, func(t *testing.T) {
			ts := theme.NewThemeState()
			st := NewState(nil, nil)
			report := newRowSlot(session.TimelineRow{
				ID: "report", Role: "extension", EventTitle: "scout 已汇报", EventDetail: "摘要",
				EventBody: strings.Repeat("一段汇报\n\n", c.lines) + "最后一段", Subagent: &session.SubagentSubject{},
			})
			st.ActivePane().RowsSig.Set(append(followRows(12, 0), report))
			tt := ui.NewTester(func() { View(ts, st, nil, func() float32 { return dock }) }, 600, 500)
			defer tt.Close()
			tt.Advance(time.Second)
			if err := tt.Click("scout 已汇报 摘要"); err != nil {
				t.Fatal(err)
			}
			for range 40 {
				tt.Advance(16 * time.Millisecond)
			}
			title, ok := tt.Find("scout 已汇报")
			if !ok || title.Y < 0 {
				t.Fatalf("the title left the view: %+v", title)
			}
			last, ok := tt.Find("最后一段")
			if c.lines < 10 && (!ok || last.Y+last.H > 500-dock) {
				t.Fatalf("the end stays under the composer: %+v", last)
			}
			if c.lines > 10 && title.Y > 60 {
				t.Fatalf("a long report starts at y=%v", title.Y)
			}
		})
	}
}

func TestToolGroupHeaderCountsFailures(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	failed := newRowSlot(session.TimelineRow{ID: "g1", Role: "tools", SummaryLabel: "执行了命令", FailCount: 2})
	fine := newRowSlot(session.TimelineRow{ID: "g2", Role: "tools", SummaryLabel: "都好了"})
	tt := ui.NewTester(func() {
		viewTimelineSlot(ts, st, nil, failed)
		viewTimelineSlot(ts, st, nil, fine)
	}, 700, 300)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText(locales.StepsFailed(2)) || tt.HasText(locales.StepsFailed(0)) {
		t.Fatal("only the group with failures shows a count")
	}
}

func TestClosedTerminalSaysSo(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	open := ui.NewSignal(true)
	st.HasTerminal = func(string) bool { return open.Get() }
	st.OnOpenTerminal = func(string) {}
	entry := &session.ToolCallEntry{ToolName: "terminal_open", Input: json.RawMessage(`{"command":"npm run dev"}`), Details: json.RawMessage(`{"subject":{"terminalId":"t1","status":"running"}}`)}
	tt := ui.NewTester(func() { viewToolCard(ts, st, nil, "k", entry, func() *session.ToolCallEntry { return entry }) }, 600, 300)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText(locales.TerminalOpenPanel()) || tt.HasText(locales.TerminalClosed()) {
		t.Fatal("a live terminal offers to open")
	}
	open.Set(false)
	tt.Advance(time.Second)
	if tt.HasText(locales.TerminalOpenPanel()) || !tt.HasText(locales.TerminalClosed()) {
		t.Fatal("a closed terminal must say so")
	}
}
