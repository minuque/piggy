package kit

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type CiteDrag struct {
	Icon      string
	Hint      string
	SessionID string
	Cite      func(CiteDest)
}

type CiteDrags struct {
	now *ui.Signal[*CiteDrag]
}

func NewCiteDrags() *CiteDrags {
	return &CiteDrags{now: ui.NewSignal[*CiteDrag](nil)}
}

func (d *CiteDrags) Begin(drag *CiteDrag) {
	if d == nil {
		return
	}
	d.now.Set(drag)
}

func (d *CiteDrags) End() {
	if d != nil {
		d.now.Set(nil)
	}
}

func (d *CiteDrags) Follow(el ui.Element, drag func() *CiteDrag) ui.Element {
	if d == nil || drag == nil {
		return el
	}
	return el.OnDragging(func(on bool) {
		if on {
			d.Begin(drag())
			return
		}
		d.End()
	})
}

func (d *CiteDrags) Source(el ui.Element, radius float32, drag func() *CiteDrag) ui.Element {
	if d == nil || drag == nil {
		return el
	}
	return d.Follow(theme.DragLift(el, radius).DragFrom(func() any {
		if c := drag(); c != nil {
			return c
		}
		return nil
	}), drag)
}

func (d *CiteDrags) Current() *CiteDrag { return d.now.Get() }
