package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const noteEditorWidth = 340

type NoteEditorSpec struct {
	Key         string
	Label       func() string
	Placeholder func() string
	Header      func()
	SubmitOnly  bool
	Open        *ui.Signal[bool]
	Text        *ui.Signal[string]
	Place       ui.Placement
	Fits        func(string) bool
	Save        func(send bool)
	Cancel      func()
	Dismiss     func()
}

func NoteEditor(ts *theme.ThemeState, anchor ui.Element, spec NoteEditorSpec) {
	settled := true
	tooLong := func() bool { return !spec.Fits(spec.Text.Get()) }
	settle := func(fn func()) {
		settled = true
		spec.Open.Set(false)
		fn()
	}
	cancel := func() { settle(spec.Cancel) }
	save := func(send bool) {
		if spec.Fits(spec.Text.Peek()) {
			settle(func() { spec.Save(send) })
		}
	}
	key := spec.Key
	if key == "" {
		key = "note-editor"
	}
	label := spec.Label
	if label == nil {
		label = locales.NoteAdd
	}
	placeholder := spec.Placeholder
	if placeholder == nil {
		placeholder = locales.NotePlaceholder
	}
	ui.Watch(spec.Open.Get, func(open, _ bool) {
		switch {
		case open:
			settled = false
		case settled:
		case !spec.Fits(spec.Text.Peek()):
			spec.Open.Set(true)
		default:
			spec.Dismiss()
		}
	})
	ui.PopoverBase(anchor, spec.Open, func(panel ui.Element) {
		panel.Key(key).Label(label).Style(
			theme.PopoverSurface(),
			s.Width(noteEditorWidth),
			s.Padding(theme.Space2),
			s.Gap(theme.Space2),
			PopoverMotion(spec.Place.Side),
		)
		panel.Children(func() {
			if spec.Header != nil {
				spec.Header()
			}
			area := TextArea(spec.Text).Lines(2, 8).Placeholder(placeholder)
			area.OnTextKey(func(k ui.TextKey) bool {
				if area.Composing() {
					return false
				}
				switch {
				case k.Key == ui.KeyEscape && k.Mods == 0:
					cancel()
				case !spec.SubmitOnly && k.Key == ui.KeyEnter && k.Mods == 0:
					save(false)
				case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
					save(true)
				default:
					return false
				}
				return true
			})
			area.Key("note-text").Label(placeholder).Style(
				s.Width(s.Fill),
				s.MinHeight(0),
				s.Padding(theme.Space1),
				s.FontSize(ts.UISize),
				s.Background(s.Transparent),
				s.BorderWidth(0),
			)
			area.AutoFocus()
			ui.Show(tooLong, func() {
				ui.Text(locales.NoteTooLong()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Justify(s.End)).Children(func() {
				SmallGhostButton(locales.CommonCancel()).Key("note-cancel").OnClick(cancel)
				if spec.SubmitOnly {
					send := SmallButton(ButtonPrimary, locales.NoteSend()).Key("note-send").Disabled(tooLong).OnClick(func() { save(true) })
					theme.ShortcutTooltip(ts, send, locales.NoteSend, FixedKeyHint("ctrl+enter"))
					return
				}
				insert := SmallButton(ButtonSecondary, locales.CommonSave()).Key("note-save").Disabled(tooLong).OnClick(func() { save(false) })
				theme.ShortcutTooltip(ts, insert, locales.NoteInsert, FixedKeyHint("enter"))
				send := SmallButton(ButtonPrimary, locales.NoteSend()).Key("note-send").Disabled(tooLong).OnClick(func() { save(true) })
				theme.ShortcutTooltip(ts, send, locales.NoteSend, FixedKeyHint("ctrl+enter"))
			})
		})
	}, spec.Place)
}

func PointAnchor(root ui.Element, at func() ui.Point) ui.Element {
	return ui.Box().PassThrough(true).Style(
		s.Position(s.Absolute),
		s.Left(func() float32 { return at().X - ui.Untrack(root.Bounds).X }),
		s.Top(func() float32 { return at().Y - ui.Untrack(root.Bounds).Y }),
		s.Width(1),
		s.Height(1),
	)
}
