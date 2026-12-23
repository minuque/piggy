package sidebar

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) dailyOpen() bool {
	return s.DailyOpen != nil && s.DailyOpen()
}

func dailyLabel(b session.DailyBadge) string {
	parts := []string{locales.DailyTitle()}
	if b.TodoOpen > 0 {
		parts = append(parts, locales.DailyTodoOpen(b.TodoOpen))
	}
	if b.CommentOpen > 0 {
		parts = append(parts, locales.DailyCommentOpen(b.CommentOpen))
	}
	return strings.Join(parts, " · ")
}

func viewDailyEntry(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	label := func() string { return dailyLabel(st.DailySig.Get()) }
	row := viewNavEntry(ts, st, navEntry{
		key:    "daily-entry",
		icon:   "notebook-pen",
		title:  locales.DailyTitle(),
		label:  label,
		active: st.dailyOpen,
		onClick: func() {
			if act.OpenDaily != nil {
				act.OpenDaily()
			}
		},
		counts: func() {
			ui.DynamicOn(st.DailySig.Get, func(b session.DailyBadge) {
				if b.TodoOpen > 0 {
					viewNavCount(ts, "list-todo", style.Palette.TextMuted, b.TodoOpen)
				}
				if b.CommentOpen > 0 {
					viewNavCount(ts, "message-square", style.Palette.Warning, b.CommentOpen)
				}
			})
		},
	})
	theme.ShortcutTooltip(ts, row, label, kit.KeybindingHint(hub.KeyFor, "piggy.daily.toggle"))
}
