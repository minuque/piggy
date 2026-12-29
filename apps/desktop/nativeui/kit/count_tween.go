package kit

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	countTweenDuration = 400 * time.Millisecond
	countTweenInterval = 16 * time.Millisecond
)

func CountTween(source func() int) func() int {
	c := ui.Current()
	initial := ui.Untrack(source)
	shown := ui.NewSignal(initial)
	last := initial
	var cancel func()

	stopTimer := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}

	initialized := false
	ui.Watch(source, func(target, prev int) {
		if !initialized {
			initialized = true
			if target != shown.Peek() {
				last = target
				shown.Set(target)
			}
			return
		}
		if target == prev {
			return
		}
		stopTimer()
		from := last
		if reduceMotion() || c == nil || from == target {
			last = target
			shown.Set(target)
			return
		}
		start := c.Now()
		delta := float64(target - from)
		var step func()
		step = func() {
			cancel = nil
			t := float64(c.Now().Sub(start)) / float64(countTweenDuration)
			if t >= 1 {
				last = target
				shown.Set(target)
				return
			}
			if t < 0 {
				t = 0
			}
			inv := 1 - t
			ease := 1 - inv*inv*inv
			next := from + int(math.Round(delta*ease))
			last = next
			shown.Set(next)
			cancel = c.After(countTweenInterval, step)
		}
		cancel = c.After(countTweenInterval, step)
	})
	ui.OnCleanup(stopTimer)
	return shown.Get
}
