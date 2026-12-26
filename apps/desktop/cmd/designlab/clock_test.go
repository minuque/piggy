package main

import (
	"testing"
	"time"
)

func TestFreezeLabClockFixesFixtureTimes(t *testing.T) {
	previousT0 := labT0
	t.Cleanup(func() { labFrozenAt, labT0 = time.Time{}, previousT0 })
	freezeLabClock()
	want := time.Date(2026, time.June, 15, 14, 30, 0, 0, time.Local)
	if !labNow().Equal(want) {
		t.Fatalf("labNow() = %v, want %v", labNow(), want)
	}
	if got := ts(120); got != want.UnixMilli() {
		t.Fatalf("ts(120) = %d, want %d", got, want.UnixMilli())
	}
	for _, task := range tasksSession().tasks {
		if task.Status == "running" && time.Since(time.UnixMilli(task.StartedAt)) > time.Hour {
			t.Fatalf("task %s elapsed timer follows the frozen clock", task.ID)
		}
	}
	if got := userItem("u", "x").Timestamp; got != want.UnixMilli() {
		t.Fatalf("fixture timestamp = %d, want %d", got, want.UnixMilli())
	}
}

func TestLabWindowOptions(t *testing.T) {
	t.Cleanup(func() { labWidth, labHeight, labScale, labNoState, labHidden = 0, 0, 1, false, false })
	base := labWindow("full", 1200, 800, 800, 560)
	if base.Width != 1200 || base.Height != 800 || base.StateKey != "designlab-full" || base.Hidden {
		t.Fatalf("default options changed: %+v", base)
	}
	labWidth, labHeight, labNoState, labHidden = 640, 900, true, true
	got := labWindow("full", 1200, 800, 800, 560)
	if got.Width != 640 || got.Height != 900 || got.MinWidth != 640 || got.MinHeight != 560 || got.StateKey != "" || !got.Hidden {
		t.Fatalf("overrides ignored: %+v", got)
	}
	labScale = 2
	if got := labWindow("full", 1200, 800, 800, 560); got.Width != 1280 || got.Height != 1800 || got.MinWidth != 1280 || got.MinHeight != 1120 {
		t.Fatalf("window must grow with the scale so the layout keeps its size: %+v", got)
	}
}
