package hairline

import "math"

const (
	plotCount  = 7
	plotFirst  = 13.0
	plotPitch  = 10.0
	plotTabW   = 5.0
	plotTabY0  = 6.0
	plotTabY1  = 11.0
	plotTabT   = 1.0
	plotLength = 2*plotFirst + (plotCount-1)*plotPitch
	plotDepth  = 16.0
	plotBase   = 3.6
	plotBackY  = 2.0
	plotBackT  = 2.0
	plotHeight = 34.0
	plotGrid   = 4
	plotAxis   = 7.0
	plotTick   = 4.0
	plotProud  = 2.2
	plotMark   = 4
	plotKick   = 16.4
	plotLift   = 6.0
	plotTop    = 12.0
	plotArc    = 5
)

func newPlot() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 3.2)
	cam.fit([]vec3{
		{0, 0, -plotBase}, {plotLength, 0, -plotBase}, {0, plotDepth, -plotBase}, {plotLength, plotDepth, -plotBase},
		{0, plotBackY, plotHeight}, {plotLength, plotBackY, plotHeight},
	}, 200, 166)
	p, front := cam.proj(), cam.facing()
	g := f.Root.group()

	outer, inner := rings(0, 0, plotLength, plotDepth, 6, 1.6)
	g.solid().put(prism(p, front, outer, inner, -plotBase, 0))
	outline := fillet(
		[]Vec2{{plotLength - 2, 0}, {plotLength - 2, plotHeight}, {2, plotHeight}, {2, 0}},
		[]float64{0.6, 4, 4, 0.6}, plotArc,
	)
	plate := func(y float64) []Vec2 {
		pts := make([]Vec2, len(outline))
		for i, q := range outline {
			pts[i] = p(q[0], y, q[1])
		}
		return pts
	}
	g.solid().put(solidPath{
		sil:    poly(hull(append(plate(plotBackY), plate(plotBackY+plotBackT)...))),
		crease: open(plate(plotBackY + plotBackT)[plotArc : 3*(plotArc+1)]),
	})

	at := func(x, z float64) Vec2 { return p(x, plotBackY+plotBackT, z) }
	var grid Path
	axis := seg(at(plotAxis, 0), at(plotAxis, plotHeight-4))
	for k := range plotGrid {
		z := plotHeight * float64(k+1) / (plotGrid + 1)
		grid = append(grid, seg(at(plotAxis, z), at(plotLength-7, z))...)
		axis = append(axis, seg(at(plotAxis-plotTick, z), at(plotAxis, z))...)
	}
	g.path(Hollow|Low, grid)
	g.path(Hollow, axis)

	type tab struct {
		outer, inner ring
		body         solid
		height       *spring
		drawn, x     float64
	}
	tabs := make([]*tab, plotCount)
	for i := range tabs {
		x := plotFirst + float64(i)*plotPitch
		start := 0.0
		if i == plotMark {
			start = plotProud
		}
		t := &tab{height: newSpring(start, 0.02), drawn: math.NaN(), x: p(x, (plotTabY0+plotTabY1)/2, 0)[0]}
		t.height.k, t.height.c = 40, 11
		t.outer, t.inner = rings(x-plotTabW/2, plotTabY0, x+plotTabW/2, plotTabY1, 1.2, 0.4)
		t.body = g.solid()
		tabs[i] = t
	}
	draw := func() {
		for _, t := range tabs {
			h := clamp(t.height.x, 0, plotTop)
			if h == t.drawn {
				continue
			}
			t.drawn = h
			t.body.put(prism(p, front, t.outer, t.inner, 0, plotTabT+h))
		}
	}
	f.tick = func(dt, _ float64) bool {
		moving := false
		for _, t := range tabs {
			moving = f.step(t.height, dt) || moving
		}
		draw()
		return moving
	}

	picked := -2
	choose := func(a int) {
		if a == picked {
			return
		}
		picked = a
		lit := a
		if a < 0 {
			lit = plotMark
		}
		for i, t := range tabs {
			t.height.t = 0
			if a < 0 && i == plotMark {
				t.height.t = plotProud
			}
			if a >= 0 {
				d := float64(i - a)
				if need := plotLift/(1+0.5*d*d) - t.height.x; need > 0 {
					t.height.v = max(t.height.v, plotKick*need)
				}
			}
			t.body.sil.light(i == lit)
		}
	}
	choose(-1)
	draw()

	f.move = func(at Vec2, now float64) {
		plugWake(f, now)
		best := 0
		for i, t := range tabs {
			if math.Abs(at[0]-t.x) < math.Abs(at[0]-tabs[best].x) {
				best = i
			}
		}
		choose(best)
	}
	f.leave = func(now float64) {
		plugWake(f, now)
		choose(-1)
	}
	return f
}
