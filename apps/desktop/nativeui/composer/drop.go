package composer

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const dropBlur = 6

var dropVeil = theme.SurfaceCard.Alpha(0.55)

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
		s.BorderColor(func() s.Color {
			if active() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}),
	)
}

func viewDropVeil(act Actions, active func() bool, radius float32, stacked bool) {
	ui.Show(active, func() {
		ui.Box().Key("composer-drop").IgnoreInput(true).Style(
			s.Position(s.Absolute),
			s.Left(0),
			s.Top(0),
			s.Right(0),
			s.Bottom(0),
			s.Radius(radius),
			s.ZIndex(10),
		).Material(glass.Blur{Radius: dropBlur}).Children(func() {
			veil := ui.Row()
			if stacked {
				veil = ui.Column()
			}
			veil.Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Radius(radius),
				s.Background(dropVeil),
				s.Gap(6),
				s.Justify(s.Center),
				s.Align(s.Center),
			).Children(func() {
				ui.DynamicOn(act.sessionDragged, func(session bool) {
					icon, label := "paperclip", locales.ComposerDropFiles()
					if session {
						icon, label = "message-square", locales.ComposerDropSession()
					}
					theme.StaticIcon(icon, 20, s.Palette.Accent)
					ui.Text(label).Style(s.FontSize(13), s.TextColor(s.Palette.Text), s.MaxLines(1))
				})
			})
		})
	})
}
