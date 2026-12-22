package splash

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	enterDelay   = theme.MotionSlow
	historyLimit = 800 * time.Millisecond
	showLimit    = 15 * time.Second
)

var exitTx = &ui.Transition{Animation: ui.Animation{Duration: theme.MotionBase, Ease: ui.EaseOut}}

type State struct {
	ready      *ui.Signal[bool]
	failed     *ui.Signal[bool]
	done       bool
	historyCap *time.Timer
}

func NewState(enabled bool) *State {
	return &State{ready: ui.NewSignal(false), failed: ui.NewSignal(false), done: !enabled}
}

func (sp *State) Finish(failed bool) {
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

func (sp *State) Sync(h *session.Hub, runUI func(func())) {
	if sp.done {
		return
	}
	if h.ConnError != "" {
		sp.Finish(true)
		return
	}
	if !h.Connected {
		return
	}
	if b := h.PeekBucket(h.ActiveSessionID); h.ActiveSessionID == "" || b == nil || b.HistoryReady || b.HistoryFailed {
		sp.Finish(false)
		return
	}
	if sp.historyCap == nil {
		sp.historyCap = time.AfterFunc(historyLimit, func() { runUI(func() { sp.Finish(false) }) })
	}
}

func View(sp *State, hub *session.Hub, win kit.WindowActions, runUI func(func())) {
	sp.Sync(hub, runUI)
	if sp.done {
		return
	}
	entered := ui.NewSignal(false)
	shown := time.AfterFunc(enterDelay, func() { runUI(func() { entered.Set(true) }) })
	limit := time.AfterFunc(showLimit, func() { runUI(func() { sp.Finish(false) }) })
	ui.OnCleanup(func() {
		shown.Stop()
		limit.Stop()
	})
	enter := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: enterDelay, Value: 1, Ease: ui.EaseOut}})
	bar := ui.Current().TitleBar()
	win.AlwaysOnTop = nil
	win.SetAlwaysOnTop = nil

	ui.Show(func() bool { return !sp.failed.Get() && !(sp.ready.Get() && entered.Get()) }, func() {
		ui.Overlay(func() {
			ui.Box().Key("splash").Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(s.Palette.Background),
				ui.Animate(exitTx),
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
					s.Padding(func() s.Edges { return s.Pad(0, bar.Get().Right+theme.Space4, 0, theme.Space4) }),
					s.Align(s.Center),
				).DragWindow().Children(func() {
					ui.Spacer()
					kit.WindowControls(&win)
				})
			})
		})
	})
}
