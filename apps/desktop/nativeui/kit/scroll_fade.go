package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func ScrollFadeX(bg s.Color, content func()) {
	scroll := ui.NewScrollState()
	ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		view := ui.Row().
			TrackScroll(scroll).
			Scrollbars(false).
			Style(s.Width(s.Fill), s.Align(s.Center), s.Overflow(s.ScrollX))
		view.OnScroll(func(ev ui.ScrollEvent) bool {
			maxX := scroll.MaxX()
			if maxX <= 0.5 {
				return false
			}
			d := ev.DX
			if d == 0 {
				d = ev.DY
			}
			cur := scroll.X()
			next := min(max(cur+d, 0), maxX)
			if next == cur {
				return false
			}
			view.ScrollTo(next, 0)
			return true
		})
		view.Children(content)
		ui.Show(func() bool { return scroll.X() > 0.5 }, func() {
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Bottom(0),
				s.Left(0),
				s.Width(theme.Space6),
				ui.GradientFill(ui.LinearGradient{
					Angle: 90,
					From:  bg,
					To:    bg.Alpha(0),
				}),
			)
		})
		ui.Show(func() bool { return scroll.MaxX() > 0.5 && scroll.X() < scroll.MaxX()-0.5 }, func() {
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Bottom(0),
				s.Right(0),
				s.Width(theme.Space6),
				ui.GradientFill(ui.LinearGradient{
					Angle: 90,
					From:  bg.Alpha(0),
					To:    bg,
				}),
			)
		})
	})
}

func ScrollFadeY(maxHeight float32, bg s.Color, content func()) {
	ScrollFadeYWith(maxHeight, bg, nil, content)
}

func ScrollFadeYWith(maxHeight float32, bg s.Color, configure func(ui.Element), content func()) {
	scroll := ui.NewScrollState()
	ui.Box().Style(s.Width(s.Fill), s.MaxHeight(maxHeight)).Children(func() {
		sv := ui.ScrollView().
			TrackScroll(scroll).
			ScrollbarStyle(ui.ScrollbarStyle{MaxLengthRatio: 0.4}).
			Style(s.Width(s.Fill), s.MaxHeight(maxHeight))
		if configure != nil {
			configure(sv)
		}
		sv.Children(content)
		ui.Show(func() bool { return scroll.Y() > 0.5 }, func() {
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Left(0),
				s.Right(theme.ScrollTrack),
				s.Height(theme.Space7),
				ui.GradientFill(ui.LinearGradient{
					Angle: 180,
					From:  bg,
					To:    bg.Alpha(0),
				}),
			)
		})
		ui.Show(func() bool { return scroll.MaxY() > 0.5 && scroll.Y() < scroll.MaxY()-0.5 }, func() {
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute),
				s.Bottom(0),
				s.Left(0),
				s.Right(theme.ScrollTrack),
				s.Height(theme.Space7),
				ui.GradientFill(ui.LinearGradient{
					Angle: 180,
					From:  bg.Alpha(0),
					To:    bg,
				}),
			)
		})
	})
}
