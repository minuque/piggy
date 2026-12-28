package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func RefreshTag(tag func(), label, tip string, busy func() bool, onClick func()) ui.Element {
	btn := ui.ButtonBase().Group().Label(label).Tooltip(tip).Disabled(busy).Style(
		s.NoShrink(true),
		s.Radius(theme.RadiusXS),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick)
	return btn.Children(func() {
		ui.Box().Style(
			s.Opacity(func() float32 {
				if busy() || btn.Focused() {
					return 0
				}
				return 1
			}),
			s.GroupHover(s.Opacity(0)),
		).Children(tag)
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.Right(0),
			s.Bottom(0),
			s.Left(0),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Opacity(func() float32 {
				if busy() || btn.Focused() {
					return 1
				}
				return 0
			}),
			s.GroupHover(s.Opacity(1)),
		).Children(func() {
			spinningReloadGlyph(theme.IconMD, s.Palette.Text, busy).Style(theme.TextIcon(theme.TextSM))
		})
	})
}

func CornerRefreshButton(label string, busy func() bool, onClick func()) ui.Element {
	return ui.ButtonBase().Label(label).Tooltip(label).Disabled(busy).Style(
		s.Position(s.Absolute),
		s.Top(-7),
		s.Right(-7),
		s.Width(20),
		s.Height(20),
		s.Radius(theme.RadiusLG),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Cursor(s.CursorPointer),
		s.Opacity(func() float32 {
			if busy() {
				return 1
			}
			return 0
		}),
		s.GroupHover(s.Opacity(1)),
		s.FocusWithin(s.Opacity(1)),
	).OnClick(onClick).Children(func() {
		spinningReloadGlyph(theme.IconSM, s.Palette.Text, busy)
	})
}
