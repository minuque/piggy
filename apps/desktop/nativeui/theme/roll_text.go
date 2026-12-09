package theme

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	shimmerCycle    = 3400 * time.Millisecond
	shimmerHalfBand = 0.36
)

var shimmerFrames = []ui.Keyframe{
	{Value: 0},
	{At: shimmerCycle * 15 / 100, Value: 0},
	{At: shimmerCycle * 85 / 100, Value: 1, Ease: ui.CubicBezier(0.714, 0.121, 0.211, 0.888)},
	{At: shimmerCycle, Value: 1},
}

func RollText[V ui.StringValue, L ui.BoolValue](text V, live L, attrs ...style.Attr) ui.Element {
	z := ui.ZStack().Style(style.MinWidth(0), style.Justify(style.Start))
	z.Children(func() {
		ui.Text(text).Style(attrs...).ContentTransition(ui.ContentTransition{Numeric: true})
		ui.Show(live, func() {
			shine := ui.Text(text).Style(attrs...).Style(style.TextColor(style.Palette.Text))
			sweep := ui.Keyframes(shimmerFrames, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			ui.Effect(func() {
				shine.Mask(ui.Mask{Image: shimmerBand(sweep.Get())})
			})
		})
	})
	return z
}

func shimmerBand(progress float32) ui.LinearGradient {
	center := -0.5 + 2*progress
	alpha := func(x float32) float32 {
		return max(0, 1-float32(math.Abs(float64(x-center)))/shimmerHalfBand)
	}
	at := []float32{0, 1}
	for _, x := range []float32{center - shimmerHalfBand, center, center + shimmerHalfBand} {
		if x > 0 && x < 1 {
			at = append(at, x)
		}
	}
	slices.Sort(at)
	stops := make([]ui.GradientStop, len(at))
	for i, x := range at {
		stops[i] = ui.GradientStop{Color: style.RGBA(0, 0, 0, alpha(x)), At: x}
	}
	return ui.LinearGradient{Angle: 90, Stops: stops}
}
