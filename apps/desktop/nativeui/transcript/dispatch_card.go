package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewOpenDispatch(st *State, key string, subject session.DispatchSubject, attrs ...style.Attr) {
	if st.FindDispatch == nil {
		return
	}
	viewOpenSession(st, "dispatch-open:"+key, locales.DispatchOpenSession, func() string { return st.FindDispatch(subject) }, attrs...)
}

func viewDispatchFooter(st *State, key string, entry *session.ToolCallEntry) {
	subject, ok := session.DispatchOf(entry)
	if !ok {
		return
	}
	viewOpenDispatch(st, key, subject,
		style.Padding(theme.Space2, theme.Space3),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSubtle),
	)
}
