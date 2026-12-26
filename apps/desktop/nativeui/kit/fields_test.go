package kit

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSelectHighlightsNeutralAndChoosesByKeyboard(t *testing.T) {
	size := ui.NewSignal("14px")
	changed := 0
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.BuildTheme(theme.SchemeFor(true, "")))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Align(s.Start), s.Background(s.Palette.Background)).Children(func() {
			Select(size, []string{"12px", "14px", "16px"}).Label("字号").Style(s.Width(220)).OnChange(func() { changed++ })
		})
	}, 400, 300)
	if err := tt.Click("字号"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	row, ok := tt.Find("16px")
	if !ok {
		t.Fatal("options did not open")
	}
	if err := tt.Hover("16px"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	th := theme.BuildTheme(theme.SchemeFor(true, ""))
	want := th.Resolve(theme.SelectedBg).Over(th.Resolve(theme.SurfaceCard))
	got := tt.Image().RGBAAt(int(row.X+row.W-6), int(row.Y+row.H/2))
	if fmt.Sprint(got.R, got.G, got.B) != fmt.Sprint(want.R, want.G, want.B) {
		t.Fatalf("highlight = %v, want neutral %v like menus and lists", got, want)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if size.Peek() != "12px" || changed != 1 {
		t.Fatalf("keyboard choice = %q, changes = %d", size.Peek(), changed)
	}
}
