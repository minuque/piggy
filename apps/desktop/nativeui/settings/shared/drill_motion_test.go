package shared

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDrillPageAnimatesInAndOut(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(720), s.Height(560)).Children(func() {
			ui.Show(open, func() {
				DrillPage("detail-page", 1, true, func() {
					ui.Text("detail")
				})
			}, func() {
				DrillPage("list-page", -1, false, func() {
					ui.Text("list")
				})
			})
		})
	}, 760, 600)
	tt.Advance(250 * time.Millisecond)
	open.Set(true)
	tt.Advance(0)
	if !tt.Animating() {
		t.Fatal("expected drill-in to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("expected drill-in to settle")
	}
	open.Set(false)
	tt.Advance(0)
	if !tt.Animating() {
		t.Fatal("expected drill-out to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("expected drill-out to settle")
	}
}
