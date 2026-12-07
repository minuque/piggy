package transcript

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const wheelGlideDuration = 150 * time.Millisecond

type smoothWheel struct {
	active bool
	start  time.Time
	total  float32
	done   float32
	loop   *ui.FrameLoop
}

func attachSmoothWheel(c *ui.Context, list *ui.ListElement[*RowSlot, string]) func() {
	sw := &smoothWheel{}
	sw.loop = ui.OnFrame(func(f ui.Frame) bool {
		if !sw.active || !list.Valid() {
			sw.active = false
			return false
		}
		p := float32(1)
		if el := f.Now.Sub(sw.start); el < wheelGlideDuration {
			if el < 0 {
				el = 0
			}
			p = float32(el) / float32(wheelGlideDuration)
			inv := 1 - p
			p = 1 - inv*inv*inv
		}
		want := sw.total * p
		step := want - sw.done
		sw.done = want
		moved := step == 0 || list.ScrollBy(step)
		if p >= 1 || !moved {
			sw.active = false
			sw.total = 0
			sw.done = 0
			return false
		}
		return true
	})
	sw.loop.Stop()

	stop := func() {
		sw.active = false
		sw.total = 0
		sw.done = 0
		sw.loop.Stop()
	}

	list.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY == 0 || ev.Mods&ui.Shift != 0 {
			return false
		}
		if ev.Precise || c.Preferences().ReduceMotion {
			stop()
			return list.ScrollBy(ev.DY)
		}
		if !sw.active && ev.DY > 0 && list.AtEnd() {
			return false
		}
		rem := sw.total - sw.done
		if !sw.active || rem*ev.DY < 0 {
			rem = 0
		}
		sw.total = rem + ev.DY
		sw.done = 0
		sw.start = c.Now()
		sw.active = true
		sw.loop.Start()
		return true
	})

	return stop
}
