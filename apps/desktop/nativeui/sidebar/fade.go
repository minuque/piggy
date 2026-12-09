package sidebar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	trailingFade  = 40
	trailingSolid = 8
)

func rowBg(hovered *ui.Signal[bool], isActive func() bool, draft bool) func() style.Color {
	if draft {
		overSelected := theme.WarningSubtle.Over(theme.SelectedBg)
		overSidebar := theme.WarningSubtle.Over(theme.SidebarBg)
		return func() style.Color {
			if isActive() {
				return overSelected
			}
			return overSidebar
		}
	}
	return func() style.Color {
		switch {
		case hovered.Get():
			return theme.HoverBg
		case isActive():
			return theme.SelectedBg
		}
		return theme.SidebarBg
	}
}

func clippedText(text string, attrs ...style.Attr) {
	ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.Clip)).Children(func() {
		ui.Text(text).Style(append([]style.Attr{style.NoWrap(true), style.NoShrink(true)}, attrs...)...)
	})
}

func fadeTrailing(bg func() style.Color, right float32, children func()) {
	el := ui.Row().Style(
		style.Position(style.Absolute),
		style.Right(right),
		style.Top(0),
		style.Bottom(0),
		style.Padding(0, 0, 0, trailingFade+trailingSolid),
		style.Gap(4),
		style.Align(style.Center),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		c := bg()
		p.FillGradient(r, ui.LinearGradient{Angle: 90, From: c.Alpha(0), To: c, End: min(1, trailingFade/max(r.W, 1))}, 0)
	})
	ui.Effect(func() {
		bg()
		el.Repaint()
	})
	el.Children(children)
}
