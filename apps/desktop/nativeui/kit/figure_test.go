package kit

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
)

func TestFigureAnswersThePointer(t *testing.T) {
	tester := ui.NewTester(func() {
		ui.Column().Style(s.Width(300), s.Height(300)).Children(func() {
			Figure(FigureSpec{Name: hairline.Drawer, Width: FigureMD}).Key("fig")
		})
	}, 300, 300)
	defer tester.Close()
	rest := slices.Clone(tester.Image().Pix)
	tester.MoveTo(ui.Point{X: 60, Y: 40})
	tester.Advance(2 * time.Second)
	if slices.Equal(rest, tester.Image().Pix) {
		t.Fatal("鼠标移到图上没有反应")
	}
	tester.MoveTo(ui.Point{X: 290, Y: 290})
	tester.Advance(3 * time.Second)
	if !slices.Equal(rest, tester.Image().Pix) {
		t.Fatal("鼠标离开后图没有回到静止姿态")
	}
}
