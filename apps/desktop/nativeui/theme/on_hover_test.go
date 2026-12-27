package theme

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStaticIconForChainsOnHover(t *testing.T) {
	var first, second []bool
	tt := ui.NewTester(func() {
		btn := ui.ButtonBase().Label("pin").Style(s.Width(40), s.Height(24))
		btn.OnHover(func(in bool) { first = append(first, in) })
		btn.Children(func() {
			StaticIconFor(btn, "pin", IconMD, s.Palette.TextMuted, s.Palette.Text)
		})
		btn.OnHover(func(in bool) { second = append(second, in) })
	}, 200, 100)
	defer tt.Close()

	tt.Frame()
	r, ok := tt.Find("pin")
	if !ok {
		t.Fatal("pin button missing")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.MoveTo(ui.Point{X: 190, Y: 90})

	want := []bool{true, false}
	if !slices.Equal(first, want) {
		t.Errorf("first hover events = %v, want %v", first, want)
	}
	if !slices.Equal(second, want) {
		t.Errorf("second hover events = %v, want %v", second, want)
	}
}
