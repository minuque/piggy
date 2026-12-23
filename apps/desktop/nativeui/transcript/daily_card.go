package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewDailyFooter(st *State, key string, entry *session.ToolCallEntry) {
	subject, ok := session.DailyOf(entry)
	if !ok || st.OnOpenDaily == nil {
		return
	}
	ui.Row().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2, theme.Space3),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSubtle),
	).Children(func() {
		kit.SmallButton(kit.ButtonSecondary, locales.DailyOpenNote()).
			Key("daily-open:" + key).
			OnClick(func() { st.OnOpenDaily(subject.Date) })
	})
}
