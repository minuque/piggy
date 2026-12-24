package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDragLiftKeepsShakyClicks(t *testing.T) {
	for _, tc := range []struct {
		move float32
		drag bool
	}{{5, false}, {8, true}} {
		dragged := false
		tt := ui.NewTester(func() {
			rows := ui.NewSignalFunc([]string{"alpha", "beta"}, nil)
			ui.List(rows, func(v string) string { return v }, func(v string, r ui.ListRow) {
				DragLift(r.Element(), RadiusSM).OnDragging(func(on bool) { dragged = dragged || on })
				ui.Text(v)
			}).Reorder(func([]int, int) {}).Style(s.Width(200), s.Height(200))
		}, 200, 200)
		tt.Frame()
		r, ok := tt.Find("alpha")
		if !ok {
			t.Fatal("row missing")
		}
		from := ui.Point{X: r.X + 2, Y: r.Y + r.H/2}
		tt.Drag(from, ui.Point{X: from.X, Y: from.Y + tc.move})
		if dragged != tc.drag {
			t.Errorf("move %v: dragged = %v, want %v", tc.move, dragged, tc.drag)
		}
		tt.Close()
	}
}
