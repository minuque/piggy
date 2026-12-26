package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func schemeName(id string) string {
	switch id {
	case "winc-day":
		return locales.ThemeSchemeWincDay()
	case "winc-paper":
		return locales.ThemeSchemeWincPaper()
	case "sky":
		return locales.ThemeSchemeSky()
	case "paper":
		return locales.ThemeSchemePaper()
	case "vermilion":
		return locales.ThemeSchemeVermilion()
	case "mist":
		return locales.ThemeSchemeMist()
	case "veil-snow":
		return locales.ThemeSchemeVeilSnow()
	case "veil-linen":
		return locales.ThemeSchemeVeilLinen()
	case "winc-night":
		return locales.ThemeSchemeWincNight()
	case "winc-slate":
		return locales.ThemeSchemeWincSlate()
	case "ink":
		return locales.ThemeSchemeInk()
	case "ember":
		return locales.ThemeSchemeEmber()
	case "midnight":
		return locales.ThemeSchemeMidnight()
	case "dusk":
		return locales.ThemeSchemeDusk()
	case "veil-night":
		return locales.ThemeSchemeVeilNight()
	case "veil-umber":
		return locales.ThemeSchemeVeilUmber()
	default:
		return locales.ThemeSchemePiggy()
	}
}

func viewSchemeRow(key, title, hint string, dark bool, followsSystem func() bool, selected *ui.Signal[string], choose func(string)) {
	ui.Column().Key(key).Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space2)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
			ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium))
			ui.Show(followsSystem, func() {
				ui.Text(hint).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.RadioGroup(func() {
			for _, scheme := range theme.Schemes(dark) {
				viewSchemeChoice(key, scheme, selected, choose)
			}
		}).Label(title).Style(
			s.Width(s.Fill),
			s.Columns(s.RepeatAutoFill(s.Fr(1).Min(theme.PreviewMinCellWidth))),
			s.Gap(theme.Space2),
		)
	})
}

func viewSchemeChoice(key string, scheme theme.Scheme, selected *ui.Signal[string], choose func(string)) {
	name := schemeName(scheme.ID)
	cell := ui.RadioBase(selected, scheme.ID)
	cell.Key(key+":"+scheme.ID).Label(name).Group().Style(
		s.Direction(s.Vertical),
		s.MinWidth(0),
		s.Gap(theme.Space1),
		s.Align(s.Stretch),
		s.Radius(theme.RadiusLG),
		s.Cursor(s.CursorPointer),
	).OnChange(func() { choose(selected.Peek()) })
	cell.Children(func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Padding(theme.PreviewOutlineGap),
			s.BorderWidth(theme.PreviewOutline),
			s.Radius(theme.PreviewRadius+theme.PreviewOutline+theme.PreviewOutlineGap),
			s.Dynamic(func() s.Attr {
				if selected.Get() == scheme.ID {
					return s.BorderColor(s.Palette.Accent)
				}
				return s.Of(s.BorderColor(s.Transparent), s.GroupHover(s.BorderColor(s.Palette.Border)))
			}),
		).Children(func() {
			ui.Box().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Height(theme.PreviewHeight)).Draw(func(p *ui.Painter, r ui.Rect) {
				theme.DrawSchemePreview(p, r, scheme)
			})
		})
		ui.Text(name).Style(theme.Text(theme.TextSM), s.TextAlign(s.Center), s.MaxLines(1)).Unselectable()
	})
}
