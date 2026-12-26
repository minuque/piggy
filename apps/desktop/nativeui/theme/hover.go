package theme

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type hoverListener struct{ fn func(in bool) }

var hoverListeners = map[ui.Element][]*hoverListener{}

func OnHover(trigger ui.Element, fn func(in bool)) ui.Element {
	l := &hoverListener{fn}
	hoverListeners[trigger] = append(hoverListeners[trigger], l)
	ui.OnCleanup(func() {
		rest := slices.DeleteFunc(slices.Clone(hoverListeners[trigger]), func(o *hoverListener) bool { return o == l })
		if len(rest) == 0 {
			delete(hoverListeners, trigger)
			return
		}
		hoverListeners[trigger] = rest
	})
	return trigger.OnHover(func(in bool) {
		for _, l := range hoverListeners[trigger] {
			l.fn(in)
		}
	})
}
