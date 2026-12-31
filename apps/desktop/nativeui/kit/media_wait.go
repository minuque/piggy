package kit

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	mediaWaitInterval = 33 * time.Millisecond
	waveStillAt       = 1.2
	waveLoop          = 20 * math.Pi
	sweepCycleMs      = 2600.0
	sweepStops        = 24
	sweepAngle        = 115
	sweepSpread       = 0.22
	sweepAlpha        = 0.08
)

func SpeechWaitCanvas() ui.Element {
	return ui.Box().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Height(theme.ControlMD)).Draw(func(p *ui.Painter, r ui.Rect) {
		t := waveStillAt
		if !p.ReduceMotion() {
			t = math.Mod(float64(p.Now().UnixMilli())/1000, waveLoop)
			p.RepaintAfter(mediaWaitInterval)
		}
		ink := p.Theme().Resolve(s.Palette.TextMuted)
		n := int(r.W / waveBarPitch)
		for i := range n {
			x := float64(i)/float64(n)*2 - 1
			v := 0.26 + 0.25*math.Sin(t*2.4-x*6) + 0.2*math.Sin(t*1.3-x*11) + 0.12*math.Cos(t*3.1-x*4)
			v = max(0.06, min(1, v*(1-math.Abs(x)*0.35)))
			drawWaveBar(p, r, i, float32(v), ink.Alpha(float32(0.3+0.45*v)))
		}
	})
}

func VideoWaitCanvas() ui.Element {
	return ui.Box().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
		ink := p.Theme().Resolve(s.Palette.Text)
		if !p.ReduceMotion() {
			center := math.Mod(float64(p.Now().UnixMilli()), sweepCycleMs)/sweepCycleMs*2 - 0.5
			stops := make([]ui.GradientStop, sweepStops)
			for i := range stops {
				x := float64(i) / (sweepStops - 1)
				d := (x - center) / sweepSpread
				stops[i] = ui.GradientStop{Color: ink.Alpha(float32(sweepAlpha * math.Exp(-d*d))), At: float32(x)}
			}
			p.FillGradient(r, ui.LinearGradient{Angle: sweepAngle, Stops: stops}, 0)
			p.RepaintAfter(mediaWaitInterval)
		}
		size := theme.IconXL * float32(1.5)
		p.Icon(theme.StaticSVG("play-solid"), ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, ink.Alpha(0.28))
	})
}
