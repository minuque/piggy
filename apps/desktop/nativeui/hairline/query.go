package hairline

import (
	"math"
	"slices"
)

const (
	queryPlinthRadius = 27.0
	queryPlinthHeight = 6.0
	queryBevel        = 1.6
	queryBar          = 4.3
	queryHookRadius   = 16.0
	queryHookCentre   = 66.0
	queryArcStart     = 200.0
	queryArcEnd       = -35.0
	queryNeckFoot     = 38.0
	queryStemEnd      = 29.0
	queryBall         = 6.0
	querySway         = 0.2
	queryTravel       = 4.0
	queryFacing       = -45.0
	queryRestTurn     = 36.0
	queryReach        = 150.0
	queryScale        = 2.6
	queryTurn         = 40.0
	queryMaxTurn      = 55.0
	queryGleam        = 0.4
	queryCreaseFrom   = 2
	queryCreaseTo     = 28
)

func queryCentreLine() []Vec2 {
	var pts []Vec2
	for i := range 31 {
		sin, cos := math.Sincos(rad(queryArcStart + (queryArcEnd-queryArcStart)*float64(i)/30))
		pts = append(pts, Vec2{queryHookRadius * cos, queryHookCentre + queryHookRadius*sin})
	}
	e := pts[len(pts)-1]
	sin, cos := math.Sincos(rad(queryArcEnd))
	c1 := Vec2{e[0] + sin*10, e[1] - cos*10}
	c2 := Vec2{0, queryNeckFoot + 10}
	for i := 1; i <= 20; i++ {
		u := float64(i) / 20
		w := 1 - u
		pts = append(pts, Vec2{
			w*w*w*e[0] + 3*w*w*u*c1[0] + 3*w*u*u*c2[0],
			w*w*w*e[1] + 3*w*w*u*c1[1] + 3*w*u*u*c2[1] + u*u*u*queryNeckFoot,
		})
	}
	return append(pts, Vec2{0, queryStemEnd})
}

func queryLean(line []Vec2, i int, d float64) Vec2 {
	a, b := line[max(i-1, 0)], line[min(i+1, len(line)-1)]
	l := math.Hypot(b[0]-a[0], b[1]-a[1])
	if l == 0 {
		l = 1
	}
	nx, ny := -(b[1]-a[1])/l, (b[0]-a[0])/l
	k := d * (nx*(-math.Sqrt2/2) + ny*(-math.Sqrt2/2))
	return Vec2{line[i][0] + nx*k, line[i][1] + ny*k}
}

func queryTube(line []Vec2, rho float64) Path {
	n := len(line)
	near, far := make([]Vec2, n), make([]Vec2, n)
	var tip Vec2
	unit := func(x, y float64) (float64, float64) {
		l := math.Hypot(x, y)
		if l == 0 {
			l = 1
		}
		return x / l, y / l
	}
	for i, c := range line {
		a, b := line[max(i-1, 0)], line[min(i+1, n-1)]
		x0, y0 := unit(c[0]-a[0], c[1]-a[1])
		x1, y1 := unit(b[0]-c[0], b[1]-c[1])
		tx, ty := unit(x0+x1, y0+y1)
		if i == 0 {
			tip = Vec2{tx, ty}
		}
		near[i] = Vec2{c[0] - ty*rho, c[1] + tx*rho}
		far[i] = Vec2{c[0] + ty*rho, c[1] - tx*rho}
	}
	var dome, foot []Vec2
	for k := range 9 {
		sin, cos := math.Sincos(math.Pi * float64(k+1) / 10)
		dome = append(dome, Vec2{line[0][0] + rho*(tip[1]*cos-tip[0]*sin), line[0][1] + rho*(-tip[0]*cos-tip[1]*sin)})
	}
	for k := range 7 {
		sin, cos := math.Sincos(math.Pi * float64(7-k) / 8)
		foot = append(foot, Vec2{line[n-1][0] + rho*cos, line[n-1][1] + rho*0.5*sin})
	}
	back := padlockUntangle(far)
	slices.Reverse(back)
	return poly(slices.Concat(padlockUntangle(near), foot, back, dome))
}

