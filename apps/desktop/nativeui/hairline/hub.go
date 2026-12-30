package hairline

import (
	"cmp"
	"math"
	"slices"
)

const (
	hubPitch   = 52.0
	hubTileH   = 10.0
	hubTileT   = 3.0
	hubCore    = 18.0
	hubCoreT   = 8.0
	hubStagger = 70.0
	hubHit     = 40.0
	hubRise    = 16.0
	hubRiseMax = 24.0
	hubFloor   = 3*hubPitch/2 - 4
)

var (
	hubFall   = [5]float64{1, 0.5, 0.2, 0.06, 0}
	hubJitter = [8]Vec2{{2, -2}, {-2, 1.5}, {1.5, 2.5}, {-2.5, -1}, {2, 1.5}, {-1.5, 2}, {2.5, -1.5}, {-2, -2.5}}
	hubCells  = [8]Vec2{{-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}}
)

type hubMotion struct{ k, c float64 }

var (
	hubUp      = hubMotion{70, 14}
	hubDown    = hubMotion{40, 12.4}
	hubDraw    = hubMotion{120, 21}
	hubRetract = hubMotion{36, 11.6}
)

func (m hubMotion) apply(sp *spring) { sp.k, sp.c = m.k, m.c }

type hubTile struct {
	k, n               int
	x, y, from, to     float64
	rise, link         *spring
	weight             *tween
	drawn, due, target float64
	pending, lit       bool
	outline, inner     ring
	body               solid
	slot, line         *Node
}

func hubInset(cam *camera, r ring, d float64) ring {
	const round = 1.0
	sin, cos := math.Sincos(cam.az)
	k, depth := cam.k, d+round
	var out ring
	put := func(x, y, a, b float64) {
		nu, nv := cos*a+k*sin*b, k*cos*b-sin*a
		length := math.Hypot(nu, nv)
		out = append(out, sample{x*cos + (y/k)*sin, (y/k)*cos - x*sin, nu / length, nv / length})
	}
	view := make([][4]float64, len(r))
	for i, q := range r {
		a, b := q.nu*cos-q.nv*sin, (q.nu*sin+q.nv*cos)/k
		length := math.Hypot(a, b)
		view[i] = [4]float64{q.u*cos - q.v*sin, (q.u*sin + q.v*cos) * k, a / length, b / length}
	}
	var kept [][4]float64
	for _, v := range view {
		x, y := v[0]-depth*v[2], v[1]-depth*v[3]
		if !slices.ContainsFunc(view, func(t [4]float64) bool { return (x-t[0])*t[2]+(y-t[1])*t[3] >= 1e-6-depth }) {
			kept = append(kept, [4]float64{x, y, v[2], v[3]})
		}
	}
	for i, at := range kept {
		x, y, a, b := at[0], at[1], at[2], at[3]
		next := kept[(i+1)%len(kept)]
		nx, ny, na, nb := next[0], next[1], next[2], next[3]
		turn := math.Atan2(a*nb-b*na, a*na+b*nb)
		put(x+round*a, y+round*b, a, b)
		if math.Abs(turn) < 0.1 {
			continue
		}
		h, nh, det := x*a+y*b, nx*na+ny*nb, a*nb-b*na
		px, py := (h*nb-nh*b)/det, (a*nh-na*h)/det
		steps := int(math.Ceil(math.Abs(turn) / 0.2))
		for j := range steps + 1 {
			s, c := math.Sincos(math.Atan2(b, a) + turn*float64(j)/float64(steps))
			put(px+round*c, py+round*s, c, s)
		}
	}
	return out
}

func hubSlab(p projector, front side, outer, inner ring, z0, z1 float64) solidPath {
	out := solidPath{sil: join(
		poly(hull(append(p.ringAt(outer, z1), p.ringAt(outer, z0)...))),
		open(p.ringAt(run(outer, front), z1)),
	)}
	if inner != nil {
		out.crease = poly(p.ringAt(inner, z1))
	}
	return out
}

