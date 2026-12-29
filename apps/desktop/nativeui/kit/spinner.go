package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	spinnerPeriod      = 900.0
	spinnerInterval    = 33 * time.Millisecond
	spinnerArcSpan     = 0.72
	spinnerTrackDim    = 0.22
	spinnerRadiusRatio = 10.0 / 24.0
	spinnerStrokeRatio = 1.8 / 24.0
)

func Spinner(size float32, col s.Color) ui.Element {
	return SpinnerFunc(size, func() s.Color { return col })
}

func SpinnerFunc(size float32, col func() s.Color) ui.Element {
	return ui.Box().Role(ui.RoleNone).Style(
		s.Width(size),
		s.Height(size),
		s.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		dim := min(r.W, r.H)
		if dim <= 0 {
			return
		}
		resolved := p.Theme().Resolve(col())
		stroke := max(float32(1.15), dim*spinnerStrokeRatio)
		radius := dim * spinnerRadiusRatio
		if radius <= 0 {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		track := new(ui.Path).Circle(cx, cy, radius)
		p.StrokePath(track, stroke, resolved.Alpha(spinnerTrackDim))
		arc := new(ui.Path).Circle(cx, cy, radius).Cap(ui.RoundCap).Trim(0, spinnerArcSpan)
		deg := float32(-90)
		if !p.ReduceMotion() {
			ms := float64(p.Now().UnixMilli() % int64(spinnerPeriod))
			deg = float32((ms/spinnerPeriod)*360) - 90
			p.RepaintAfter(spinnerInterval)
		}
		p.Transform(ui.Rotation(deg).Around(cx, cy), func() {
			p.StrokePath(arc, stroke, resolved)
		})
	})
}
