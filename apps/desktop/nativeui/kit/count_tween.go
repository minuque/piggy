package kit

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

var countTween = ui.Animation{Duration: 400 * time.Millisecond, Ease: ui.EaseOut}

func CountTween(source func() int) func() int {
	shown := ui.AnimateTo(func() float32 { return float32(source()) }, countTween)
	return func() int { return int(math.Round(float64(shown.Get()))) }
}
