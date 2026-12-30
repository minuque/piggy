package hairline

import (
	"math"
	"slices"
)

const (
	plugPlateDepth = 3.0
	plugPlateHalf  = 21.0
	plugSocketZ    = 30.0
	plugPlateR     = 7.0
	plugPlateB     = 1.4
	plugHoleR      = 2.6
	plugHoleOffset = 8.0
	plugRecess     = 13.0
	plugBodyW      = 11.0
	plugBodyH      = 6.5
	plugBodyR      = 4.5
	plugBodyL      = 18.0
	plugPinR       = 2.0
	plugPinL       = 11.0
	plugSleeveL    = 7.0
	plugSleeveR0   = 4.6
	plugSleeveR1   = 3.0
	plugCordR      = 1.8
	plugRestX      = 48.0
	plugRestY      = 8.0
	plugYaw        = 100.0
	plugTurn       = 0.7
	plugScale      = 2.8
	plugEdge       = 398.0
	plugPull       = 0.6
)

type plugPose struct{ c, w, u vec3 }

type plugSection struct {
	r ring
	d float64
}

func plugAt(s float64) plugPose {
	k := clamp(s/plugTurn, 0, 1)
	sin, cos := math.Sincos(rad(lerp(plugYaw, 180, k*k*(3-2*k))))
	return plugPose{
		c: vec3{lerp(plugRestX, plugPinL, s), lerp(plugRestY, 0, s), lerp(plugBodyH, plugSocketZ, math.Sin(s*math.Pi/2))},
		w: vec3{cos, sin, 0},
		u: vec3{-sin, cos, 0},
	}
}

func (o plugPose) point(across, up, along float64) vec3 {
	return vec3{o.c[0] + across*o.u[0] + along*o.w[0], o.c[1] + across*o.u[1] + along*o.w[1], o.c[2] + up}
}

func plugWake(f *Figure, now float64) {
	if !f.awake {
		f.last = now
	}
}

func plugDot(a, b vec3) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func plugUntangle(line []Vec2) []Vec2 {
	for i := 0; i < len(line)-3; i++ {
		for j := len(line) - 2; j > i+1; j-- {
			p, q, r, s := line[i], line[i+1], line[j], line[j+1]
			e0, e1 := q[0]-p[0], q[1]-p[1]
			f0, f1 := s[0]-r[0], s[1]-r[1]
			g0, g1 := r[0]-p[0], r[1]-p[1]
			d := e0*f1 - e1*f0
			if d == 0 {
				continue
			}
			t, u := (g0*f1-g1*f0)/d, (g0*e1-g1*e0)/d
			if t > 0 && t < 1 && u > 0 && u < 1 {
				line = append(line[:i+1], append([]Vec2{{p[0] + t*e0, p[1] + t*e1}}, line[j+1:]...)...)
				break
			}
		}
	}
	return line
}

func plugUpTo(line []Vec2, x float64) []Vec2 {
	i := slices.IndexFunc(line, func(p Vec2) bool { return p[0] > x })
	switch {
	case i < 0:
		return line
	case i == 0:
		return nil
	}
	p, q := line[i-1], line[i]
	f := (x - p[0]) / (q[0] - p[0])
	return append(slices.Clone(line[:i]), Vec2{x, p[1] + (q[1]-p[1])*f})
}

func plugTube(centre []Vec2, radius, edge float64) Path {
	n := len(centre)
	left, right := make([]Vec2, n), make([]Vec2, n)
	for i, c := range centre {
		a, b := centre[max(i-1, 0)], centre[min(i+1, n-1)]
		tx, ty := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(tx, ty)
		if length == 0 {
			length = 1
		}
		tx, ty = tx/length, ty/length
		left[i] = Vec2{c[0] - ty*radius, c[1] + tx*radius}
		right[i] = Vec2{c[0] + ty*radius, c[1] - tx*radius}
	}
	out := slices.Clone(plugUpTo(plugUntangle(right), edge))
	slices.Reverse(out)
	for k := 7; k >= 1; k-- {
		sin, cos := math.Sincos(math.Pi * float64(k) / 8)
		out = append(out, Vec2{centre[0][0] + radius*cos, centre[0][1] + radius*0.5*sin})
	}
	return open(append(out, plugUpTo(plugUntangle(left), edge)...))
}

func plugRounded(section func(float64) ring, radius, from, dir float64) []plugSection {
	var out []plugSection
	for _, a := range []float64{0, 30, 60, 90} {
		sin, cos := math.Sincos(rad(a))
		out = append(out, plugSection{section(radius * (1 - sin)), from + dir*radius*(1-cos)})
	}
	return out
}

