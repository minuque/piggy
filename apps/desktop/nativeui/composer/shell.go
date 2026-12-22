package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (st *State) ShellMode() bool {
	if st.AnswerSig.Get().Key != "" {
		return false
	}
	_, _, ok := session.ParseShellLine(st.DraftSig.Get())
	return ok
}

func (st *State) ShellExcluded() bool {
	_, exclude, _ := session.ParseShellLine(st.DraftSig.Get())
	return exclude
}

func viewShellChip(st *State) {
	ui.Show(st.ShellMode, func() {
		ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusLG), s.NoShrink(true), s.Background(theme.HoverBg)).Children(func() {
			theme.StaticIcon("terminal", 12, theme.Cyan)
			ui.Text(func() string {
				if st.ShellExcluded() {
					return locales.ShellModeExcluded()
				}
				return locales.ShellModeContext()
			}).Style(theme.Text(theme.TextSM), s.TextColor(theme.Cyan), s.SingleLine(true))
		})
	})
}
