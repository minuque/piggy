package genui

import (
	"errors"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var errUnknownType = errors.New("unknown element type")

func viewPlaceholder(c Context) {
	viewNotice("puzzle", locales.GenuiUnsupported(c.Element.Type), c.Element.Alt)
}

func viewNotice(icon, message, alt string) {
	ui.Row().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space3),
		style.Gap(theme.Space2),
		style.Align(style.Start),
		style.Radius(theme.RadiusSM),
		style.Background(theme.SurfaceCard),
	).Children(func() {
		theme.StaticIcon(icon, theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD), style.NoShrink(true))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.SpaceHalf)).Children(func() {
			ui.Text(message).Style(theme.Text(theme.TextMD), style.LineHeight(theme.LineCompact), style.TextColor(style.Palette.TextMuted))
			if alt != "" {
				ui.Text(alt).Selectable().Style(theme.Text(theme.TextMD), style.LineHeight(theme.LineCompact))
			}
		})
	})
}
