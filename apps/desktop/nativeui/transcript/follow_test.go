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

func TestTranscriptFitsAnchoredToTop(t *testing.T) {
	slots := followRows(3, 0)
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ActivePane().RowsSig.Set(slots)
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 600, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()

	if !st.ActivePane().listEl.AtEnd() {
		t.Fatalf("expected list at end with fitting rows")
	}
	first, ok := tt.Find("贴底消息 #0")
	if !ok || first.Y > 60 {
		t.Fatalf("first fitting row at y=%v, want near padded top 16", first.Y)
	}
}

func TestTranscriptOverflowSticksAndDetaches(t *testing.T) {
	slots := followRows(3, 0)
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ActivePane().RowsSig.Set(slots)
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 600, 400)
	defer tt.Close()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()

	slots = append(slots, followRows(37, 3)...)
	st.ActivePane().RowsSig.Set(slots)
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		first, last := st.ActivePane().listEl.Visible()
		t.Fatalf("expected sticking after overflow append, visible=[%d,%d)", first, last)
	}
	if _, last := st.ActivePane().listEl.Visible(); last != 40 {
		t.Fatalf("visible last=%d, want 40", last)
	}

	for i := 0; i < 10; i++ {
		tt.Wheel(ui.Point{X: 300, Y: 150}, 0, -400, false, 0)
		tt.Frame()
	}
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if st.ActivePane().listEl.AtEnd() {
		t.Fatalf("expected detached after scrolling to top")
	}
	topFirst, _ := st.ActivePane().listEl.Visible()

	slots = append(slots, followRows(3, 40)...)
	st.ActivePane().RowsSig.Set(slots)
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if st.ActivePane().listEl.AtEnd() {
		t.Fatalf("expected staying detached while scrolled up")
	}
	if first, _ := st.ActivePane().listEl.Visible(); first != topFirst {
		t.Fatalf("visible first moved %d -> %d while detached", topFirst, first)
	}

	st.ScrollToEnd()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()
	if !st.ActivePane().listEl.AtEnd() {
		first, last := st.ActivePane().listEl.Visible()
		t.Fatalf("expected back at end after ScrollToEnd, visible=[%d,%d)", first, last)
	}
}

func TestNewRowSlidesUpWhenShort(t *testing.T) {
	slots := followRows(2, 0)
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ActivePane().RowsSig.Set(slots)
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 1100, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	firstBefore, _ := tt.Find("贴底消息 #0")
	shortNew := newRowSlot(session.TimelineRow{
		ID:   "short-new",
		Role: "user",
		Text: "短列表新消息",
	})
	shortNew.animateEnter = true
	slots = append(slots, shortNew)
	st.ActivePane().RowsSig.Set(slots)
	tt.Frame()
	start, ok := tt.Find("短列表新消息")
	if !ok {
		t.Fatal("new row not found on enter frame")
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	end, ok := tt.Find("短列表新消息")
	if !ok {
		t.Fatal("new row not found after settle")
	}
	firstAfter, _ := tt.Find("贴底消息 #0")
	if firstAfter.Y != firstBefore.Y {
		t.Fatalf("existing row moved %v -> %v", firstBefore.Y, firstAfter.Y)
	}
	travel := start.Y - end.Y
	if travel < 3 || travel > 10 {
		t.Fatalf("expected short-list enter slide ~6px, got travel=%v (start=%v end=%v)", travel, start.Y, end.Y)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("unexpected untracked reads: %v", u)
	}
}

func TestNewRowSlidesUpWithoutDoubleOffsetWhenOverflowing(t *testing.T) {
	slots := followRows(30, 0)
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	st.ActivePane().RowsSig.Set(slots)
	tt := ui.NewTester(func() {
		View(ts, st, nil, func() float32 { return 100 })
	}, 1100, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	tt.Frame()

	overflowNew := newRowSlot(session.TimelineRow{
		ID:   "overflow-new",
		Role: "user",
		Text: "溢出列表新消息",
	})
	overflowNew.animateEnter = true
	slots = append(slots, overflowNew)
	st.ActivePane().RowsSig.Set(slots)
	tt.Frame()
	startPrev, okPrev := tt.Find("贴底消息 #29")
	startNew, okNew := tt.Find("溢出列表新消息")
	if !okPrev || !okNew {
		t.Fatalf("rows missing on enter frame: prev=%v new=%v", okPrev, okNew)
	}
	gapStart := startNew.Y - startPrev.Y

	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	endPrev, _ := tt.Find("贴底消息 #29")
	endNew, _ := tt.Find("溢出列表新消息")
	gapEnd := endNew.Y - endPrev.Y

	if travel := startNew.Y - endNew.Y; travel < endNew.H {
		t.Fatalf("expected overflow enter slide >= row height (%v), got travel=%v (start=%v end=%v)", endNew.H, travel, startNew.Y, endNew.Y)
	}
	if diff := gapStart - gapEnd; diff > 4 || diff < -4 {
		t.Fatalf("overflow new row drifted from previous row (double slide?): start gap=%v end gap=%v", gapStart, gapEnd)
	}
	if !st.ActivePane().listEl.AtEnd() {
		t.Fatal("expected list at end after overflow slide settled")
	}
}
