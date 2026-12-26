package sidebar

import (
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func clippedText(text string, attrs ...style.Attr) {
	kit.CutTip(ui.Text(text).Style(append([]style.Attr{style.Grow(1), style.MinWidth(0), style.SingleLine(true)}, attrs...)...))
}

func clippedTitle(st *State, id, fallback string, attrs ...style.Attr) {
	kit.CutTip(kit.RollText(func() string { return st.TitleText(id, fallback) }, func() bool { return st.TitleFlashing(id) }, append([]style.Attr{style.MinWidth(0), style.SingleLine(true)}, attrs...)...).
		Style(style.Grow(1)))
}

func renameableTitle(ts *theme.ThemeState, st *State, hub *session.Hub, id string, height float32, title func()) {
	ui.Show(func() bool { return st.RenamingSessionID.Get() == id }, func() {
		commit := func() {
			if st.RenamingSessionID.Peek() != id {
				return
			}
			name := st.RenameDraft.Peek()
			st.RenamingSessionID.Set("")
			hub.RenameSession(id, name)
		}
		cancel := func() {
			if st.RenamingSessionID.Peek() == id {
				st.RenamingSessionID.Set("")
			}
		}
		inp := kit.TextInput(st.RenameDraft).
			Placeholder(locales.RenamePlaceholder()).
			OnSubmit(commit).
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					cancel()
					return true
				}
				return false
			})
		inp.Style(
			style.Grow(1),
			style.MinWidth(0),
			style.Height(height),
			style.Padding(0, theme.Space2),
			style.Radius(theme.RadiusSM),
			style.FontSize(func() float32 { return bodyFontSize(ts) }),
			style.Background(style.Palette.Background),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Accent),
		)
		inp.Key("rename-input:" + id)
		inp.Label(locales.CommonRename())
		inp.SetTextSelection(0, utf8.RuneCountInString(st.RenameDraft.Peek()))
		inp.AutoFocus()
		inp.OnFocusLeave(commit)
	}, title)
}

func trailing(children func()) {
	ui.Row().Style(style.NoShrink(true), style.Gap(theme.Space1), style.Align(style.Center)).Children(children)
}
