package settings

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	expandPanelTx   = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
	expandChevronTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}
	drillPageTx     = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}
)

const drillPageShift float32 = 24

func drillPage(key string, side float32, enter bool, children func()) {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		ui.Animate(drillPageTx),
		s.Exit(s.Opacity(0), s.X(side*drillPageShift)),
	}
	if enter {
		attrs = append(attrs, s.Enter(s.Opacity(0), s.X(side*drillPageShift)))
	}
	ui.Box().Key(key).Style(s.Of(attrs...)).Children(children)
}

func expandPanelMotion() s.Attr {
	return s.Of(
		ui.Animate(expandPanelTx),
		s.Enter(s.Collapse(true), s.Opacity(0)),
		s.Exit(s.Collapse(true), s.Opacity(0)),
	)
}

func expandChevron(trigger ui.Element, open func() bool, size float32) ui.Element {
	return theme.StaticIconFor(trigger, "chevron-right", size, s.Palette.TextMuted, s.Palette.Text).Style(
		ui.Animate(expandChevronTx),
		s.Dynamic(func() s.Attr {
			if open() {
				return s.Rotate(90)
			}
			return s.Rotate(0)
		}),
	)
}
