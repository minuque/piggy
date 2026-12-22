package shared

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var drillPageTx = &ui.Transition{Animation: ui.Animation{Duration: theme.MotionBase, Ease: kit.ChatEase}, Opacity: true, Pose: true}

const drillPageShift float32 = 16

func DrillPage(key string, side float32, enter bool, children func()) {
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

func ExpandPanelMotion() s.Attr {
	return kit.CollapseMotion()
}

func ExpandChevron(trigger ui.Element, open func() bool, size float32) ui.Element {
	return kit.DisclosureChevron(trigger, open, size)
}
