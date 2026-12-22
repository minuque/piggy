package onboarding

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"math"
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

const sketchDuration = 420 * time.Millisecond

func handFont() string {
	switch runtime.GOOS {
	case "windows":
		return "Segoe Script"
	case "darwin":
		return "Bradley Hand"
	default:
		return "serif"
	}
}

func easeOutCubic(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	inv := 1 - t
	return 1 - inv*inv*inv
}

func sketchProgress(p *ui.Painter, started *time.Time, lastRev *uint64, rev uint64) float32 {
	if p.ReduceMotion() {
		return 1
	}
	now := p.Now()
	if *lastRev != rev || started.IsZero() {
		*lastRev = rev
		*started = now
	}
	elapsed := now.Sub(*started)
	if elapsed >= sketchDuration {
		return 1
	}
	p.RepaintNext()
	return easeOutCubic(float32(elapsed) / float32(sketchDuration))
}

func inkColor(p *ui.Painter) s.Color {
	return p.Theme().Resolve(theme.Ink)
}

func sketchUnderline(st *State, width float32) ui.Element {
	var started time.Time
	var lastRev uint64
	el := ui.Box().Style(s.Width(width), s.Height(12), s.NoShrink(true))
	ui.Effect(func() {
		st.sketchRev.Get()
		el.Repaint()
	})
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		t := sketchProgress(p, &started, &lastRev, st.sketchRev.Peek())
		w := r.W
		main := (&ui.Path{}).
			MoveTo(r.X+2, r.Y+6).
			CubeTo(r.X+w*0.28, r.Y+1.5, r.X+w*0.68, r.Y+1.5, r.X+w-2, r.Y+5.5).
			Cap(ui.RoundCap).
			Join(ui.RoundJoin).
			Trim(0, t)
		p.StrokePath(main, 2.0, inkColor(p))
		if t > 0.25 {
			sub := (&ui.Path{}).
				MoveTo(r.X+w*0.10, r.Y+9.5).
				CubeTo(r.X+w*0.42, r.Y+6.8, r.X+w*0.74, r.Y+6.8, r.X+w*0.92, r.Y+9.2).
				Cap(ui.RoundCap).
				Join(ui.RoundJoin).
				Trim(0, easeOutCubic((t-0.25)/0.75))
			p.StrokePath(sub, 1.2, theme.InkHighlight)
		}
	})
}

func stepTitle(st *State, title string, underline float32) {
	ui.Column().Style(s.Gap(theme.SpaceHalf)).Children(func() {
		ui.Text(title).Style(theme.Text(theme.TextDisplay), s.FontWeight(700))
		sketchUnderline(st, underline)
	})
}

func dotGridDraw(p *ui.Painter, r ui.Rect) {
	col := s.Palette.Border.Alpha(0.45)
	const step float32 = 18
	cx := r.X + r.W*0.52
	cy := r.Y + r.H*0.5
	rx := r.W * 0.52
	ry := r.H * 0.52
	if rx <= 1 || ry <= 1 {
		return
	}
	for y := r.Y + 8; y < r.Y+r.H-6; y += step {
		dy := (y - cy) / ry
		for x := r.X + 8; x < r.X+r.W-6; x += step {
			dx := (x - cx) / rx
			dist := float32(math.Hypot(float64(dx), float64(dy)))
			if dist >= 1.0 {
				continue
			}
			alpha := (1.0 - dist) * 0.62
			if alpha <= 0.04 {
				continue
			}
			p.Fill(ui.Rect{X: x, Y: y, W: 1.5, H: 1.5}, col.Alpha(alpha), 1)
		}
	}
}

func arcPath(cx, cy, rad float32, start, span float64, segs int) *ui.Path {
	arc := &ui.Path{}
	for i := 0; i <= segs; i++ {
		a := start + span*float64(i)/float64(segs)
		x := cx + rad*float32(math.Cos(a))
		y := cy + rad*float32(math.Sin(a))
		if i == 0 {
			arc.MoveTo(x, y)
		} else {
			arc.LineTo(x, y)
		}
	}
	return arc.Cap(ui.RoundCap)
}

