package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func FloatingBar() style.Attr {
	return style.Of(
		style.Align(style.Center),
		style.Gap(theme.SpaceHalf),
		style.Padding(theme.Space1),
		style.Radius(theme.RadiusLG),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
	)
}

func FloatingBarDivider() {
	ui.Box().Style(style.Width(1), style.Height(theme.IconXL), style.Background(style.Palette.Border), style.NoShrink(true))
}

func PressedFill(on func() bool) style.Attr {
	return style.Background(func() style.Color {
		if on() {
			return theme.HoverBg
		}
		return style.Transparent
	})
}
