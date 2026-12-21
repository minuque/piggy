package transcript

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func turnRows(turns int) []*RowSlot {
	var slots []*RowSlot
	for i := range turns {
		slots = append(slots,
			newRowSlot(session.TimelineRow{ID: fmt.Sprintf("u-%d", i), Role: "user", Text: fmt.Sprintf("问题 #%d", i)}),
			newRowSlot(session.TimelineRow{ID: fmt.Sprintf("a-%d", i), Role: "assistant", Text: fmt.Sprintf("回答 #%d\n\n第二段\n\n第三段", i)}),
		)
	}
	return slots
}

func TestMinimapItemsPairUserWithLastReply(t *testing.T) {
	slots := turnRows(2)
	extra := newRowSlot(session.TimelineRow{ID: "a-1b", Role: "assistant", Text: "补充"})
	slots = append(slots, extra)
	items := minimapItems(slots)
	if len(items) != 2 {
		t.Fatalf("items=%d, want 2", len(items))
	}
	if items[0].Row != 0 || items[0].Reply != slots[1] {
		t.Fatalf("first item row=%d reply=%v", items[0].Row, items[0].Reply)
	}
	if items[1].Row != 2 || items[1].Reply != extra {
		t.Fatalf("second item must take the last reply of its turn")
	}
	if got := minimapCurrent(items, [2]int{3, 5}); got != 1 {
		t.Fatalf("current above view=%d, want 1", got)
	}
	if got := minimapCurrent(items, [2]int{0, 2}); got != 0 {
		t.Fatalf("current in view=%d, want 0", got)
	}
}

func TestMinimapHiddenWithoutGutter(t *testing.T) {
	if g := minimapGutter(832, 880); g >= minimapLeft+minimapWidth {
		t.Fatalf("gutter=%v at 880 wide must hide the minimap", g)
	}
	if g := minimapGutter(832, 1100); g < minimapLeft+minimapWidth {
		t.Fatalf("gutter=%v at 1100 wide must show the minimap", g)
	}
	if g := minimapGutter(0, 1100); g != 0 {
		t.Fatalf("full-width chat leaves no gutter, got %v", g)
	}
}

func TestScrollToEndJumpsThenGlides(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ActivePane().RowsSig.Set(turnRows(60))
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 1100, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	st.ActivePane().listEl.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if first, _ := st.ActivePane().listEl.Visible(); first != 0 || st.ActivePane().listEl.AtEnd() {
		t.Fatalf("setup: want top, first=%d", first)
	}

	st.ScrollToEnd()
	tt.Frame()
	first, last := st.ActivePane().listEl.Visible()
	if first < 60 {
		t.Fatalf("far scroll must jump near the end first, visible=[%d,%d)", first, last)
	}
	if st.ActivePane().listEl.AtEnd() {
		t.Fatalf("the last stretch must glide, not land at once")
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		f, l := st.ActivePane().listEl.Visible()
		t.Fatalf("glide must land at the end, visible=[%d,%d)", f, l)
	}
}

func TestMinimapTickScrollsToTurn(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ActivePane().RowsSig.Set(turnRows(20))
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 1100, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		t.Fatalf("setup: want at end")
	}

	railH := float32(19 * minimapPitch)
	y := (800-100-railH)/2 + 0*railH/19
	tt.ClickAt(ui.Point{X: minimapLeft + minimapWidth/2, Y: y})
	for range 4 {
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
	}
	if first, _ := st.ActivePane().listEl.Visible(); first != 0 {
		t.Fatalf("clicking the first tick must bring the first turn to the top, first=%d", first)
	}
	if got := st.ActivePane().visible.Peek(); got[0] != 0 {
		t.Fatalf("visible range not published, got %v", got)
	}
	if st.ActivePane().flashID.Peek() != "u-0" {
		t.Fatalf("jumped row must flash, flashID=%q", st.ActivePane().flashID.Peek())
	}
	if v := st.ActivePane().flash.Peek(); v <= 0 {
		t.Fatalf("flash must be showing after landing, opacity=%v", v)
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if v := st.ActivePane().flash.Peek(); v != 0 {
		t.Fatalf("flash must fade out, opacity=%v", v)
	}
}
