package theme

import (
	"math"
	"regexp"
	"strconv"

	"github.com/egoist/mygo/ui"
)

type segKind uint8

const (
	segMove segKind = iota
	segLine
	segCubic
	segQuad
	segClose
)

type seg struct {
	kind segKind
	pts  [3][2]float64
}

type affine [6]float64

var identity = affine{1, 0, 0, 1, 0, 0}

func (m affine) apply(p [2]float64) [2]float64 {
	return [2]float64{m[0]*p[0] + m[2]*p[1] + m[4], m[1]*p[0] + m[3]*p[1] + m[5]}
}

func (m affine) then(n affine) affine {
	return affine{
		n[0]*m[0] + n[2]*m[1],
		n[1]*m[0] + n[3]*m[1],
		n[0]*m[2] + n[2]*m[3],
		n[1]*m[2] + n[3]*m[3],
		n[0]*m[4] + n[2]*m[5] + n[4],
		n[1]*m[4] + n[3]*m[5] + n[5],
	}
}

func scaleAbout(sx, sy, ox, oy float64) affine {
	return affine{sx, 0, 0, sy, ox - sx*ox, oy - sy*oy}
}

func poseAffine(p pose) affine {
	ox, oy := p.origin()
	rad := p.r * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	sx, sy := p.s*p.sx, p.s*p.sy
	a, b, c, d := cos*sx, sin*sx, -sin*sy, cos*sy
	return affine{a, b, c, d, p.x + ox - a*ox - c*oy, p.y + oy - b*ox - d*oy}
}

var pathToken = regexp.MustCompile(`[a-zA-Z]|-?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?`)

var pathArity = map[byte]int{'m': 2, 'l': 2, 'h': 1, 'v': 1, 'c': 6, 's': 4, 'q': 4, 't': 2, 'a': 7, 'z': 0}

func parseSegs(d string) []seg {
	toks := pathToken.FindAllString(d, -1)
	var out []seg
	var cur, start, lastCtrl [2]float64
	var prev byte
	cmd := byte(0)
	for i := 0; i < len(toks); {
		if c := toks[i][0]; (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			cmd = c
			i++
			if cmd == 'z' || cmd == 'Z' {
				out = append(out, seg{kind: segClose})
				cur = start
				prev = 'z'
				continue
			}
		}
		lower := cmd | 0x20
		n := pathArity[lower]
		if n == 0 || i+n > len(toks) {
			break
		}
		v := make([]float64, n)
		for j := range v {
			v[j], _ = strconv.ParseFloat(toks[i+j], 64)
		}
		i += n
		rel := cmd == lower
		pt := func(x, y float64) [2]float64 {
			if rel {
				return [2]float64{cur[0] + x, cur[1] + y}
			}
			return [2]float64{x, y}
		}
		switch lower {
		case 'm':
			cur = pt(v[0], v[1])
			start = cur
			out = append(out, seg{kind: segMove, pts: [3][2]float64{cur}})
			if rel {
				cmd = 'l'
			} else {
				cmd = 'L'
			}
		case 'l':
			cur = pt(v[0], v[1])
			out = append(out, seg{kind: segLine, pts: [3][2]float64{cur}})
		case 'h':
			x := v[0]
			if rel {
				x += cur[0]
			}
			cur = [2]float64{x, cur[1]}
			out = append(out, seg{kind: segLine, pts: [3][2]float64{cur}})
		case 'v':
			y := v[0]
			if rel {
				y += cur[1]
			}
			cur = [2]float64{cur[0], y}
			out = append(out, seg{kind: segLine, pts: [3][2]float64{cur}})
		case 'c':
			c1, c2, end := pt(v[0], v[1]), pt(v[2], v[3]), pt(v[4], v[5])
			out = append(out, seg{kind: segCubic, pts: [3][2]float64{c1, c2, end}})
			lastCtrl, cur = c2, end
		case 's':
			c1 := cur
			if prev == 'c' || prev == 's' {
				c1 = [2]float64{2*cur[0] - lastCtrl[0], 2*cur[1] - lastCtrl[1]}
			}
			c2, end := pt(v[0], v[1]), pt(v[2], v[3])
			out = append(out, seg{kind: segCubic, pts: [3][2]float64{c1, c2, end}})
			lastCtrl, cur = c2, end
		case 'q':
			c1, end := pt(v[0], v[1]), pt(v[2], v[3])
			out = append(out, seg{kind: segQuad, pts: [3][2]float64{c1, end}})
			lastCtrl, cur = c1, end
		case 't':
			c1 := cur
			if prev == 'q' || prev == 't' {
				c1 = [2]float64{2*cur[0] - lastCtrl[0], 2*cur[1] - lastCtrl[1]}
			}
			end := pt(v[0], v[1])
			out = append(out, seg{kind: segQuad, pts: [3][2]float64{c1, end}})
			lastCtrl, cur = c1, end
		case 'a':
			end := pt(v[5], v[6])
			out = append(out, arcSegs(cur, end, v[0], v[1], v[2], v[3] != 0, v[4] != 0)...)
			cur = end
		}
		prev = lower
	}
	return out
}

