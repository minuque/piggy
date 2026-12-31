package transcript

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSlowStepJoinsTheSummaryWithoutMovingIt(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	const label, note = "编辑 1 个文件", "正在编辑 christmas.html"
	row := session.TimelineRow{
		ID: "tools:1", Role: "tools", Live: true, SummaryLabel: label, Timestamp: 1000, Added: 312,
		Steps:    []session.ToolStep{{Kind: "tool", Tool: &session.ToolCallEntry{ToolName: "write", Variant: "edit", Running: true}}},
		LiveStep: session.LiveStep{Text: "正在编辑 christmas.html", Since: 1000},
	}
	slot := newRowSlot(row)
	st.ClockSig.Set(3999)
	tt := ui.NewTester(func() { viewToolGroupSlot(ts, st, hub, slot) }, 260, 80)
	defer tt.Close()
	settle := func() {
		for range 20 {
			tt.Advance(20 * time.Millisecond)
		}
	}
	settle()
	if tt.HasText(note) {
		t.Fatal("a step under three seconds must not touch the summary row")
	}
	before, _ := tt.Find(label)

	st.ClockSig.Set(4000)
	settle()
	if !tt.HasText(note) {
		t.Fatalf("a step past three seconds must say what it does, got %q", tt.Texts())
	}
	shown, _ := tt.Find(note)
	if after, _ := tt.Find(label); after != before {
		t.Fatalf("the summary moved from %+v to %+v, which restarts its shimmer", before, after)
	}

	row.LiveStep = session.LiveStep{}
	slot.update(row)
	tt.Advance(20 * time.Millisecond)
	if fading, ok := tt.Find(note); ok && fading.Y != shown.Y {
		t.Fatalf("the note must fade out in place, moved from %+v to %+v", shown, fading)
	}
	settle()
	if tt.HasText(note) || !tt.HasText(label) {
		t.Fatalf("a finished step must leave the summary alone, got %q", tt.Texts())
	}
}