func newPlug() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, plugScale)
	zf := math.Sqrt(1 - cam.k*cam.k)
	view := vec3{math.Sin(cam.az) * zf, math.Cos(cam.az) * zf, cam.k}

	var bounds []vec3
	for _, x := range []float64{0, -plugPlateDepth} {
		for _, y := range []float64{-plugPlateHalf, plugPlateHalf} {
			for _, z := range []float64{plugSocketZ - plugPlateHalf, plugSocketZ + plugPlateHalf} {
				bounds = append(bounds, vec3{x, y, z})
			}
		}
	}
	for _, s := range []float64{0, 1} {
		o := plugAt(s)
		for _, a := range []float64{-plugBodyW, plugBodyW} {
			for _, b := range []float64{-plugBodyH, plugBodyH} {
				for _, d := range []float64{plugPinL, -plugBodyL - plugSleeveL} {
					bounds = append(bounds, o.point(a, b, d))
				}
			}
		}
	}
	cam.fit(bounds, 200, 166)
	p := cam.proj()
	pv := func(at vec3) Vec2 { return p(at[0], at[1], at[2]) }
	onWall := func(r ring, x, y float64) []Vec2 {
		pts := make([]Vec2, len(r))
		for i, q := range r {
			pts[i] = p(x, y+q.u, q.v)
		}
		return pts
	}

	g := f.Root.group()
	face := rrect(-plugPlateHalf, plugSocketZ-plugPlateHalf, plugPlateHalf, plugSocketZ+plugPlateHalf, plugPlateR, 6)
	lip := rrect(-plugPlateHalf+plugPlateB, plugSocketZ-plugPlateHalf+plugPlateB, plugPlateHalf-plugPlateB, plugSocketZ+plugPlateHalf-plugPlateB, plugPlateR-plugPlateB, 6)
	seen := func(q sample) bool { return q.nu*view[1]+q.nv*view[2] > 0 }
	g.solid().put(solidPath{
		sil:    poly(hull(append(onWall(face, 0, 0), onWall(face, -plugPlateDepth, 0)...))),
		crease: open(onWall(run(lip, seen), 0, 0)),
	})
	socket := func(radius float64, n int, y float64) Path {
		r := circ(radius, n)
		for i := range r {
			r[i].v += plugSocketZ
		}
		return poly(onWall(r, 0, y))
	}
	g.path(Hollow|Low, socket(plugRecess, 48, 0))
	g.path(Hollow, join(socket(plugHoleR, 16, -plugHoleOffset), socket(plugHoleR, 16, plugHoleOffset)))

	pg := f.Root.group()
	cord := pg.path(Edge, nil)
	sleeve := pg.path(Edge, nil)
	body := pg.solid()
	pins := pg.path(Edge|Lit, nil)

	box := func(k float64) ring {
		return rrect(-plugBodyW+k, -plugBodyH+k, plugBodyW-k, plugBodyH-k, plugBodyR-k, 4)
	}
	rod := func(k float64) ring { return circ(plugPinR-k, 12) }
	inner := box(2)
	shell := append(plugRounded(box, 2, 0, -1), plugRounded(box, 2, -plugBodyL, 1)...)
	prong := append([]plugSection{{rod(0), 0}}, plugRounded(rod, plugPinR*0.8, plugPinL, -1)...)
	sleeveSections := []plugSection{{circ(plugSleeveR0, 16), -plugBodyL}, {circ(plugSleeveR1, 16), -plugBodyL - plugSleeveL}}
	sweep := func(o plugPose, sections []plugSection, across float64) Path {
		var pts []Vec2
		for _, s := range sections {
			for _, q := range s.r {
				pts = append(pts, pv(o.point(across+q.u, q.v, s.d)))
			}
		}
		return poly(hull(pts))
	}

	floor := cam.unproj(440, 150, plugCordR)
	end := vec3{floor[0], floor[1], plugCordR}
	bend := vec3{plugRestX + 18, plugRestY - 52, plugCordR}
	sp := newSpring(0, 0.002)
	front, drawn := true, math.NaN()
	draw := func() {
		if sp.x == drawn {
			return
		}
		drawn = sp.x
		o := plugAt(sp.x)
		if facing := plugDot(o.w, view) > 0; facing != front {
			front = facing
			if front {
				pg.Kids = []*Node{cord, sleeve, body.g, pins}
			} else {
				pg.Kids = []*Node{pins, body.g, cord, sleeve}
			}
		}
		vu := plugDot(o.u, view)
		dEnd := -plugBodyL
		if front {
			dEnd = 0
		}
		creaseRun := run(inner, func(q sample) bool { return q.nu*vu+q.nv*view[2] > 0 })
		crease := make([]Vec2, len(creaseRun))
		for i, q := range creaseRun {
			crease[i] = pv(o.point(q.u, q.v, dEnd))
		}
		body.put(solidPath{sil: sweep(o, shell, 0), crease: open(crease)})
		pins.Path = join(sweep(o, prong, -plugHoleOffset), sweep(o, prong, plugHoleOffset))
		sleeve.Path = sweep(o, sleeveSections, 0)
		t0 := o.point(0, 0, -plugBodyL-plugSleeveL+2)
		t1 := o.point(0, 0, -plugBodyL-plugSleeveL-26)
		line := make([]Vec2, 41)
		for i := range line {
			t := float64(i) / 40
			a, b, c, d := math.Pow(1-t, 3), 3*math.Pow(1-t, 2)*t, 3*(1-t)*t*t, t*t*t
			var at vec3
			for k := range at {
				at[k] = a*t0[k] + b*t1[k] + c*bend[k] + d*end[k]
			}
			line[i] = pv(at)
		}
		cord.Path = plugTube(line, plugCordR*plugScale, plugEdge)
	}
	f.tick = func(dt, _ float64) bool {
		moving := f.step(sp, dt)
		draw()
		return moving
	}
	draw()

	from, to := pv(plugAt(0).c), p(0, 0, plugSocketZ)
	abx, aby := to[0]-from[0], to[1]-from[1]
	f.move = func(at Vec2, now float64) {
		plugWake(f, now)
		along := clamp(((at[0]-from[0])*abx+(at[1]-from[1])*aby)/(abx*abx+aby*aby), 0, 1)
		sp.t = min(along, plugPull)
	}
	f.leave = func(now float64) {
		plugWake(f, now)
		sp.t = 0
	}
	return f
}
