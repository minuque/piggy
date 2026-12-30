package hairline

import "math"

const (
	drawerCount    = 3
	drawerWidth    = 54.0
	drawerDepth    = 60.0
	drawerPlinth   = 5.0
	drawerMargin   = 3.0
	drawerPitch    = 26.0
	drawerGap      = 1.6
	drawerFront    = 2.4
	drawerWall     = 1.3
	drawerInset    = 3.2
	drawerLow      = 2.2
	drawerHigh     = 3.6
	drawerDivider  = 2.6
	drawerBottom   = drawerPlinth + drawerMargin
	drawerHeight   = drawerBottom + drawerCount*drawerPitch + drawerMargin
	drawerPull     = 22.0
	drawerPullMax  = 34.0
	drawerRestPull = drawerPull * 0.7
)

type drawerBox struct {
	z0, z1                           float64
	floor, left, divs, right, border *Node
	front, handle                    solid
	pull                             *tween
	drawn                            float64
}

func newDrawer() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 2.1)
	out := drawerDepth + drawerPullMax + drawerFront
	bounds := []vec3{
		{0, 0, 0}, {drawerWidth, 0, 0}, {0, 0, drawerHeight}, {drawerWidth, 0, drawerHeight},
		{drawerWidth, drawerDepth, 0}, {0, out, drawerBottom},
		{0, out, drawerHeight - drawerMargin}, {drawerWidth, out, drawerBottom},
	}
	for _, e := range bounds[:len(bounds):len(bounds)] {
		bounds = append(bounds, vec3{drawerWidth - e[0], drawerDepth - e[1], drawerHeight - e[2]})
	}
	cam.fit(bounds, 200, 166)
	p, front := cam.proj(), cam.facing()

	g := f.Root.group()
	outer, inner := rings(3, 3, drawerWidth-3, drawerDepth-3, 2.4, 1)
	g.solid().put(prism(p, front, outer, inner, 0, drawerPlinth))
	outer, inner = rings(0, 0, drawerWidth, drawerDepth, 3, 1.4)
	g.solid().put(prism(p, front, outer, inner, drawerPlinth, drawerHeight))

	const x0, x1 = drawerMargin + drawerInset, drawerWidth - drawerMargin - drawerInset
	onFace := func(r ring, y float64) []Vec2 {
		pts := make([]Vec2, len(r))
		for i, q := range r {
			pts[i] = p(q.u, y, q.v)
		}
		return pts
	}
	var recess Path
	for k := range drawerCount {
		z := drawerBottom + float64(k)*drawerPitch + drawerGap/2
		recess = append(recess, poly(onFace(rrect(x0-0.8, z+drawerLow-0.8, x1+0.8, z+drawerPitch-drawerGap-drawerHigh+1.4, 0.8, 2), drawerDepth))...)
	}
	g.path(Hollow|Low, recess)

	drawers := make([]*drawerBox, drawerCount)
	for k := range drawers {
		z0 := drawerBottom + float64(k)*drawerPitch + drawerGap/2
		dg := g.group()
		drawers[k] = &drawerBox{
			z0: z0, z1: z0 + drawerPitch - drawerGap,
			floor: dg.path(Low, nil), left: dg.path(Low, nil), divs: dg.path(Low, nil), right: dg.path(Low, nil),
			border: dg.path(Hollow|Edge, nil),
			front:  dg.solid(), handle: dg.solid(),
			pull: newTween(0, tweenDefault), drawn: math.NaN(),
		}
	}
	box := func(a, b, y0, y1, z0, z1, r float64) Path {
		if y1-y0 < 0.05 {
			return nil
		}
		return prism(p, front, rrect(a, y0, b, y1, r, 3), nil, z0, z1).sil
	}
	visible := func(q sample) bool { return 0.375*q.nu+0.307*q.nv > 0 }
	draw := func(d *drawerBox, o float64) {
		if o == d.drawn {
			return
		}
		d.drawn = o
		zb, zt := d.z0+drawerLow, d.z1-drawerHigh
		yb := drawerDepth + o
		yf := yb + drawerFront
		d.floor.Path = box(x0, x1, drawerDepth, yb, zb, zb+drawerWall, 0.6)
		d.left.Path = box(x0, x0+drawerWall, drawerDepth, yb, zb+drawerWall, zt, 0.5)
		third := (x1 - x0) / 3
		d.divs.Path = join(
			box(x0+third-0.5, x0+third+0.5, drawerDepth, yb, zb+drawerWall, zt-drawerDivider, 0.4),
			box(x0+2*third-0.5, x0+2*third+0.5, drawerDepth, yb, zb+drawerWall, zt-drawerDivider, 0.4),
		)
		d.right.Path = box(x1-drawerWall, x1, drawerDepth, yb, zb+drawerWall, zt, 0.5)
		d.border.Path = box(x0, x1, drawerDepth, yb, zb, zt, 0.8)

		face := rrect(drawerMargin, d.z0, drawerWidth-drawerMargin, d.z1, 1.6, 4)
		lip := rrect(drawerMargin+1, d.z0+1, drawerWidth-drawerMargin-1, d.z1-1, 1, 4)
		d.front.put(solidPath{
			sil:    poly(hull(append(onFace(face, yb), onFace(face, yf)...))),
			crease: open(onFace(run(lip, visible), yf)),
		})
		zp, xm := (d.z0+d.z1)/2, drawerWidth/2
		outer, inner := rings(xm-9, yf, xm+9, yf+2.6, 1.3, 0.6)
		d.handle.put(prism(p, front, outer, inner, zp-1.3, zp+1.3))
	}
	f.tick = func(_, now float64) bool {
		moving := false
		for _, d := range drawers {
			draw(d, f.at(d.pull, now))
			moving = moving || !f.done(d.pull, now)
		}
		return moving
	}

	picked := -2
	choose := func(at int, now float64) {
		if at == picked {
			return
		}
		picked = at
		active, reach := at, drawerPull
		if at < 0 {
			active, reach = 1, drawerRestPull
		}
		for k, d := range drawers {
			to := 0.0
			if k == active {
				to = reach
			}
			f.aim(d.pull, to, now, 0)
			d.front.sil.light(k == active)
		}
	}
	drawers[1].pull = newTween(drawerRestPull, tweenDefault)
	choose(-1, longAgo)
	f.tick(0, 0)

	sin, cos := math.Sincos(cam.az)
	zf := math.Sqrt(1 - cam.k*cam.k)
	onFront := func(at Vec2, yf float64) (x, z float64) {
		x = (at[0]-cam.ox)/(cam.s*cos) + yf*sin/cos
		return x, ((x*sin+yf*cos)*cam.k - (at[1]-cam.oy)/cam.s) / zf
	}
	pick := func(at Vec2) int {
		for k := drawerCount - 1; k >= 0; k-- {
			yf := drawerDepth + drawerFront
			if k == 1 {
				yf += drawerRestPull
			}
			x, z := onFront(at, yf)
			if x >= drawerMargin && x <= drawerWidth-drawerMargin && z >= drawers[k].z0 && z <= drawers[k].z1 {
				return k
			}
		}
		_, z := onFront(at, drawerDepth+drawerFront)
		best, nearest := 0, math.Inf(1)
		for k, d := range drawers {
			if gap := math.Abs(z - (d.z0+d.z1)/2); gap < nearest {
				best, nearest = k, gap
			}
		}
		return best
	}
	f.move = func(at Vec2, now float64) { choose(pick(at), now) }
	f.leave = func(now float64) { choose(-1, now) }
	return f
}
