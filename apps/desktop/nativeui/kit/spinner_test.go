package kit_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func spinnerArcDegrees(t *testing.T, remake bool) float64 {
	t.Helper()
	rev := ui.NewSignal(0)
	made := 0
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			rev.Get()
			made++
			kit.Spinner(32, style.Palette.Text)
		})
	}, 32, 32)
	tt.Advance(300 * time.Millisecond)
	if remake {
		rev.Set(1)
	}
	tt.Advance(250 * time.Millisecond)
	if remake && made != 2 {
		t.Fatalf("view made %d times, want 2", made)
	}
	img := tt.Image()
	var x, y float64
	for py := range 32 {
		for px := range 32 {
			if img.RGBAAt(px, py).R < 100 {
				x += float64(px) - 15.5
				y += float64(py) - 15.5
			}
		}
	}
	if x == 0 && y == 0 {
		t.Fatal("no arc painted")
	}
	return math.Atan2(y, x) * 180 / math.Pi
}

func TestSpinnerKeepsPhaseWhenItsViewIsRemade(t *testing.T) {
	jump := math.Abs(math.Remainder(spinnerArcDegrees(t, true)-spinnerArcDegrees(t, false), 360))
	if jump > 20 {
		t.Fatalf("spinner jumped %.0f° after its view was remade: progress updates remake views, so the angle must follow the clock, not the element's creation", jump)
	}
}
