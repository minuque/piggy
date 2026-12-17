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

const trailingFade = 24

var fadeInk = style.Hex("#000000")

func fadeEnd(el ui.Element) ui.Element {
	size := el.Size()
	ui.Effect(func() {
		w := max(size.Get().Width, 1)
		el.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 90, From: fadeInk, To: style.Transparent, Start: max(0, 1-trailingFade/w), End: 1}})
	})
	return el
}

func clippedText(text string, attrs ...style.Attr) {
	fadeEnd(ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX))).Children(func() {
		ui.Text(text).Style(append([]style.Attr{style.NoWrap(true), style.NoShrink(true)}, attrs...)...)
	})
}

func clippedTitle(st *State, id, fallback string, attrs ...style.Attr) {
	fadeEnd(ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Overflow(style.ClipX))).Children(func() {
		kit.RollText(func() string { return st.TitleText(id, fallback) }, func() bool { return st.TitleFlashing(id) }, append([]style.Attr{style.NoWrap(true), style.NoShrink(true)}, attrs...)...)
	})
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
		inp := ui.TextInput(st.RenameDraft).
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
			style.Padding(0, 6),
			style.Radius(6),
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
	ui.Row().Style(style.NoShrink(true), style.Gap(4), style.Align(style.Center)).Children(children)
}
