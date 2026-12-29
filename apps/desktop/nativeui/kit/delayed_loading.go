package kit

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	loadingRevealDelay = 300 * time.Millisecond
	loadingMinHold     = 500 * time.Millisecond
)

func DelayedLoading(loading func() bool) ui.Reader[bool] {
	return delayedLoadingWith(loading, loadingRevealDelay, loadingMinHold)
}

func delayedLoadingWith(loading func() bool, revealDelay, minHold time.Duration) ui.Reader[bool] {
	c := ui.Current()
	shown := ui.NewSignal(false)
	var shownAt time.Time
	var cancel func()
	now := func() time.Time {
		if c != nil {
			return c.Now()
		}
		return time.Now()
	}
	stopTimer := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	schedule := func(d time.Duration, fn func()) {
		stopTimer()
		if c == nil || d <= 0 {
			fn()
			return
		}
		cancel = c.After(d, func() {
			cancel = nil
			fn()
		})
	}
	sync := func(busy bool) {
		if busy {
			if shown.Peek() {
				stopTimer()
				return
			}
			schedule(revealDelay, func() {
				if ui.Untrack(loading) {
					shownAt = now()
					shown.Set(true)
				}
			})
			return
		}
		if !shown.Peek() {
			stopTimer()
			return
		}
		remain := minHold - now().Sub(shownAt)
		if remain <= 0 {
			stopTimer()
			shown.Set(false)
			return
		}
		schedule(remain, func() {
			if !ui.Untrack(loading) {
				shown.Set(false)
			}
		})
	}
	ui.Watch(loading, func(busy, _ bool) { sync(busy) })
	if ui.Untrack(loading) {
		sync(true)
	}
	ui.OnCleanup(stopTimer)
	return shown
}
