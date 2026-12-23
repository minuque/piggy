package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewOpenSubagent(st *State, key string, subject session.SubagentSubject, attrs ...style.Attr) {
	if st.FindSubagent == nil {
		return
	}
	viewOpenSession(st, "subagent-open:"+key, locales.SubagentOpen, func() string { return st.FindSubagent(subject) }, attrs...)
}

func viewOpenSession(st *State, key string, label func() string, find func() string, attrs ...style.Attr) {
	if st.OnOpenSession == nil {
		return
	}
	ui.DynamicOn(find, func(id string) {
		if id == "" {
			return
		}
		ui.Row().Style(style.Width(style.Fill)).Style(attrs...).Children(func() {
			kit.SmallButton(kit.ButtonSecondary, label()).
				Key(key).
				OnClick(func() { st.OnOpenSession(id) })
		})
	})
}

func viewSubagentFooter(st *State, key string, entry *session.ToolCallEntry) {
	subject, ok := session.SubagentOf(entry)
	if !ok {
		return
	}
	viewOpenSubagent(st, key, subject,
		style.Padding(theme.Space2, theme.Space3),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSubtle),
	)
}
