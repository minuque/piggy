package shared

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestExpandPanelMotionAnimates(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(640)).Children(func() {
			ui.Show(open, func() {
				ui.Column().Style(s.Width(s.Fill), ExpandPanelMotion()).Children(func() {
					ui.Text("panel-body")
				})
			})
		})
	}, 760, 400)
	tt.Advance(250 * time.Millisecond)
	open.Set(true)
	tt.Advance(0)
	if !tt.Animating() {
		t.Fatal("expected expand panel to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("panel-body"); !ok {
		t.Fatal("expected panel content after expand")
	}
	open.Set(false)
	tt.Advance(0)
	if !tt.Animating() {
		t.Fatal("expected collapse to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("panel-body"); ok {
		t.Fatal("expected panel content to leave after collapse")
	}
}

func TestExpandChevronAnimates(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			btn := ui.ButtonBase().Key("chevron").Label("toggle").OnClick(func() { open.Set(!open.Peek()) })
			btn.Children(func() {
				ExpandChevron(btn, open.Get, 14)
			})
		})
	}, 300, 120)
	tt.Advance(250 * time.Millisecond)
	if err := tt.Click("toggle"); err != nil {
		t.Fatalf("click chevron: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("expected chevron rotation to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("expected chevron rotation to settle")
	}
}
