package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewOpenTerminal(st *State, key string, entry *session.ToolCallEntry) {
	subject, ok := session.TerminalOf(entry)
	if !ok || subject.TerminalID == "" || st.HasTerminal == nil || st.OnOpenTerminal == nil {
		return
	}
	id := subject.TerminalID
	ui.Show(func() bool { return st.HasTerminal(id) }, func() {
		viewAccordionRule()
		ui.Row().Style(style.Width(style.Fill), style.Padding(theme.Space2, theme.Space3)).Children(func() {
			kit.SmallButton(kit.ButtonSecondary, locales.TerminalOpenPanel()).
				Key("term-open:" + key).
				OnClick(func() { st.OnOpenTerminal(id) })
		})
	})
}
