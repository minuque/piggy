package composer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	dropVeil    = theme.SurfaceCard.Alpha(0.55)
	focusBorder = theme.BorderHex.Color().Mix(theme.TextMutedHex.Color(), 0.2)
)

func dropActive(st *State, act Actions, fileOver *ui.Signal[bool]) func() bool {
	return func() bool {
		return !st.DisabledSig.Get() && (fileOver.Get() || act.sessionDragged())
	}
}

func dropBorder(active func() bool) s.Attr {
	return s.Of(
		s.BorderWidth(1),
		s.BorderStyle(func() s.LineStyle {
			if active() {
				return s.Dashed
			}
			return s.Solid
		}),
		s.Dynamic(func() s.Attr {
			if active() {
				return s.BorderColor(s.Palette.Accent)
			}
			return s.Of(s.BorderColor(s.Palette.Border), s.FocusWithin(s.BorderColor(focusBorder)))
		}),
	)
}

func viewDropVeil(act Actions, active func() bool, radius func() float32, stacked func() bool) {
	ui.Show(active, func() {
		ui.DynamicOn(act.sessionDragged, func(session bool) {
			icon, label := "paperclip", locales.ComposerDropFiles()
			if session {
				icon, label = "message-square", locales.ComposerDropSession()
			}
			veil := ui.Box().Key("composer-drop").IgnoreInput(true).Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Top(0),
				s.Right(0),
				s.Bottom(0),
				s.ZIndex(10),
			)
			kit.DropHint(veil, kit.DropHintSpec{
				Icon:     icon,
				Label:    label,
				IconSize: 20,
				FontSize: 13,
				Radius:   radius(),
				Stacked:  stacked(),
				Veil:     func() s.Color { return dropVeil },
				IconCol:  func() s.Color { return s.Palette.Accent },
				TextCol:  func() s.Color { return s.Palette.Text },
			})
		})
	})
}
