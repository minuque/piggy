package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewOpenPeer(st *State, key string, subject session.PeerSubject, attrs ...style.Attr) {
	if st.FindPeer == nil {
		return
	}
	viewOpenSession(st, "peer-open:"+key, locales.PeerOpen, func() string { return st.FindPeer(subject) }, attrs...)
}

func viewPeerFooter(st *State, key string, entry *session.ToolCallEntry) {
	subject, ok := session.PeerOf(entry)
	if !ok {
		return
	}
	viewOpenPeer(st, key, subject,
		style.Padding(theme.Space2, theme.Space3),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSubtle),
	)
}
