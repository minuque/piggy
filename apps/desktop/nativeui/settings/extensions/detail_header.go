package extensions

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewDetailMeta(ts *theme.ThemeState, key, description, location, target string, openPath func(string)) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.Wrap(true), s.NoShrink(true)).Children(func() {
		if strings.TrimSpace(description) != "" {
			ui.Text(description).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MaxWidth(s.Percent(100)), s.MaxLines(2))
		}
		if target == "" || openPath == nil {
			kit.CutTip(ui.Text(location).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0)))
			return
		}
		link := ui.ButtonBase().Key(key).Label(location).Style(
			s.MaxWidth(s.Percent(100)),
			s.Padding(theme.SpaceHalf, theme.Space1),
			s.Radius(theme.RadiusSM),
			s.Background(s.Transparent),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
			ui.Animate(kit.FadeTx),
		).OnClick(func() { openPath(target) })
		link.Children(func() {
			ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				kit.CutTip(ui.Text(location).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(theme.AccentInk), s.SingleLine(true), s.MinWidth(0)))
				theme.StaticIcon("folder-open", theme.IconSM, theme.AccentInk).Style(s.NoShrink(true))
			})
		})
	})
}
