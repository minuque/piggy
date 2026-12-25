package composer

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (st *State) ShellMode() bool {
	if st.AnswerSig.Get().Key != "" || st.ReplyingSig.Get() {
		return false
	}
	_, _, ok := session.ParseShellLine(st.DraftSig.Get())
	return ok
}

func (st *State) ShellExcluded() bool {
	_, exclude, _ := session.ParseShellLine(st.DraftSig.Get())
	return exclude
}

func (st *State) setDoc(draft string) {
	st.shellBang = ""
	if rest, double, ok := stripShellPrefix(draft); ok && !st.ReplyingSig.Peek() {
		st.shellBang, draft = "!", rest
		if double {
			st.shellBang = "!!"
		}
	}
	st.Doc.SetText(st.draftText(draft))
}

func (st *State) absorbShellBang() {
	if st.shellBang == "!!" || st.ReplyingSig.Peek() {
		return
	}
	before := st.PlainDraft()
	if _, _, ok := stripShellPrefix(before); !ok {
		return
	}
	_, caret := st.Doc.Selection()
	text, chips := markChips(st.Doc.Text())
	st.setDoc(session.JoinDraftChips(st.shellBang+text.String(), chips))
	caret = max(0, caret-len([]rune(before))+st.Doc.Text().Len())
	st.Doc.SetSelection(caret, caret)
}

func leaveShellMode(ts *theme.ThemeState, st *State, hub *session.Hub, body string) {
	st.shellBang = ""
	text, chips := session.SplitDraftChips(body)
	st.Doc.SetText(st.chipText(richtext.NewText(text), chips))
	hub.Draft = st.Draft()
	st.DraftSig.Set(hub.Draft)
	st.CloseMenu()
	st.UpdateMultiline(ts, hub)
}

func dropShellBang(ts *theme.ThemeState, st *State, hub *session.Hub) bool {
	anchor, caret := st.Doc.Selection()
	if st.shellBang == "" || anchor != 0 || caret != 0 {
		return false
	}
	body := strings.TrimPrefix(st.Draft(), st.shellBang)
	if st.shellBang == "!!" {
		setDraft(ts, st, hub, "!"+body)
	} else {
		leaveShellMode(ts, st, hub, body)
	}
	st.Doc.SetSelection(0, 0)
	hub.SaveActiveToBucket()
	return true
}

func viewShellLead() {
	ui.Box().Key("shell-lead").Style(
		s.Width(theme.ControlLG),
		s.Height(theme.ControlLG),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		theme.StaticIcon("terminal", theme.IconLG, theme.Cyan)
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
	leaveShellMode(ts, st, hub, strings.TrimPrefix(rest, " "))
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
				s.Height(theme.ControlSM),
				s.Padding(0, theme.Space2),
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
			}).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.Show(func() bool { return !st.ShellExcluded() }, func() { keyBadge("!") })
		})

		exit := ui.ButtonBase().Key("shell-exit").
			Label(locales.ComposerShellExit()).
			Style(
				s.Height(theme.ControlSM),
				s.Padding(0, theme.Space2),
				s.Gap(theme.Space1),
				s.Radius(theme.RadiusSM),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
			exitShellMode(ts, st, hub)
		})
		exit.Children(func() {
			ui.Text(locales.ComposerShellExit()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			keyBadge("Esc")
		})
	})
}
