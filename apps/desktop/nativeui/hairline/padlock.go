package hairline

import (
	"math"
	"slices"
)

const (
	padlockWidth      = 56.0
	padlockDepth      = 20.0
	padlockHeight     = 44.0
	padlockBevel      = 1.6
	padlockBar        = 4.2
	padlockSpan       = 30.0
	padlockLongLegX   = 13.0
	padlockLegY       = padlockDepth / 2
	padlockStraight   = 13.0
	padlockSink       = 7.0
	padlockLift       = 11.0
	padlockLiftShare  = 0.42
	padlockRestTurn   = 26.0
	padlockNear       = 56.0
	padlockFar        = 200.0
	padlockScale      = 2.75
	padlockSwing      = 90.0
	padlockMaxSwing   = 100.0
	padlockKeyRadius  = 4.4
	padlockSlotRadius = 1.8
)

func padlockSamples(pts []Vec2) ring {
	n := len(pts)
	out := make(ring, n)
	for i, p := range pts {
		a, b := pts[(i+n-1)%n], pts[(i+1)%n]
		tx, tz := b[0]-a[0], b[1]-a[1]
		l := math.Hypot(tx, tz)
		if l == 0 {
			l = 1
		}
		out[i] = sample{p[0], p[1], tz / l, -tx / l}
	}
	return out
}

func padlockCross(p, q, r, s Vec2) (Vec2, bool) {
	e0, e1 := q[0]-p[0], q[1]-p[1]
	f0, f1 := s[0]-r[0], s[1]-r[1]
	g0, g1 := r[0]-p[0], r[1]-p[1]
	d := e0*f1 - e1*f0
	if d == 0 {
		return Vec2{}, false
	}
	t, u := (g0*f1-g1*f0)/d, (g0*e1-g1*e0)/d
	if t > 0 && t < 1 && u > 0 && u < 1 {
		return Vec2{p[0] + t*e0, p[1] + t*e1}, true
	}
	return Vec2{}, false
}

func padlockUntangle(line []Vec2) []Vec2 {
	for i := 0; i < len(line)-3; i++ {
		for j := len(line) - 2; j > i+1; j-- {
			if at, ok := padlockCross(line[i], line[i+1], line[j], line[j+1]); ok {
				line = slices.Replace(line, i+1, j+1, at)
				break
			}
		}
	}
	return line
}

func padlockTube(line []Vec2, rho float64) Path {
	n := len(line)
	near, far := make([]Vec2, n), make([]Vec2, n)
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
		near[i] = Vec2{c[0] - ty*rho, c[1] + tx*rho}
		far[i] = Vec2{c[0] + ty*rho, c[1] - tx*rho}
	}
	end := func(c Vec2) []Vec2 {
		out := make([]Vec2, 0, 7)
		for k := 7; k >= 1; k-- {
			sin, cos := math.Sincos(math.Pi * float64(k) / 8)
			out = append(out, Vec2{c[0] + rho*cos, c[1] + rho*0.5*sin})
		}
		return out
	}
	back := padlockUntangle(far)
	slices.Reverse(back)
	return poly(slices.Concat(padlockUntangle(near), end(line[n-1]), back, end(line[0])))
}

func padlockShackle(lift, turn float64) []vec3 {
	sin, cos := math.Sincos(rad(turn))
	spring, radius := padlockHeight+padlockStraight+lift, padlockSpan/2
	at := func(s, z float64) vec3 { return vec3{padlockLongLegX + cos*s, padlockLegY - sin*s, z} }
	pts := []vec3{at(padlockSpan, max(padlockHeight-padlockSink+lift, padlockHeight)), at(padlockSpan, spring)}
	for i := 1; i < 28; i++ {
		sinA, cosA := math.Sincos(math.Pi * float64(i) / 28)
		pts = append(pts, at(radius+radius*cosA, spring+radius*sinA))
	}
	return append(pts, at(0, spring), at(0, padlockHeight))
}

func padlockPose(open float64) (lift, turn float64) {
	ease := func(t float64) float64 {
		t = clamp(t, 0, 1)
		return t * t * (3 - 2*t)
	}
	return padlockLift * ease(open/padlockLiftShare), padlockSwing * ease((open-padlockLiftShare)/(1-padlockLiftShare))
}

