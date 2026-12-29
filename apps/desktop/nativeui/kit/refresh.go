package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func InlineRefreshButton(label, tip string, busy func() bool, onClick func()) ui.Element {
	if tip == "" {
		tip = label
	}
	btn := ui.ButtonBase().Label(label).Tooltip(tip).Disabled(busy).Style(
		s.Width(theme.ControlSM),
		s.Height(theme.ControlSM),
		s.Radius(theme.RadiusSM),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.NoShrink(true),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	).OnClick(onClick)
	return btn.Children(func() {
		ui.Show(busy, func() {
			Spinner(theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextSM))
		}, func() {
			theme.StaticIconFor(btn, "rotate-cw", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextSM))
		})
	})
}