func arcSegs(p0, p1 [2]float64, rx, ry, phiDeg float64, large, sweep bool) []seg {
	if p0 == p1 {
		return nil
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	if rx == 0 || ry == 0 {
		return []seg{{kind: segLine, pts: [3][2]float64{p1}}}
	}
	phi := phiDeg * math.Pi / 180
	cosP, sinP := math.Cos(phi), math.Sin(phi)
	dx, dy := (p0[0]-p1[0])/2, (p0[1]-p1[1])/2
	x1 := cosP*dx + sinP*dy
	y1 := -sinP*dx + cosP*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		s := math.Sqrt(l)
		rx, ry = rx*s, ry*s
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	k := math.Sqrt(math.Max(0, num/den))
	if large == sweep {
		k = -k
	}
	cx1, cy1 := k*rx*y1/ry, -k*ry*x1/rx
	cx := cosP*cx1 - sinP*cy1 + (p0[0]+p1[0])/2
	cy := sinP*cx1 + cosP*cy1 + (p0[1]+p1[1])/2
	angle := func(ux, uy, vx, vy float64) float64 {
		a := math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
		return a
	}
	t1 := angle(1, 0, (x1-cx1)/rx, (y1-cy1)/ry)
	dt := angle((x1-cx1)/rx, (y1-cy1)/ry, (-x1-cx1)/rx, (-y1-cy1)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dt) / (math.Pi / 2)))
	step := dt / float64(n)
	alpha := 4.0 / 3 * math.Tan(step/4)
	at := func(t float64) ([2]float64, [2]float64) {
		ex, ey := rx*math.Cos(t), ry*math.Sin(t)
		tx, ty := -rx*math.Sin(t), ry*math.Cos(t)
		return [2]float64{cosP*ex - sinP*ey + cx, sinP*ex + cosP*ey + cy},
			[2]float64{cosP*tx - sinP*ty, sinP*tx + cosP*ty}
	}
	out := make([]seg, 0, n)
	for i := range n {
		a, b := t1+float64(i)*step, t1+float64(i+1)*step
		pa, da := at(a)
		pb, db := at(b)
		if i == n-1 {
			pb = p1
		}
		out = append(out, seg{kind: segCubic, pts: [3][2]float64{
			{pa[0] + alpha*da[0], pa[1] + alpha*da[1]},
			{pb[0] - alpha*db[0], pb[1] - alpha*db[1]},
			pb,
		}})
	}
	return out
}

func segBounds(segs []seg) (minX, minY, maxX, maxY float64) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	add := func(p [2]float64) {
		minX, maxX = math.Min(minX, p[0]), math.Max(maxX, p[0])
		minY, maxY = math.Min(minY, p[1]), math.Max(maxY, p[1])
	}
	for _, s := range segs {
		switch s.kind {
		case segMove, segLine:
			add(s.pts[0])
		case segQuad:
			add(s.pts[0])
			add(s.pts[1])
		case segCubic:
			add(s.pts[0])
			add(s.pts[1])
			add(s.pts[2])
		}
	}
	return
}

func buildPath(segs []seg, m affine) *ui.Path {
	return emitPath(&ui.Path{}, segs, m)
}

func emitPath(p *ui.Path, segs []seg, m affine) *ui.Path {
	f := func(q [2]float64) (float32, float32) {
		r := m.apply(q)
		return float32(r[0]), float32(r[1])
	}
	for _, s := range segs {
		switch s.kind {
		case segMove:
			p.MoveTo(f(s.pts[0]))
		case segLine:
			p.LineTo(f(s.pts[0]))
		case segQuad:
			cx, cy := f(s.pts[0])
			x, y := f(s.pts[1])
			p.QuadTo(cx, cy, x, y)
		case segCubic:
			ax, ay := f(s.pts[0])
			bx, by := f(s.pts[1])
			x, y := f(s.pts[2])
			p.CubeTo(ax, ay, bx, by, x, y)
		case segClose:
			p.Close()
		}
	}
	return p
}