func newQuery() *Figure {
	f := newFigure()
	hook := queryCentreLine()
	turned := func(turn float64) func(s, z float64) vec3 {
		sin, cos := math.Sincos(rad(queryFacing - turn))
		return func(s, z float64) vec3 { return vec3{s * cos, s * sin, z} }
	}

	cam := newCamera(45, 0.5, queryScale)
	bounds := []vec3{{-queryPlinthRadius, 0, 0}, {queryPlinthRadius, 0, 0}, {0, -queryPlinthRadius, 0}, {0, queryPlinthRadius, 0}}
	for _, turn := range []float64{-queryMaxTurn, -queryMaxTurn / 2, 0, queryMaxTurn / 2, queryMaxTurn} {
		at := turned(turn)
		for _, s := range hook {
			q := at(s[0], s[1])
			bounds = append(bounds, vec3{q[0], q[1], q[2] + queryBar}, vec3{q[0], q[1], q[2] - queryBar})
		}
	}
	cam.fit(bounds, 200, 166)
	cam.ox += 200 - cam.proj()(0, 0, 0)[0]
	p, front := cam.proj(), cam.facing()

	g := f.Root.group()
	g.solid().put(prism(p, front, circ(queryPlinthRadius, 72), circ(queryPlinthRadius-queryBevel, 72), 0, queryPlinthHeight))
	ball := g.solid()
	disc := circ(queryBall*queryScale, 40)
	shine := circ(queryBall*queryScale*0.62, 40)[23:31]
	bar := g.path(Edge, nil)
	gleam := g.path(Hollow|Low, nil)

	rest := -min(queryRestTurn, 0.9*queryTurn)
	sp, roll := newSpring(rest, 0.01), newSpring(rest, 0.01)
	roll.k, roll.c = 36, 7
	drawnTurn, drawnLag := math.NaN(), math.NaN()
	draw := func() {
		if sp.x != drawnTurn {
			drawnTurn = sp.x
			at := turned(sp.x)
			line := make([]Vec2, len(hook))
			for i, s := range hook {
				q := at(s[0], s[1])
				line[i] = p(q[0], q[1], q[2])
			}
			bar.Path = queryTube(line, queryBar*queryScale)
			var crease []Vec2
			for i := queryCreaseFrom; i < queryCreaseTo; i++ {
				crease = append(crease, queryLean(line, i, queryGleam*queryBar*queryScale))
			}
			gleam.Path = open(crease)
		}
		if lag := sp.x - roll.x; lag != drawnLag {
			drawnLag = lag
			q := turned(roll.x)(clamp(lag*querySway, -queryTravel, queryTravel), queryPlinthHeight+queryBall)
			c := p(q[0], q[1], q[2])
			around := func(r ring) []Vec2 {
				pts := make([]Vec2, len(r))
				for i, s := range r {
					pts[i] = Vec2{c[0] + s.u, c[1] + s.v}
				}
				return pts
			}
			ball.put(solidPath{sil: poly(around(disc)), crease: open(around(shine))})
		}
	}
	f.tick = func(dt, _ float64) bool {
		roll.t = sp.x
		turning, rolling := f.step(sp, dt), f.step(roll, dt)
		draw()
		return turning || rolling
	}
	draw()

	stem := p(0, 0, 0)[0]
	light := func(over bool) {
		ball.sil.light(!over)
		bar.light(over)
	}
	light(false)

	f.move = func(at Vec2, _ float64) {
		sp.t = queryTurn * clamp((at[0]-stem)/queryReach, -1, 1)
		light(true)
	}
	f.leave = func(float64) {
		sp.t = rest
		light(false)
	}
	return f
}