func hubInside(outline []Vec2, q Vec2) bool {
	turned := 0.0
	for i, a := range outline {
		b := outline[(i+1)%len(outline)]
		c := (b[0]-a[0])*(q[1]-a[1]) - (b[1]-a[1])*(q[0]-a[0])
		if c*turned < 0 {
			return false
		}
		if c != 0 {
			turned = c
		}
	}
	return true
}

func newHub() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 1.76)
	const edge = hubFloor
	bounds := []vec3{{-edge, -edge, 0}, {edge, -edge, 0}, {edge, edge, 0}, {-edge, edge, 0}}
	var centres [8]Vec2
	for k, cell := range hubCells {
		x, y := cell[0]*hubPitch+hubJitter[k][0], cell[1]*hubPitch+hubJitter[k][1]
		centres[k] = Vec2{x, y}
		const top = hubRiseMax*1.15 + hubTileT
		bounds = append(bounds, vec3{x - hubTileH, y - hubTileH, top}, vec3{x + hubTileH, y + hubTileH, top})
	}
	cam.fit(bounds, 200, 166)
	p, front := cam.proj(), cam.facing()

	g := f.Root.group()
	var grid Path
	for v := -edge; v <= edge+1; v += hubPitch / 2 {
		grid = append(grid, join(seg(p(v, -edge, 0), p(v, edge, 0)), seg(p(-edge, v, 0), p(edge, v, 0)))...)
	}
	g.path(Hollow|Low, grid)

	tiles := make([]*hubTile, len(centres))
	for k, c := range centres {
		t := &hubTile{k: k, x: c[0], y: c[1], rise: newSpring(0, 0.01), link: newSpring(0, 0.002), weight: newTween(0, 220), drawn: math.NaN()}
		hubUp.apply(t.rise)
		hubDraw.apply(t.link)
		tiles[k] = t
	}
	order := slices.Clone(tiles)
	slices.SortStableFunc(order, func(a, b *hubTile) int { return cmp.Compare(math.Atan2(a.y, a.x), math.Atan2(b.y, b.x)) })
	for n, t := range order {
		t.n = n
	}

	var corners []Vec2
	for _, c := range []Vec2{{-hubCore, -hubCore}, {hubCore, -hubCore}, {hubCore, hubCore}, {-hubCore, hubCore}} {
		corners = append(corners, p(c[0], c[1], 0), p(c[0], c[1], hubCoreT))
	}
	rim := hull(corners)
	for _, t := range tiles {
		m := max(math.Abs(t.x), math.Abs(t.y))
		t.from, t.to = hubCore/m, 1-hubTileH/m
		u := t.from
		for u < t.to-0.05 && hubInside(rim, p(t.x*u, t.y*u, 0)) {
			u += 0.005
		}
		t.from = min(u+0.01, t.to-0.1)
		length := math.Hypot(t.x, t.y) * (t.to - t.from)
		n := max(2, math.Round(length/6))
		var dashes Path
		for i := range int(n) {
			u0 := t.from + (t.to-t.from)*(float64(i)+0.15)/n
			u1 := t.from + (t.to-t.from)*(float64(i)+0.65)/n
			dashes = append(dashes, seg(p(t.x*u0, t.y*u0, 0), p(t.x*u1, t.y*u1, 0))...)
		}
		g.path(Hollow, dashes)
	}
	for _, t := range tiles {
		t.slot, t.line = g.path(Hollow|Low, nil), g.path(Hollow|Lit, nil)
	}

	var mark *Node
	painted := append(slices.Clone(tiles), nil)
	depth := func(t *hubTile) float64 {
		if t == nil {
			return 0
		}
		return t.x + t.y
	}
	slices.SortStableFunc(painted, func(a, b *hubTile) int { return cmp.Compare(depth(a), depth(b)) })
	closed := func(r ring) Path { return open(p.ringAt(append(slices.Clone(r), r[0]), hubCoreT)) }
	for _, t := range painted {
		if t == nil {
			r := rrect(-hubCore, -hubCore, hubCore, hubCore, 7, 8)
			g.solid().put(hubSlab(p, front, r, hubInset(cam, r, 1.3), 0, hubCoreT))
			g.path(Hollow|Low, closed(hubInset(cam, r, 2.8)))
			mark = g.path(Hollow|Lit, closed(rrect(-7, -7, 7, 7, 2, 8)))
			continue
		}
		t.outline = rrect(t.x-hubTileH, t.y-hubTileH, t.x+hubTileH, t.y+hubTileH, 4, 8)
		t.inner = hubInset(cam, t.outline, 1.1)
		t.body = g.solid()
	}

	core, coreLit := newTween(1, 240), true
	draw := func(t *hubTile, now float64) {
		z, l, w := max(0, t.rise.x), clamp(t.link.x, 0, 1), f.at(t.weight, now)
		if z != t.drawn {
			t.drawn = z
			t.body.put(hubSlab(p, front, t.outline, t.inner, z, z+hubTileT))
			t.slot.Path = nil
			if z > 0.4 {
				t.slot.Path = poly(p.ringAt(t.outline, 0))
			}
		}
		if (w > 0.5) != t.lit {
			t.lit = w > 0.5
			t.body.sil.light(t.lit)
		}
		t.line.Path = nil
		if l > 0.002 {
			e := t.from + (t.to-t.from)*l
			t.line.Path = seg(p(t.x*t.from, t.y*t.from, 0), p(t.x*e, t.y*e, 0))
		}
	}
	f.tick = func(dt, now float64) bool {
		moving := false
		for _, t := range tiles {
			if t.pending {
				if now >= t.due {
					t.pending = false
					motion := hubDown
					if t.target > t.rise.t {
						motion = hubUp
					}
					motion.apply(t.rise)
					t.rise.t = t.target
				} else {
					moving = true
				}
			}
			rising := f.step(t.rise, dt)
			linking := f.step(t.link, dt)
			moving = moving || rising || linking || !f.done(t.weight, now)
			draw(t, now)
		}
		if lit := f.at(core, now) > 0.5; lit != coreLit {
			coreLit = lit
			mark.Class = Hollow | Low
			if lit {
				mark.Class = Hollow | Lit
			}
		}
		return moving || !f.done(core, now)
	}
	f.tick(0, 0)

	var tops [8]Vec2
	for k, t := range tiles {
		tops[k] = p(t.x, t.y, hubTileT)
	}
	centre := p(0, 0, hubCoreT)
	distance := func(a, b Vec2) float64 { return math.Hypot(a[0]-b[0], a[1]-b[1]) }
	active := -1
	hit := func(at Vec2) int {
		if distance(at, centre) < 30 {
			return -1
		}
		found, best := -1, hubHit
		for k, q := range tops {
			if m := distance(at, q); m < best {
				found, best = k, m
			}
		}
		if found != active && active >= 0 {
			if held := distance(at, tops[active]); held < hubHit && best > 0.8*held {
				return active
			}
		}
		return found
	}
	choose := func(a int, now float64) {
		if a == active {
			return
		}
		var from int
		if a >= 0 {
			from = tiles[a].n
		} else {
			from = tiles[active].n
		}
		active = a
		for _, t := range tiles {
			hop := min((t.n-from+8)%8, (from-t.n+8)%8)
			target := 0.0
			if a >= 0 {
				target = hubRise * hubFall[hop]
			}
			delay := 0.0
			switch {
			case f.reduced:
			case target > t.target:
				delay = float64(hop) * hubStagger
			case a < 0:
				delay = float64(4-hop) * 25
			case hop == 0:
				delay = 60
			}
			t.target, t.due, t.pending = target, now+delay, true
			motion, to, lead := hubRetract, 0.0, 0.0
			t.weight.dur = 260
			if t.k == a {
				motion, to, lead = hubDraw, 1, 60
				t.weight.dur = 220
			}
			motion.apply(t.link)
			t.link.t = to
			f.aim(t.weight, to, now, lead)
		}
		to, lead := 0.0, 0.0
		core.dur = 200
		if a < 0 {
			to, lead, core.dur = 1, 180, 280
		}
		f.aim(core, to, now, lead)
	}
	f.move = func(at Vec2, now float64) {
		plugWake(f, now)
		choose(hit(at), now)
	}
	f.leave = func(now float64) {
		plugWake(f, now)
		choose(-1, now)
	}
	return f
}
