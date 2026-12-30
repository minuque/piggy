package hairline

import (
	"math"
	"slices"
)

const (
	laptopWidth     = 150.0
	laptopDepth     = 106.0
	laptopBase      = 4.0
	laptopLid       = 2.4
	laptopHinge     = laptopBase + laptopLid/2
	laptopRadius    = 7.0
	laptopBevel     = 1.1
	laptopShut      = 15.0
	laptopRest      = 100.0
	laptopWidest    = 125.0
	laptopBezel     = 4.2
	laptopChin      = 7.5
	laptopKey       = 8.6
	laptopKeyTop    = 6.0
	laptopScreenTop = laptopDepth - laptopBezel
	laptopWindowX0  = 30.0
	laptopWindowX1  = 104.0
	laptopWindowV0  = laptopChin + 16
	laptopWindowV1  = laptopScreenTop - 12
)

type laptopRect struct{ x0, y0, x1, y1 float64 }

func laptopKeys() (keys []laptopRect, bottom, left float64) {
	left = (laptopWidth - 14.5*laptopKey) / 2
	row := func(y, h float64, widths ...float64) {
		x := left
		for _, w := range widths {
			keys = append(keys, laptopRect{x, y, x + w*laptopKey, y + h})
			x += w * laptopKey
		}
	}
	functions := slices.Repeat([]float64{14.5 / 14}, 14)
	row(laptopKeyTop, laptopKey*0.6, functions...)
	y := laptopKeyTop + laptopKey*0.6
	ones := func(n int) []float64 { return slices.Repeat([]float64{1}, n) }
	for _, widths := range [][]float64{
		append(ones(13), 1.5),
		append([]float64{1.5}, ones(13)...),
		slices.Concat([]float64{1.75}, ones(11), []float64{1.75}),
		slices.Concat([]float64{2.25}, ones(10), []float64{2.25}),
	} {
		row(y, laptopKey, widths...)
		y += laptopKey
	}
	row(y, laptopKey, 1, 1, 1, 1.25, 5, 1.25, 1)
	ax, half := left+11.5*laptopKey, laptopKey/2
	keys = append(keys,
		laptopRect{ax, y + half, ax + laptopKey, y + laptopKey},
		laptopRect{ax + laptopKey, y, ax + 2*laptopKey, y + half},
		laptopRect{ax + laptopKey, y + half, ax + 2*laptopKey, y + laptopKey},
		laptopRect{ax + 2*laptopKey, y + half, ax + 3*laptopKey, y + laptopKey},
	)
	return keys, y + laptopKey, left
}

func laptopLidPoint(degrees, u, v, w float64) vec3 {
	sin, cos := math.Sincos(rad(degrees))
	return vec3{u, v*cos - w*sin, laptopHinge + v*sin + w*cos}
}

