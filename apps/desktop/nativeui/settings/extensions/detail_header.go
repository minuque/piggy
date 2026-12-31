package extensions

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewDetailMeta(ts *theme.ThemeState, key, description, location, target string, openPath func(string)) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		if strings.TrimSpace(description) != "" {
			ui.Text(description).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.MaxLines(2))
		}
		ui.Spacer()
		if location != "" {
			viewDetailLocation(ts, key, location, target, openPath)
		}
	})
}

func viewDetailLocation(ts *theme.ThemeState, key, location, target string, openPath func(string)) {
	if target == "" || openPath == nil {
		kit.CutTip(ui.Text(location).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0)))
		return
	}
	shared.PathButton(key, "folder-open", location, func() { openPath(target) })
}
