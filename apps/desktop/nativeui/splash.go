package nativeui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	splashEnter      = 300 * time.Millisecond
	splashHistoryCap = 800 * time.Millisecond
	splashCap        = 15 * time.Second
)

var splashTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}

type splashState struct {
	ready      *ui.Signal[bool]
	failed     *ui.Signal[bool]
	done       bool
	historyCap *time.Timer
}

func newSplashState(enabled bool) *splashState {
	return &splashState{ready: ui.NewSignal(false), failed: ui.NewSignal(false), done: !enabled}
}

func (sp *splashState) finish(failed bool) {
	if sp.done {
		return
	}
	sp.done = true
	if sp.historyCap != nil {
		sp.historyCap.Stop()
	}
	if failed {
		sp.failed.Set(true)
		return
	}
	sp.ready.Set(true)
}

func (w *Workbench) syncSplash() {
	sp := w.splash
	if sp.done {
		return
	}
	h := w.hub
	if h.ConnError != "" {
		sp.finish(true)
		return
	}
	if !h.Connected {
		return
	}
	if b := h.PeekBucket(h.ActiveSessionID); h.ActiveSessionID == "" || b == nil || b.HistoryReady || b.HistoryFailed {
		sp.finish(false)
		return
	}
	if sp.historyCap == nil {
		sp.historyCap = time.AfterFunc(splashHistoryCap, func() { w.runUI(func() { sp.finish(false) }) })
	}
}

func (w *Workbench) viewSplash() {
	sp := w.splash
	w.syncSplash()
	if sp.done {
		return
	}
	entered := ui.NewSignal(false)
	shown := time.AfterFunc(splashEnter, func() { w.runUI(func() { entered.Set(true) }) })
	limit := time.AfterFunc(splashCap, func() { w.runUI(func() { sp.finish(false) }) })
	ui.OnCleanup(func() {
		shown.Stop()
		limit.Stop()
	})
	enter := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: splashEnter, Value: 1, Ease: ui.EaseOut}})
	bar := ui.Current().TitleBar()
	win := *w.window
	win.AlwaysOnTop = nil
	win.SetAlwaysOnTop = nil

	ui.Show(func() bool { return !sp.failed.Get() && !(sp.ready.Get() && entered.Get()) }, func() {
		ui.Overlay(func() {
			ui.Box().Key("splash").Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(s.Palette.Background),
				ui.Animate(splashTx),
				s.Exit(s.Opacity(0)),
			).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					theme.AppLogo(112).Style(
						s.Opacity(enter.Get),
						s.Y(func() float32 { return 8 * (1 - enter.Get()) }),
						s.Scale(func() float32 { return 0.92 + 0.08*enter.Get() }),
					)
				})
				ui.Row().Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0),
					s.Height(func() s.Length { return s.Px(max(bar.Get().Height, float32(42))) }),
					s.Padding(func() s.Edges { return s.Pad(0, bar.Get().Right+16, 0, 16) }),
					s.Align(s.Center),
				).DragWindow().Children(func() {
					ui.Spacer()
					kit.WindowControls(&win)
				})
			})
		})
	})
}
