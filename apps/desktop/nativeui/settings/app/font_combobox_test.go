package app

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestFontPickerOpensAtCurrentFontAndMatchesFieldWidth(t *testing.T) {
	theme.EnsureSystemFontsLoaded(nil)
	fonts, ready := theme.SystemFonts()
	for deadline := time.Now().Add(20 * time.Second); !ready; fonts, ready = theme.SystemFonts() {
		if time.Now().After(deadline) {
			t.Fatal("system fonts did not load")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(fonts) < 20 {
		t.Skip("需要足够多的系统字体才能滚动")
	}
	current := fonts[len(fonts)-3]
	st := &State{FontsRev: ui.NewSignal(uint64(0))}
	input := ui.NewSignal(current)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.BuildTheme(theme.SchemeFor(true, "")))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Align(s.Start)).Children(func() {
			viewFontCombobox(st, "font", "字体", "系统默认", input, func() string { return current }, func(string) {})
		})
	}, 500, 500)
	if err := tt.Click("字体"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	field, _ := tt.Find("字体")
	row, ok := tt.Find(current)
	if !ok || row.Y < field.Y+field.H || row.Y+row.H > field.Y+field.H+300 {
		t.Fatalf("current font must be visible when the list opens: row=%+v field=%+v", row, field)
	}
	if row.X < field.X || row.X+row.W > field.X+field.W {
		t.Fatalf("list must not stick out of the field: row=%+v field=%+v", row, field)
	}
}
