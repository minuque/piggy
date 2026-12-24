package composer

import (
	"strings"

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

func viewShellLead() {
	ui.Box().Key("shell-lead").Style(
		s.Width(theme.ControlLG),
		s.Height(theme.ControlLG),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		theme.StaticIcon("terminal", 16, theme.Cyan)
	})
}

func keyBadge(label string) {
	ui.Box().Style(
		s.Padding(0, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
		s.NoShrink(true),
	).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
}

func stripShellPrefix(draft string) (rest string, double bool, ok bool) {
	trimmed := strings.TrimLeft(draft, " \t")
	lead := draft[:len(draft)-len(trimmed)]
	for _, bang := range []string{"!", "！"} {
		if after, found := strings.CutPrefix(trimmed, bang); found {
			for _, bang2 := range []string{"!", "！"} {
				if after2, found2 := strings.CutPrefix(after, bang2); found2 {
					return lead + after2, true, true
				}
			}
			return lead + after, false, true
		}
	}
	return draft, false, false
}

func toggleShellExclude(ts *theme.ThemeState, st *State, hub *session.Hub) {
	rest, double, ok := stripShellPrefix(st.Draft())
	if !ok {
		return
	}
	prefix := "!!"
	if double {
		prefix = "!"
	}
	setDraft(ts, st, hub, prefix+rest)
	st.FocusEnd()
}

func exitShellMode(ts *theme.ThemeState, st *State, hub *session.Hub) bool {
	rest, _, ok := stripShellPrefix(st.Draft())
	if !ok {
		return false
	}
	rest = strings.TrimPrefix(rest, " ")
	setDraft(ts, st, hub, rest)
	st.FocusEnd()
	return true
}

func viewShellFooterHints(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Row().Key("shell-hints").Style(s.Gap(theme.Space3), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		toggle := ui.ButtonBase().Key("shell-toggle").
			Label(func() string {
				if st.ShellExcluded() {
					return locales.ComposerShellLocalOnly()
				}
				return locales.ComposerShellSendToModel()
			}).
			Style(
				s.Height(theme.ControlMD),
				s.Padding(0, theme.Space1),
				s.Gap(theme.Space1),
				s.Radius(theme.RadiusSM),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				toggleShellExclude(ts, st, hub)
			})
		toggle.Children(func() {
			ui.Text(func() string {
				if st.ShellExcluded() {
					return locales.ComposerShellLocalOnly()
				}
				return locales.ComposerShellSendToModel()
			}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			keyBadge("!")
		})

		exit := ui.ButtonBase().Key("shell-exit").
			Label(locales.ComposerShellExit()).
			Style(
				s.Height(theme.ControlMD),
				s.Padding(0, theme.Space1),
				s.Gap(theme.Space1),
				s.Radius(theme.RadiusSM),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				exitShellMode(ts, st, hub)
			})
		exit.Children(func() {
			ui.Text(locales.ComposerShellExit()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			keyBadge("Esc")
		})
	})
}
