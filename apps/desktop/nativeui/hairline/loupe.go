package hairline

import "math"

const (
	loupeSheetWidth     = 124.0
	loupeSheetDepth     = 92.0
	loupeSheetThickness = 2.4
	loupeRows           = 7
	loupeFirstRow       = 13.0
	loupeRowPitch       = 11.0
	loupeLastRow        = loupeFirstRow + (loupeRows-1)*loupeRowPitch
	loupeMarginLeft     = 26.0
	loupeMarginRight    = 12.0
	loupeRadius         = 27.0
	loupeHeight         = 20.0
	loupeRimDepth       = 1.2
	loupeTop            = loupeHeight + loupeRimDepth
	loupeGlass          = loupeRadius - 1.4
	loupeFootReach      = 35.0
	loupePadRadius      = 1.8
	loupeRestX          = loupeMarginLeft + 9
	loupeRestY          = 46.0
	loupeMagnification  = 1.8
)

var loupeLegAngles = [3]float64{45, 165, 285}

func newLoupe() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 2.1)
	origin := cam.proj()(0, 0, 0)
	behind := cam.unproj(origin[0], origin[1], loupeTop)

	bounds := []vec3{
		{0, 0, -loupeSheetThickness}, {loupeSheetWidth, 0, -loupeSheetThickness},
		{0, loupeSheetDepth, -loupeSheetThickness}, {loupeSheetWidth, loupeSheetDepth, -loupeSheetThickness},
	}
	for _, q := range circ(loupeRadius, 16) {
		bounds = append(bounds, vec3{loupeRestX + behind[0] + q.u, loupeRestY + behind[1] + q.v, loupeTop})
	}
	cam.fit(bounds, 200, 166)
	p, front := cam.proj(), cam.facing()

	g := f.Root.group()
	outer, inner := rings(0, 0, loupeSheetWidth, loupeSheetDepth, 6, 1.4)
	g.solid().put(prism(p, front, outer, inner, -loupeSheetThickness, 0))

	lines := [][2]Vec2{{{loupeMarginLeft, loupeFirstRow - 7}, {loupeMarginLeft, loupeLastRow + 7}}}
	for i := range loupeRows {
		y := loupeFirstRow + float64(i)*loupeRowPitch
		lines = append(lines, [2]Vec2{{loupeMarginLeft, y}, {loupeSheetWidth - loupeMarginRight, y}})
	}
	var ruled Path
	for _, l := range lines {
		ruled = append(ruled, seg(p(l[0][0], l[0][1], 0), p(l[1][0], l[1][1], 0))...)
	}
	g.path(Hollow|Low, ruled)

	legs := g.path(Hollow, nil)
	rim := g.solid()
	glint := g.path(Hollow|Low, nil)
	seen := g.path(Hollow|Edge, nil)

	shine := circ(loupeGlass*0.72, 64)[26:36]
	band, lens := circ(loupeRadius, 64), circ(loupeGlass, 64)
	edge := rrect(0, 0, loupeSheetWidth, loupeSheetDepth, 6, 12)
	pad := circ(loupePadRadius, 12)
	floor := func(x, y float64) float64 {
		if x >= 0 && x <= loupeSheetWidth && y >= 0 && y <= loupeSheetDepth {
			return 0
		}
		return -loupeSheetThickness
	}

	sx, sy := newSpring(loupeRestX, 0.01), newSpring(loupeRestY, 0.01)
	drawnX, drawnY := math.NaN(), math.NaN()
	draw := func() {
		if sx.x == drawnX && sy.x == drawnY {
			return
		}
		drawnX, drawnY = sx.x, sy.x
		dx, dy := drawnX+behind[0], drawnY+behind[1]
		at := func(r ring, z float64) []Vec2 {
			pts := make([]Vec2, len(r))
			for i, q := range r {
				pts[i] = p(dx+q.u, dy+q.v, z)
			}
			return pts
		}

		var tripod Path
		for _, angle := range loupeLegAngles {
			sin, cos := math.Sincos(rad(angle))
			fx, fy := dx+cos*loupeFootReach, dy+sin*loupeFootReach
			z := floor(fx, fy)
			foot := make([]Vec2, len(pad))
			for i, q := range pad {
				foot[i] = p(fx+q.u, fy+q.v, z)
			}
			top := p(dx+cos*(loupeRadius-1), dy+sin*(loupeRadius-1), loupeHeight)
			tripod = append(tripod, join(seg(p(fx, fy, z), top), poly(foot))...)
		}
		legs.Path = tripod
		rim.put(solidPath{
			sil:    poly(hull(append(at(band, loupeHeight), at(band, loupeTop)...))),
			crease: poly(at(lens, loupeTop)),
		})
		glint.Path = open(at(shine, loupeTop))

		const reach = loupeGlass - 1
		cut := func(from, to Vec2) Path {
			a0, a1 := (from[0]-drawnX)*loupeMagnification, (from[1]-drawnY)*loupeMagnification
			e0, e1 := (to[0]-from[0])*loupeMagnification, (to[1]-from[1])*loupeMagnification
			a, b := e0*e0+e1*e1, a0*e0+a1*e1
			disc := b*b - a*(a0*a0+a1*a1-reach*reach)
			if disc <= 0 {
				return nil
			}
			t0, t1 := max(0, (-b-math.Sqrt(disc))/a), min(1, (-b+math.Sqrt(disc))/a)
			if t1 <= t0 {
				return nil
			}
			return seg(p(dx+a0+e0*t0, dy+a1+e1*t0, loupeTop), p(dx+a0+e0*t1, dy+a1+e1*t1, loupeTop))
		}
		var enlarged Path
		for i, q := range edge {
			next := edge[(i+1)%len(edge)]
			enlarged = append(enlarged, cut(Vec2{q.u, q.v}, Vec2{next.u, next.v})...)
		}
		for _, l := range lines {
			enlarged = append(enlarged, cut(l[0], l[1])...)
		}
		seen.Path = enlarged
	}

	f.tick = func(dt, _ float64) bool {
		movingX, movingY := f.step(sx, dt), f.step(sy, dt)
		draw()
		return movingX || movingY
	}
	rim.sil.light(true)
	draw()

	f.move = func(at Vec2, _ float64) {
		on := cam.unproj(at[0], at[1], 0)
		sx.t = clamp(on[0], loupeMarginLeft, loupeSheetWidth-loupeMarginRight)
		sy.t = clamp(on[1], loupeFirstRow, loupeLastRow)
	}
	f.leave = func(float64) { sx.t, sy.t = loupeRestX, loupeRestY }
	return f
}
