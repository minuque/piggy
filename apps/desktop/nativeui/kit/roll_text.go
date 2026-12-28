package kit

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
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

var rollWidth = ui.Animate(&ui.Transition{Width: true})

func RollText[V ui.StringValue, L ui.BoolValue](text V, live L, attrs ...style.Attr) ui.Element {
	return ShimmerRow(live, func() {
		RollingText(text, attrs...)
	}, style.MinWidth(0))
}

func RollingText[V ui.StringValue](text V, attrs ...style.Attr) ui.Element {
	return ui.Text(text).Style(attrs...).ContentTransition(ui.ContentTransition{Numeric: true})
}

func WidthTransition() style.Attr {
	return rollWidth
}

func ShimmerRow[L ui.BoolValue](live L, content func(), attrs ...style.Attr) ui.Element {
	return ShimmerLayers(live, func(bool) { content() }, attrs...)
}

func ShimmerLayers[L ui.BoolValue](live L, content func(masked bool), attrs ...style.Attr) ui.Element {
	z := ui.ZStack().Style(style.Justify(style.Start)).Style(attrs...)
	z.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Style(attrs...).Children(func() { content(false) })
		ui.Show(live, func() {
			shine := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Style(attrs...).Style(style.TextColor(style.Palette.Text))
			shine.Children(func() { content(true) })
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
		stops[i] = ui.GradientStop{Color: theme.Black.Alpha(alpha(x)), At: x}
	}
	return ui.LinearGradient{Angle: 90, Stops: stops}
}
