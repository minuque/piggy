package nativeui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestTopBarControlsLineUpWithMacTrafficLights(t *testing.T) {
	_, tt := newDropWorkbench(t)
	bar := ui.TitleBar{Height: WindowTitleBarHeight, Left: 80, Bottom: 37, ControlsLeft: 20}
	tt.SetTitleBar(bar)
	tt.Advance(time.Second)

	check := func(labels ...string) {
		t.Helper()
		for _, label := range labels {
			el, ok := tt.Find(label)
			if !ok {
				t.Fatalf("%q not found", label)
			}
			if y := el.Center().Y; math.Abs(float64(y-bar.Height/2)) > 0.5 {
				t.Errorf("%q is centered at y=%v, traffic lights at %v", label, y, bar.Height/2)
			}
			if el.X < bar.Left {
				t.Errorf("%q starts at x=%v, under the traffic lights ending at %v", label, el.X, bar.Left)
			}
		}
	}

	check(locales.SidebarCollapse(), locales.SidebarFilter(), locales.SidebarSearch(), locales.NewSession())
	if err := tt.Click(locales.SidebarCollapse()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	check(locales.SidebarExpand())
}
