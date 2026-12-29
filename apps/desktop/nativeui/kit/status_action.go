package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func StatusAction(statusIcon string, statusColor s.Color, icon, label string, hover s.Color) ui.Element {
	var button ui.Element
	ui.Box().Style(theme.TextIcon(theme.TextMD), s.NoShrink(true)).Children(func() {
		status := ui.Box()
		button = ui.ButtonBase().Label(label).Tooltip(label).Style(
			s.Position(s.Absolute),
			s.Top(-theme.Space1),
			s.Right(-theme.Space1),
			s.Bottom(-theme.Space1),
			s.Left(-theme.Space1),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(theme.RadiusSM),
			s.Cursor(s.CursorPointer),
			s.Opacity(0),
			s.GroupHover(s.Opacity(1)),
			s.FocusWithin(s.Opacity(1)),
		)
		button.Children(func() {
			theme.StaticIconFor(button, icon, theme.IconMD, s.Palette.TextMuted, hover).Style(theme.TextIcon(theme.TextMD))
		})
		status.Style(
			s.Opacity(func() float32 {
				if button.Focused() {
					return 0
				}
				return 1
			}),
			s.GroupHover(s.Opacity(0)),
		).Children(func() {
			if statusIcon == "circle-dashed" {
				Spinner(theme.IconMD, statusColor).Style(theme.TextIcon(theme.TextMD))
			} else {
				theme.StaticIcon(statusIcon, theme.IconMD, statusColor).Style(theme.TextIcon(theme.TextMD))
			}
		})
	})
	return button
}