func ringSpinner(size float32, col s.Color) ui.Element {
	return ui.Box().Label(locales.OnboardingInstallingLabel()).Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		rad := min(r.W, r.H)/2 - 1.5
		if rad <= 1 {
			return
		}
		p.StrokePath((&ui.Path{}).Circle(cx, cy, rad), 1.8, col.Alpha(0.22))
		const period = 900.0
		ms := float64(p.Now().UnixMilli() % int64(period))
		start := -math.Pi/2 + (ms/period)*math.Pi*2
		if p.ReduceMotion() {
			start = -math.Pi / 2
		}
		p.StrokePath(arcPath(cx, cy, rad, start, math.Pi*0.72, 14), 1.8, col)
		if !p.ReduceMotion() {
			p.RepaintAfter(33 * time.Millisecond)
		}
	})
}

func drawArrowHead(p *ui.Painter, tipX, tipY, fromX, fromY, size, width float32, col s.Color) {
	ang := math.Atan2(float64(tipY-fromY), float64(tipX-fromX))
	a1 := ang + math.Pi*0.78
	a2 := ang - math.Pi*0.78
	head := (&ui.Path{}).
		MoveTo(tipX+size*float32(math.Cos(a1)), tipY+size*float32(math.Sin(a1))).
		LineTo(tipX, tipY).
		LineTo(tipX+size*float32(math.Cos(a2)), tipY+size*float32(math.Sin(a2))).
		Cap(ui.RoundCap).
		Join(ui.RoundJoin)
	p.StrokePath(head, width, col)
}

type arrowSpec struct {
	x0, y0, c1x, c1y, c2x, c2y, x1, y1 float32
	head                               float32
}

func drawArrow(p *ui.Painter, r ui.Rect, t float32, a arrowSpec) {
	px := func(nx float32) float32 { return r.X + r.W*nx }
	py := func(ny float32) float32 { return r.Y + r.H*ny }
	ink := inkColor(p)
	path := (&ui.Path{}).
		MoveTo(px(a.x0), py(a.y0)).
		CubeTo(px(a.c1x), py(a.c1y), px(a.c2x), py(a.c2y), px(a.x1), py(a.y1)).
		Cap(ui.RoundCap).Trim(0, t)
	p.StrokePath(path, 1.85, ink)
	if t > 0.85 {
		drawArrowHead(p, px(a.x1), py(a.y1), px(a.c2x), py(a.c2y), a.head, 1.85, ink)
	}
}

func attachSketchOverlay(el ui.Element, st *State) {
	var started time.Time
	var lastRev uint64
	ui.Effect(func() {
		st.sketchRev.Get()
		st.stepIdx.Get()
		st.sidebarIdx.Get()
		st.Status.Get()
		st.defaultModel.Get()
		st.hoverFolder.Get()
		st.pv.sidebarOpen.Get()
		el.Repaint()
	})
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W < 120 || r.H < 120 {
			return
		}
		t := sketchProgress(p, &started, &lastRev, st.sketchRev.Peek())
		switch st.currentStepID() {
		case stepRuntime:
			drawArrow(p, r, t, arrowSpec{0.84, 0.068, 0.80, 0.115, 0.76, 0.17, 0.73, 0.24, 6.5})
		case stepModels:
			drawArrow(p, r, t, arrowSpec{0.68, 0.935, 0.72, 0.915, 0.745, 0.892, 0.76, 0.858, 6})
		case stepAppearance:
			if st.pv.sidebarOpen.Peek() {
				drawArrow(p, r, t, arrowSpec{0.155, 0.068, 0.165, 0.115, 0.175, 0.155, 0.185, 0.21, 6.5})
			}
		case stepProject:
			if !st.existing() && st.pv.sidebarOpen.Peek() {
				drawArrow(p, r, t, arrowSpec{0.14, 0.068, 0.15, 0.115, 0.16, 0.16, 0.172, 0.215, 6.5})
			}
		}
	})
}