func newPadlock() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, padlockScale)
	bounds := []vec3{
		{0, 0, 0}, {padlockWidth, 0, 0}, {0, padlockDepth, 0}, {padlockWidth, padlockDepth, 0}, {0, 0, padlockHeight},
	}
	for _, turn := range []float64{0, 40, 80, padlockMaxSwing} {
		for _, q := range padlockShackle(padlockLift, turn) {
			bounds = append(bounds, vec3{q[0], q[1], q[2] + padlockBar})
		}
	}
	cam.fit(bounds, 200, 170)
	p := cam.proj()

	onPlane := func(pts []Vec2, y float64) []Vec2 {
		out := make([]Vec2, len(pts))
		for i, q := range pts {
			out[i] = p(q[0], y, q[1])
		}
		return out
	}
	face := fillet([]Vec2{{0, 0}, {padlockWidth, 0}, {padlockWidth, padlockHeight}, {0, padlockHeight}}, []float64{14, 14, 7, 7}, 12)
	const x1, z1 = padlockWidth - padlockBevel, padlockHeight - padlockBevel
	inner := padlockSamples(fillet(
		[]Vec2{{padlockBevel, padlockBevel}, {x1, padlockBevel}, {x1, z1}, {padlockBevel, z1}},
		[]float64{14 - padlockBevel, 14 - padlockBevel, 7 - padlockBevel, 7 - padlockBevel}, 12))
	viewX := math.Sqrt2 / 2 * math.Sqrt(3)
	var bevel []Vec2
	for _, q := range run(inner, func(q sample) bool { return q.nu*viewX+q.nv > 0 }) {
		bevel = append(bevel, p(q.u, padlockDepth, q.v))
	}
	g := f.Root.group()
	g.solid().put(solidPath{
		sil:    poly(hull(append(onPlane(face, 0), onPlane(face, padlockDepth)...))),
		crease: open(bevel),
	})

	const keyX, keyZ = padlockWidth / 2, padlockHeight * 0.56
	const slotZ = keyZ - 12
	neck := math.Asin(padlockSlotRadius / padlockKeyRadius)
	var keyway []Vec2
	for i := range 21 {
		sin, cos := math.Sincos(-math.Pi/2 + neck + (2*math.Pi-2*neck)*float64(i)/20)
		keyway = append(keyway, Vec2{keyX + padlockKeyRadius*cos, keyZ + padlockKeyRadius*sin})
	}
	for i := range 7 {
		sin, cos := math.Sincos(math.Pi + math.Pi*float64(i)/6)
		keyway = append(keyway, Vec2{keyX + padlockSlotRadius*cos, slotZ + padlockSlotRadius*sin})
	}
	g.path(Hollow, poly(onPlane(keyway, padlockDepth)))

	hole := circ(padlockBar+1.3, 20)
	for _, x := range []float64{padlockLongLegX, padlockLongLegX + padlockSpan} {
		rimPts := make([]Vec2, len(hole))
		for i, q := range hole {
			rimPts[i] = p(x+q.u, padlockLegY+q.v, padlockHeight)
		}
		g.path(Hollow|Low, poly(rimPts))
	}

	bar := g.path(Edge, nil)
	ajar := padlockLiftShare + (1-padlockLiftShare)*(0.5-math.Sin(math.Asin(1-2*padlockRestTurn/padlockSwing)/3))

	sp := newSpring(ajar, 0.002)
	drawn := math.NaN()
	draw := func() {
		if sp.x == drawn {
			return
		}
		drawn = sp.x
		var line []Vec2
		for _, q := range padlockShackle(padlockPose(sp.x)) {
			line = append(line, p(q[0], q[1], q[2]))
		}
		bar.Path = padlockTube(line, padlockBar*padlockScale)
	}
	f.tick = func(dt, _ float64) bool {
		moving := f.step(sp, dt)
		draw()
		return moving
	}
	draw()

	centre := p(padlockWidth/2, padlockDepth/2, padlockHeight/2)
	over := false
	retarget := func() {
		lift, _ := padlockPose(sp.t)
		bar.light(!over || lift >= padlockSink)
	}
	retarget()

	f.move = func(at Vec2, _ float64) {
		over = true
		sp.t = clamp((padlockFar-math.Hypot(at[0]-centre[0], at[1]-centre[1]))/(padlockFar-padlockNear), 0, 1)
		retarget()
	}
	f.leave = func(float64) {
		over = false
		sp.t = ajar
		retarget()
	}
	return f
}
