package kit

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var segmentTransition = &ui.Transition{
	Animation: ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut},
	Colors:    true,
	Shadow:    true,
}

func Segmented(selected *ui.Signal[int], labels ...string) *ui.ChoiceElement {
	seg := ui.Segmented(selected, labels...)
	for i := range labels {
		seg.Choice(i).Style(ui.Animate(segmentTransition))
	}
	return seg
}
