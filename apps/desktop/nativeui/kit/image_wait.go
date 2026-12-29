package kit

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	halftonePitch     = float32(8)
	halftoneMinRadius = float32(0.8)
	halftoneMaxRadius = float32(1.45)
	halftoneBaseAlpha = float32(0.11)
	halftonePeakAlpha = float32(0.86)
	halftonePeriodA   = 4200.0
	halftonePeriodB   = 3100.0
	halftoneInterval  = 33 * time.Millisecond
)

func ImageWaitCanvas() ui.Element {
	return ui.Box().Role(ui.RoleNone).Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		th := p.Theme()
		ink := th.Resolve(s.Palette.Text)
		reduce := p.ReduceMotion()

		var tA, tB float64
		if reduce {
			tA, tB = 0.85, 2.25
		} else {
			nowMs := float64(p.Now().UnixMilli())
			tA = (math.Mod(nowMs, halftonePeriodA) / halftonePeriodA) * 2 * math.Pi
			tB = (math.Mod(nowMs, halftonePeriodB) / halftonePeriodB) * 2 * math.Pi
			p.RepaintAfter(halftoneInterval)
		}

		c1x := 0.56 + 0.17*math.Cos(tA)
		c1y := 0.44 + 0.14*math.Sin(tA*0.9)
		c2x := 0.39 + 0.17*math.Sin(tB+0.8)
		c2y := 0.56 + 0.14*math.Cos(tB*0.85)
		s1 := 0.21 + 0.03*math.Sin(tA)
		s2 := 0.18 + 0.025*math.Cos(tB)

		cols := max(2, int(r.W/halftonePitch))
		rows := max(2, int(r.H/halftonePitch))
		padX := (r.W - float32(cols-1)*halftonePitch) / 2
		padY := (r.H - float32(rows-1)*halftonePitch) / 2

		for row := range rows {
			cy := r.Y + padY + float32(row)*halftonePitch
			ny := float64(cy-r.Y) / float64(r.H)
			for col := range cols {
				cx := r.X + padX + float32(col)*halftonePitch
				nx := float64(cx-r.X) / float64(r.W)
				d1 := (nx-c1x)*(nx-c1x) + (ny-c1y)*(ny-c1y)
				d2 := (nx-c2x)*(nx-c2x) + (ny-c2y)*(ny-c2y)
				lobe1 := math.Exp(-d1 / (2 * s1 * s1))
				lobe2 := math.Exp(-d2 / (2 * s2 * s2))
				intensity := float32(min(1.0, lobe1*0.82+lobe2*0.58))
				intensity = intensity * intensity * (3 - 2*intensity)
				dotR := halftoneMinRadius + (halftoneMaxRadius-halftoneMinRadius)*intensity
				alpha := halftoneBaseAlpha + (halftonePeakAlpha-halftoneBaseAlpha)*intensity
				p.Fill(ui.Rect{
					X: cx - dotR,
					Y: cy - dotR,
					W: dotR * 2,
					H: dotR * 2,
				}, ink.Alpha(alpha), dotR)
			}
		}
	})
}
