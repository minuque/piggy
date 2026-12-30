package hairline

import (
	"cmp"
	"math"
	"slices"
)

type Vec2 [2]float64

type vec3 [3]float64

type sample struct{ u, v, nu, nv float64 }

type ring []sample

type projector func(x, y, z float64) Vec2

type side func(sample) bool

type camera struct{ az, k, s, ox, oy float64 }

type Subpath struct {
	Points []Vec2
	Closed bool
}

type Path []Subpath

func clamp(v, a, b float64) float64 { return max(a, min(b, v)) }

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func rad(d float64) float64 { return d * math.Pi / 180 }

func poly(pts []Vec2) Path { return Path{{Points: pts, Closed: true}} }

func seg(a, b Vec2) Path { return Path{{Points: []Vec2{a, b}}} }

func open(pts []Vec2) Path {
	if len(pts) < 2 {
		return nil
	}
	return Path{{Points: pts}}
}

func join(paths ...Path) Path { return slices.Concat(paths...) }

func newCamera(azDeg, k, s float64) *camera { return &camera{az: rad(azDeg), k: k, s: s} }

func (c *camera) proj() projector {
	sin, cos := math.Sincos(c.az)
	zf := math.Sqrt(1 - c.k*c.k)
	ox, oy, s, k := c.ox, c.oy, c.s, c.k
	return func(x, y, z float64) Vec2 {
		return Vec2{ox + s*(x*cos-y*sin), oy + s*((x*sin+y*cos)*k-z*zf)}
	}
}

func (c *camera) unproj(sx, sy, z float64) Vec2 {
	sin, cos := math.Sincos(c.az)
	zf := math.Sqrt(1 - c.k*c.k)
	x, y := (sx-c.ox)/c.s, ((sy-c.oy)/c.s+z*zf)/c.k
	return Vec2{x*cos + y*sin, -x*sin + y*cos}
}

func (c *camera) fit(pts []vec3, cx, cy float64) {
	c.ox, c.oy = 0, 0
	p := c.proj()
	x0, x1, y0, y1 := 1e9, -1e9, 1e9, -1e9
	for _, q := range pts {
		at := p(q[0], q[1], q[2])
		x0, x1 = min(x0, at[0]), max(x1, at[0])
		y0, y1 = min(y0, at[1]), max(y1, at[1])
	}
	c.ox, c.oy = cx-(x0+x1)/2, cy-(y0+y1)/2
}

func (c *camera) facing() side {
	sin, cos := math.Sincos(c.az)
	return func(q sample) bool { return q.nu*sin+q.nv*cos >= -1e-6 }
}

func rrect(u0, v0, u1, v1, r float64, n int) ring {
	r = max(0, min(r, (u1-u0)/2, (v1-v0)/2))
	corners := [4]vec3{{u1 - r, v1 - r, 0}, {u0 + r, v1 - r, 90}, {u0 + r, v0 + r, 180}, {u1 - r, v0 + r, 270}}
	out := make(ring, 0, 4*(n+1))
	for _, c := range corners {
		for k := range n + 1 {
			sin, cos := math.Sincos(rad(c[2] + 90*float64(k)/float64(n)))
			out = append(out, sample{c[0] + r*cos, c[1] + r*sin, cos, sin})
		}
	}
	return out
}

func circ(r float64, n int) ring {
	out := make(ring, n)
	for k := range out {
		sin, cos := math.Sincos(float64(k) / float64(n) * math.Pi * 2)
		out[k] = sample{r * cos, r * sin, cos, sin}
	}
	return out
}

func hull(input []Vec2) []Vec2 {
	pts := slices.Clone(input)
	slices.SortStableFunc(pts, func(a, b Vec2) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	})
	chain := func(seq func(yield func(int, Vec2) bool)) []Vec2 {
		var out []Vec2
		for _, p := range seq {
			for len(out) > 1 {
				o, a := out[len(out)-2], out[len(out)-1]
				if (a[0]-o[0])*(p[1]-o[1])-(a[1]-o[1])*(p[0]-o[0]) > 0 {
					break
				}
				out = out[:len(out)-1]
			}
			out = append(out, p)
		}
		return out[:max(0, len(out)-1)]
	}
	return append(chain(slices.All(pts)), chain(slices.Backward(pts))...)
}

func (p projector) ringAt(r ring, z float64) []Vec2 {
	out := make([]Vec2, len(r))
	for i, q := range r {
		out[i] = p(q.u, q.v, z)
	}
	return out
}

func run(r ring, keep side) ring {
	n := len(r)
	start := -1
	for i := range r {
		if keep(r[i]) && !keep(r[(i+n-1)%n]) {
			start = i
			break
		}
	}
	if start < 0 {
		if n > 0 && keep(r[0]) {
			return slices.Clone(r)
		}
		return nil
	}
	var out ring
	for k := 0; k < n && keep(r[(start+k)%n]); k++ {
		out = append(out, r[(start+k)%n])
	}
	return out
}

type solidPath struct{ sil, crease Path }

func prism(p projector, front side, outer, inner ring, z0, z1 float64) solidPath {
	out := solidPath{sil: poly(hull(append(p.ringAt(outer, z1), p.ringAt(outer, z0)...)))}
	if inner != nil {
		out.crease = open(p.ringAt(run(inner, front), z1))
	}
	return out
}

func rings(x0, y0, x1, y1, r, b float64) (outer, inner ring) {
	return rrect(x0, y0, x1, y1, r, 4), rrect(x0+b, y0+b, x1-b, y1-b, max(0.3, r-b), 4)
}

func extremes(p projector, r ring) [3]sample {
	pts := p.ringAt(r, 0)
	var a, b, c int
	for k, q := range pts {
		if q[0] < pts[a][0] {
			a = k
		}
		if q[0] > pts[b][0] {
			b = k
		}
		if q[1] > pts[c][1] {
			c = k
		}
	}
	return [3]sample{r[a], r[b], r[c]}
}

func fillet(pts []Vec2, rs []float64, n int) []Vec2 {
	m := len(pts)
	out := make([]Vec2, 0, m*(n+1))
	for i, p := range pts {
		a, b := pts[(i+m-1)%m], pts[(i+1)%m]
		la, lb := math.Hypot(a[0]-p[0], a[1]-p[1]), math.Hypot(b[0]-p[0], b[1]-p[1])
		t := min(rs[i], la/2, lb/2)
		p1 := Vec2{p[0] + (a[0]-p[0])/la*t, p[1] + (a[1]-p[1])/la*t}
		p2 := Vec2{p[0] + (b[0]-p[0])/lb*t, p[1] + (b[1]-p[1])/lb*t}
		for k := range n + 1 {
			s := float64(k) / float64(n)
			w := 1 - s
			out = append(out, Vec2{
				w*w*p1[0] + 2*w*s*p[0] + s*s*p2[0],
				w*w*p1[1] + 2*w*s*p[1] + s*s*p2[1],
			})
		}
	}
	return out
}

func ghost(p projector, front side, r ring, z0, depth float64) Path {
	f := run(r, front)
	first, last := f[0], f[len(f)-1]
	return join(
		open(p.ringAt(f, z0-depth)),
		seg(p(first.u, first.v, z0), p(first.u, first.v, z0-depth)),
		seg(p(last.u, last.v, z0), p(last.u, last.v, z0-depth)),
	)
}
