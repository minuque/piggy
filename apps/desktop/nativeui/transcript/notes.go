package transcript

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	noteEditorWidth = 340
	noteLineHeight  = 16
)

var fileLinkMarkdown = regexp.MustCompile(`\[(?:\\.|[^\]\\])*\]\(` + userPartScheme + `file:([^\s)]*)(?: "(?:\\.|[^"\\])*")?\)`)

type noteSelection struct {
	quote string
	el    ui.Element
	top   float32
}

func selectionMarkdown(parts []ui.SelectedText) string {
	return strings.TrimSpace(fileLinkMarkdown.ReplaceAllStringFunc(markdown.CopyMarkdown(parts), func(link string) string {
		path, err := url.QueryUnescape(fileLinkMarkdown.FindStringSubmatch(link)[1])
		if err != nil {
			return link
		}
		return inlineCode(path)
	}))
}

func (s *State) watchNoteSelection(root ui.Element) {
	root.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp && !ev.Canceled {
			x, y := root.LocalToWindow(ev.X, ev.Y)
			s.notePointer = ui.Point{X: x, Y: y}
		}
	})
	ui.Watch(func() string {
		if root.Selecting() {
			return ""
		}
		var key strings.Builder
		for _, p := range root.SelectedTexts() {
			if p.Start < p.End {
				fmt.Fprintf(&key, "%d:%d-%d ", p.Element.ID(), p.Start, p.End)
			}
		}
		return key.String()
	}, func(key, _ string) {
		if key == "" || s.CanAnnotate == nil || !s.CanAnnotate() {
			s.noteBarOpen.Set(false)
			return
		}
		parts := root.SelectedTexts()
		first, last := parts[0].Element.Bounds(), parts[len(parts)-1].Element.Bounds()
		s.noteSel = noteSelection{quote: selectionMarkdown(parts), el: parts[0].Element, top: first.Y}
		s.noteAt.Set(ui.Point{
			X: min(max(s.notePointer.X, first.X), first.X+first.W),
			Y: min(max(s.notePointer.Y, first.Y+min(first.H, noteLineHeight)), last.Y+last.H),
		})
		s.noteBarOpen.Set(s.noteSel.quote != "")
	})
	ui.AfterFrame(func() {
		if s.noteBarOpen.Peek() && (!s.noteSel.el.Valid() || s.noteSel.el.Bounds().Y != s.noteSel.top) {
			s.noteBarOpen.Set(false)
		}
	})
}

func (s *State) finishNote(send bool) {
	quote := s.noteSel.quote
	s.noteSel = noteSelection{}
	s.noteEditing.Set(false)
	if quote != "" && s.OnNote != nil {
		s.OnNote(quote, strings.TrimSpace(s.noteText.Peek()), send)
	}
}

func (s *State) cancelNote() {
	s.noteSel = noteSelection{}
	s.noteEditing.Set(false)
}

func viewNoteLayer(ts *theme.ThemeState, st *State, root ui.Element) {
	anchor := ui.Box().PassThrough(true).Style(
		style.Position(style.Absolute),
		style.Left(func() float32 { return st.noteAt.Get().X - ui.Untrack(root.Bounds).X }),
		style.Top(func() float32 { return st.noteAt.Get().Y - ui.Untrack(root.Bounds).Y }),
		style.Width(1),
		style.Height(1),
	)
	place := ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: theme.Space3}

	ui.PopoverBase(anchor, st.noteBarOpen, func(panel ui.Element) {
		panel.Key("note-bar").Style(theme.PopoverSurface(), style.Radius(theme.RadiusMD), style.Padding(theme.SpaceHalf), kit.PopoverMotion(ui.SideBottom))
		panel.Children(func() {
			kit.SmallGhostButton(locales.NoteAdd()).Key("note-add").OnClick(func() {
				st.noteText.Set("")
				st.noteBarOpen.Set(false)
				st.noteEditing.Set(true)
			})
		})
	}, place)

	ui.Watch(st.noteEditing.Get, func(open, _ bool) {
		if open || st.noteSel.quote == "" {
			return
		}
		if strings.TrimSpace(st.noteText.Peek()) == "" {
			st.cancelNote()
		} else {
			st.finishNote(false)
		}
	})
	ui.PopoverBase(anchor, st.noteEditing, func(panel ui.Element) {
		panel.Key("note-editor").Label(locales.NoteAdd()).Style(
			theme.PopoverSurface(),
			style.Width(noteEditorWidth),
			style.Padding(theme.Space2),
			style.Gap(theme.Space2),
			kit.PopoverMotion(ui.SideBottom),
		)
		panel.Children(func() { viewNoteEditor(ts, st) })
	}, place)
}

func viewNoteEditor(ts *theme.ThemeState, st *State) {
	area := ui.TextArea(st.noteText).Lines(2, 8).Placeholder(locales.NotePlaceholder())
	area.OnTextKey(func(k ui.TextKey) bool {
		if area.Composing() {
			return false
		}
		switch {
		case k.Key == ui.KeyEscape && k.Mods == 0:
			st.cancelNote()
		case k.Key == ui.KeyEnter && k.Mods == 0:
			st.finishNote(false)
		case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
			st.finishNote(true)
		default:
			return false
		}
		return true
	})
	area.Key("note-text").Label(locales.NotePlaceholder()).Style(
		style.Width(style.Fill),
		style.MinHeight(0),
		style.Padding(theme.Space1),
		style.FontSize(ts.UISize),
		style.Background(style.Transparent),
		style.BorderWidth(0),
	)
	area.AutoFocus()
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Justify(style.End)).Children(func() {
		insert := kit.SmallButton(kit.ButtonSecondary, locales.NoteInsert()).Key("note-insert").OnClick(func() { st.finishNote(false) })
		theme.ShortcutTooltip(ts, insert, locales.NoteInsert, kit.FixedKeyHint("enter"))
		send := kit.SmallButton(kit.ButtonPrimary, locales.NoteSend()).Key("note-send").OnClick(func() { st.finishNote(true) })
		theme.ShortcutTooltip(ts, send, locales.NoteSend, kit.FixedKeyHint("ctrl+enter"))
	})
}
