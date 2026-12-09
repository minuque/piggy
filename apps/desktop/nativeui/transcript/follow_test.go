package transcript

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func followRows(n, start int) []*RowSlot {
	slots := make([]*RowSlot, n)
	for i := range slots {
		slots[i] = newRowSlot(session.TimelineRow{
			ID:   fmt.Sprintf("follow-%d", start+i),
			Role: "user",
			Text: fmt.Sprintf("贴底消息 #%d", start+i),
		})
	}
	return slots
}

func TestTranscriptFitsAnchoredToEnd(t *testing.T) {
	slots := followRows(3, 0)
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.RowsSig.Set(slots)
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 600, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()

	if !st.listEl.AtEnd() {
		t.Fatalf("expected list at end with fitting rows")
	}
	rect, ok := tt.Find("贴底消息 #2")
	if !ok {
		t.Fatalf("last row text not found")
	}
	if bottom := rect.Y + rect.H; bottom < 620 || bottom > 700 {
		t.Fatalf("fitting rows anchored at bottom=%v, want near padded bottom 684", bottom)
	}
	first, ok := tt.Find("贴底消息 #0")
	if !ok || first.Y < 300 {
		t.Fatalf("first fitting row at y=%v, want pushed toward the bottom", first.Y)
	}
}

func TestTranscriptOverflowSticksAndDetaches(t *testing.T) {
	slots := followRows(3, 0)
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.RowsSig.Set(slots)
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 600, 400)
	defer tt.Close()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	slots = append(slots, followRows(37, 3)...)
	st.RowsSig.Set(slots)
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.listEl.AtEnd() {
		first, last := st.listEl.Visible()
		t.Fatalf("expected sticking after overflow append, visible=[%d,%d)", first, last)
	}
	if _, last := st.listEl.Visible(); last != 40 {
		t.Fatalf("visible last=%d, want 40", last)
	}

	for i := 0; i < 10; i++ {
		tt.Wheel(ui.Point{X: 300, Y: 150}, 0, -400, false, 0)
		tt.Frame()
	}
	if st.listEl.AtEnd() {
		t.Fatalf("expected detached after scrolling to top")
	}
	topFirst, _ := st.listEl.Visible()

	slots = append(slots, followRows(3, 40)...)
	st.RowsSig.Set(slots)
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if st.listEl.AtEnd() {
		t.Fatalf("expected staying detached while scrolled up")
	}
	if first, _ := st.listEl.Visible(); first != topFirst {
		t.Fatalf("visible first moved %d -> %d while detached", topFirst, first)
	}

	st.ScrollToEnd()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.listEl.AtEnd() {
		first, last := st.listEl.Visible()
		t.Fatalf("expected back at end after ScrollToEnd, visible=[%d,%d)", first, last)
	}
}
