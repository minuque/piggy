package hairline

import "math"

const (
	lockerCols      = 6
	lockerRows      = 2
	lockerWidth     = 24.0
	lockerHeight    = 38.0
	lockerGap       = 1.2
	lockerMargin    = 3.0
	lockerPlinth    = 6.0
	lockerDepth     = 26.0
	lockerPlate     = 1.4
	lockerCavity    = 23.0
	lockerBankW     = lockerCols*lockerWidth + 2*lockerMargin
	lockerBankH     = lockerRows*lockerHeight + 2*lockerMargin
	lockerDoorW     = lockerWidth - 2*lockerGap
	lockerDoorH     = lockerHeight - 2*lockerGap
	lockerRest      = 5
	lockerRestAngle = 22.0
	lockerOpen      = 90.0
	lockerOpenMax   = 120.0
)

type lockerDoor struct {
	n                       int
	x0, z0, drawn, sign     float64
	swing                   *tween
	plate, face, marks, cup *Node
}

func lockerArea(pts []Vec2) float64 {
	sum := 0.0
	for i, p := range pts {
		q := pts[(i+1)%len(pts)]
		sum += p[0]*q[1] - q[0]*p[1]
	}
	return sum
}

func newLockers() *Figure {
	f := newFigure()
	outline := rrect(0, 0, lockerDoorW, lockerDoorH, 1.8, 4)
	var vents []ring
	for k := range 3 {
		drop := float64(k) * 3.2
		vents = append(vents, rrect(4, lockerDoorH-6.6-drop, lockerDoorW-4, lockerDoorH-5.2-drop, 0.7, 2))
	}
	label := rrect(lockerDoorW/2-4.5, lockerDoorH-19, lockerDoorW/2+4.5, lockerDoorH-15, 1, 3)
	latch := rrect(lockerDoorW-5.6, lockerDoorH/2-7, lockerDoorW-2.8, lockerDoorH/2+2, 1.2, 3)
	frame := rrect(2.6, 2.6, lockerDoorW-2.6, lockerDoorH-2.6, 1.4, 3)

	cam := newCamera(45, 0.5, 1.6)
	swingSin, swingCos := math.Sincos(rad(lockerOpenMax))
	swingX, swingY := swingCos*lockerDoorW, swingSin*lockerDoorW
	cam.fit([]vec3{
		{-4, -4, 0}, {lockerBankW + 4, lockerDepth + 4, 0}, {lockerBankW + 4, -4, 0}, {-4, lockerDepth + 4, 0},
		{0, 0, lockerPlinth + lockerBankH}, {lockerBankW, 0, lockerPlinth + lockerBankH},
		{lockerMargin + swingX, lockerDepth + swingY, lockerPlinth + lockerMargin},
		{lockerMargin + swingX, lockerDepth + swingY, lockerPlinth + lockerBankH - lockerMargin},
	}, 200, 166)
	p, front := cam.proj(), cam.facing()

	onPlane := func(at Vec2, y0 float64) Vec2 {
		o, a, b := p(0, y0, 0), p(1, y0, 0), p(0, y0, 1)
		ex, ey, zx, zy := a[0]-o[0], a[1]-o[1], b[0]-o[0], b[1]-o[1]
		det := ex*zy - ey*zx
		qx, qy := at[0]-o[0], at[1]-o[1]
		return Vec2{(qx*zy - qy*zx) / det, (ex*qy - ey*qx) / det}
	}
	through := func(from, to vec3, d *lockerDoor) Path {
		pa, pb := p(from[0], from[1], from[2]), p(to[0], to[1], to[2])
		a, b := onPlane(pa, lockerDepth), onPlane(pb, lockerDepth)
		const lip = 0.9
		t0, t1 := 0.0, 1.0
		for _, lim := range [4][2]float64{
			{a[0] - b[0], a[0] - (d.x0 + lip)},
			{b[0] - a[0], d.x0 + lockerDoorW - lip - a[0]},
			{a[1] - b[1], a[1] - (d.z0 + lip)},
			{b[1] - a[1], d.z0 + lockerDoorH - lip - a[1]},
		} {
			if lim[0] == 0 {
				if lim[1] < 0 {
					return nil
				}
				continue
			}
			r := lim[1] / lim[0]
			if lim[0] < 0 {
				t0 = max(t0, r)
			} else {
				t1 = min(t1, r)
			}
		}
		if t1-t0 < 0.01 {
			return nil
		}
		point := func(t float64) Vec2 { return Vec2{pa[0] + (pb[0]-pa[0])*t, pa[1] + (pb[1]-pa[1])*t} }
		return seg(point(t0), point(t1))
	}
	onDoor := func(r ring, x0, y, z0 float64) []Vec2 {
		pts := make([]Vec2, len(r))
		for i, q := range r {
			pts[i] = p(x0+q.u, y, z0+q.v)
		}
		return pts
	}

	g := f.Root.group()
	outer, inner := rings(-4, -4, lockerBankW+4, lockerDepth+4, 5, 1.6)
	g.solid().put(prism(p, front, outer, inner, 0, lockerPlinth))
	outer, inner = rings(0, 0, lockerBankW, lockerDepth, 3, 1.4)
	g.solid().put(prism(p, front, outer, inner, lockerPlinth, lockerPlinth+lockerBankH))

	var doors []*lockerDoor
	for c := range lockerCols {
		for r := range lockerRows {
			x0 := lockerMargin + float64(c)*lockerWidth + lockerGap
			z0 := lockerPlinth + lockerMargin + float64(r)*lockerHeight + lockerGap
			lg := g.group()
			lg.path(0, poly(onDoor(outline, x0, lockerDepth, z0)))
			d := &lockerDoor{n: (lockerRows-1-r)*lockerCols + c + 1, x0: x0, z0: z0, drawn: math.NaN(), swing: newTween(0, tweenDefault)}
			shelf, x1, back := z0+lockerDoorH-9.5, x0+lockerDoorW, lockerDepth-lockerCavity
			lg.path(Hollow|Low, join(
				through(vec3{x0, lockerDepth, z0}, vec3{x0, back, z0}, d),
				through(vec3{x0, lockerDepth - 1.6, shelf}, vec3{x1, lockerDepth - 1.6, shelf}, d),
				through(vec3{x0, lockerDepth - 1.6, shelf}, vec3{x0, back, shelf}, d),
			))
			d.plate, d.face, d.marks, d.cup = lg.path(Low, nil), lg.path(Edge, nil), lg.path(Hollow|Low, nil), lg.path(Hollow, nil)
			d.sign = math.Copysign(1, lockerArea(onDoor(outline, x0, lockerDepth+lockerPlate, z0)))
			doors = append(doors, d)
		}
	}

	draw := func(d *lockerDoor, angle float64) {
		if angle == d.drawn {
			return
		}
		d.drawn = angle
		sin, cos := math.Sincos(rad(angle))
		turned := func(r ring, s float64) []Vec2 {
			pts := make([]Vec2, len(r))
			for i, q := range r {
				pts[i] = p(d.x0+q.u*cos-s*sin, lockerDepth+lockerPlate/2+q.u*sin+s*cos, d.z0+q.v)
			}
			return pts
		}
		near, far := turned(outline, lockerPlate/2), turned(outline, -lockerPlate/2)
		outward := lockerArea(near)*d.sign > 0
		face, s, detail := far, -lockerPlate/2, frame
		if outward {
			face, s, detail = near, lockerPlate/2, label
		}
		d.plate.Path = poly(hull(append(append([]Vec2(nil), near...), far...)))
		d.face.Path = poly(face)
		var marks Path
		for _, m := range vents {
			marks = append(marks, poly(turned(m, s))...)
		}
		d.marks.Path = append(marks, poly(turned(detail, s))...)
		d.cup.Path = nil
		if outward {
			d.cup.Path = poly(turned(latch, s))
		}
	}
	f.tick = func(_, now float64) bool {
		moving := false
		for _, d := range doors {
			draw(d, f.at(d.swing, now))
			moving = moving || !f.done(d.swing, now)
		}
		return moving
	}

	picked := -1
	choose := func(n int, now float64) {
		if n == picked {
			return
		}
		picked = n
		lit := lockerRest
		if n > 0 {
			lit = n
		}
		for _, d := range doors {
			to := 0.0
			switch {
			case d.n == n:
				to = lockerOpen
			case n <= 0 && d.n == lockerRest:
				to = lockerRestAngle
			}
			f.aim(d.swing, to, now, 0)
			d.face.light(d.n == lit)
			d.cup.light(d.n == lit)
		}
	}
	for _, d := range doors {
		if d.n == lockerRest {
			d.swing = newTween(lockerRestAngle, tweenDefault)
		}
	}
	choose(0, longAgo)
	f.tick(0, 0)

	hit := func(at Vec2) int {
		q := onPlane(at, lockerDepth+lockerPlate)
		x, z := q[0], q[1]
		if x < 0 || x > lockerBankW || z < lockerPlinth || z > lockerPlinth+lockerBankH {
			return 0
		}
		c := int(clamp(math.Floor((x-lockerMargin)/lockerWidth), 0, lockerCols-1))
		r := int(clamp(math.Floor((z-lockerPlinth-lockerMargin)/lockerHeight), 0, lockerRows-1))
		return (lockerRows-1-r)*lockerCols + c + 1
	}
	f.move = func(at Vec2, now float64) { choose(hit(at), now) }
	f.leave = func(now float64) { choose(0, now) }
	return f
}
