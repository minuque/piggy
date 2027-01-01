package transcript

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSlowStepTakesOverTheSummaryUntilItEnds(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	const label, note = "读 2 次文件，运行 1 条命令", "正在运行 pnpm check:touched"
	row := session.TimelineRow{
		ID: "tools:1", Role: "tools", Live: true, SummaryLabel: label, Timestamp: 1000, Added: 312,
		Steps:    []session.ToolStep{{Kind: "tool", Tool: &session.ToolCallEntry{ToolName: "bash", Variant: "command", Running: true}}},
		LiveStep: session.LiveStep{Text: note, Since: 61_000},
	}
	slot := newRowSlot(row)
	tt := ui.NewTester(func() { viewToolGroupSlot(ts, st, hub, slot) }, 700, 80)
	defer tt.Close()
	expect := func(when string, shown, hidden []string) {
		t.Helper()
		for range 20 {
			tt.Advance(20 * time.Millisecond)
		}
		for _, text := range shown {
			if !tt.HasText(text) {
				t.Fatalf("%s: %q is missing from %q", when, text, tt.Texts())
			}
		}
		for _, text := range hidden {
			if tt.HasText(text) {
				t.Fatalf("%s: %q must not show in %q", when, text, tt.Texts())
			}
		}
	}
	st.ClockSig.Set(63_999)
	expect("under three seconds", []string{label, "+312", "1m\u00a002s"}, []string{note})
	st.ClockSig.Set(64_000)
	expect("past three seconds, timed by the step alone", []string{note, "3s"}, []string{label, "+312"})
	row.LiveStep = session.LiveStep{}
	slot.update(row)
	expect("step ended", []string{label, "+312"}, []string{note})
	row.Live, row.SummaryLabel = false, "正在思考"
	slot.update(row)
	tt.Advance(20 * time.Millisecond)
	entering := bytes.Clone(tt.Image().Pix)
	expect("rolled", []string{"正在思考"}, []string{label})
	if bytes.Equal(entering, tt.Image().Pix) {
		t.Fatal("a new summary must roll over the old one, not replace it in place")
	}
}