func newLaptop() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 1.3)
	bounds := []vec3{{0, 0, 0}, {laptopWidth, 0, 0}, {0, laptopDepth, 0}, {laptopWidth, laptopDepth, 0}}
	for _, degrees := range []float64{laptopShut, 90, laptopRest, laptopWidest} {
		for _, u := range []float64{0, laptopWidth} {
			for _, v := range []float64{0, laptopDepth} {
				for _, w := range []float64{-laptopLid / 2, laptopLid / 2} {
					bounds = append(bounds, laptopLidPoint(degrees, u, v, w))
				}
			}
		}
	}
	cam.fit(bounds, 200, 166)
	p, front := cam.proj(), cam.facing()

	o, ex, ey, ez := p(0, 0, 0), p(1, 0, 0), p(0, 1, 0), p(0, 0, 1)
	r1 := vec3{ex[0] - o[0], ey[0] - o[0], ez[0] - o[0]}
	r2 := vec3{ex[1] - o[1], ey[1] - o[1], ez[1] - o[1]}
	eye := vec3{r1[1]*r2[2] - r1[2]*r2[1], r1[2]*r2[0] - r1[0]*r2[2], r1[0]*r2[1] - r1[1]*r2[0]}
	if eye[2] < 0 {
		eye = vec3{-eye[0], -eye[1], -eye[2]}
	}
	seen := func(x, y, z float64) bool { return x*eye[0]+y*eye[1]+z*eye[2] > 0 }

	g := f.Root.group()
	outer, inner := rings(0, 0, laptopWidth, laptopDepth, laptopRadius, laptopBevel)
	g.solid().put(prism(p, front, outer, inner, 0, laptopBase))
	onBase := func(r ring) Path { return poly(p.ringAt(r, laptopBase)) }
	keys, bottom, left := laptopKeys()
	var caps Path
	for _, k := range keys {
		caps = append(caps, onBase(rrect(k.x0+0.5, k.y0+0.5, k.x1-0.5, k.y1-0.5, 1.1, 2))...)
	}
	g.path(Hollow|Low, caps)
	g.path(Hollow, onBase(rrect(left-1.6, laptopKeyTop-1.6, laptopWidth-left+1.6, bottom+1.6, 3, 4)))
	g.path(Hollow, onBase(rrect(laptopWidth/2-35, laptopDepth-45, laptopWidth/2+35, laptopDepth-5, 3.2, 4)))

	lidGroup := g.group()
	lid := lidGroup.solid()
	screen := lidGroup.group()
	lid.sil.light(true)
	display, menu, dock := screen.path(Hollow, nil), screen.path(Hollow|Low, nil), screen.path(Hollow|Low, nil)
	window, panes := screen.path(0, nil), screen.path(Hollow|Low, nil)
	camera := screen.ellipse(Dot|Low, Vec2{}, 0.8, 0.8)
	var lights [3]*Node
	for k := range lights {
		lights[k] = screen.ellipse(Dot|Low, Vec2{}, 0.8, 0.8)
	}

	drawn := math.NaN()
	draw := func(degrees float64) {
		if degrees == drawn {
			return
		}
		drawn = degrees
		at := func(u, v, w float64) Vec2 {
			q := laptopLidPoint(degrees, u, v, w)
			return p(q[0], q[1], q[2])
		}
		on := func(u, v float64) Vec2 { return at(u, v, -laptopLid/2) }
		plane := func(r ring, w float64) []Vec2 {
			pts := make([]Vec2, len(r))
			for i, q := range r {
				pts[i] = at(q.u, q.v, w)
			}
			return pts
		}
		sin, cos := math.Sincos(rad(degrees))
		shows := seen(0, sin, -cos)
		faceW := laptopLid / 2
		if shows {
			faceW = -laptopLid / 2
		}
		wall := func(q sample) bool { return seen(q.nu, q.nv*cos, q.nv*sin) }
		lid.put(solidPath{
			sil:    poly(hull(append(plane(outer, -laptopLid/2), plane(outer, laptopLid/2)...))),
			crease: open(plane(run(inner, wall), faceW)),
		})
		if shows {
			lidGroup.Kids[0], lidGroup.Kids[1] = lid.g, screen
		} else {
			lidGroup.Kids[0], lidGroup.Kids[1] = screen, lid.g
		}
		face := func(r ring) Path {
			pts := make([]Vec2, len(r))
			for i, q := range r {
				pts[i] = on(q.u, q.v)
			}
			return poly(pts)
		}
		display.Path = face(rrect(laptopBezel, laptopChin, laptopWidth-laptopBezel, laptopScreenTop, 3, 4))
		menu.Path = seg(on(laptopBezel+1.5, laptopScreenTop-4), on(laptopWidth-laptopBezel-1.5, laptopScreenTop-4))
		dock.Path = face(rrect(laptopWidth/2-28, laptopChin+2.5, laptopWidth/2+28, laptopChin+8.5, 2.2, 4))
		window.Path = face(rrect(laptopWindowX0, laptopWindowV0, laptopWindowX1, laptopWindowV1, 2.6, 4))
		panes.Path = join(
			seg(on(laptopWindowX0, laptopWindowV1-6), on(laptopWindowX1, laptopWindowV1-6)),
			seg(on(laptopWindowX0+20, laptopWindowV0), on(laptopWindowX0+20, laptopWindowV1-6)),
		)
		camera.Center = on(laptopWidth/2, laptopDepth-laptopBezel/2)
		for k, dot := range lights {
			dot.Center = on(laptopWindowX0+4+float64(k)*3.4, laptopWindowV1-3)
		}
	}

	hinge := newSpring(laptopRest, 0.05)
	f.tick = func(dt, _ float64) bool {
		moving := f.step(hinge, dt)
		draw(hinge.x)
		return moving
	}
	f.tick(0, 0)

	yTop := p(laptopWidth/2, 0, laptopHinge+laptopDepth)[1] + 12
	yBottom := p(laptopWidth/2, laptopDepth, 0)[1] - 12
	f.move = func(at Vec2, now float64) {
		laptopStartClock(f, now)
		hinge.t = lerp(laptopWidest, laptopShut, clamp((at[1]-yTop)/(yBottom-yTop), 0, 1))
	}
	f.leave = func(now float64) {
		laptopStartClock(f, now)
		hinge.t = laptopRest
	}
	return f
}

func laptopStartClock(f *Figure, now float64) {
	if !f.awake {
		f.last = now
	}
}
