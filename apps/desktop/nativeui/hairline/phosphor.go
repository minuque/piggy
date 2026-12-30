package hairline

import "math"

const (
	phosphorSide       = 7
	phosphorPitch      = 10.0
	phosphorMargin     = 8.0
	phosphorExtent     = phosphorMargin*2 + phosphorPitch*(phosphorSide-1)
	phosphorTile       = 5.0
	phosphorDot        = 2.5
	phosphorDrop       = 15.0
	phosphorBase       = 4.0
	phosphorOverhang   = 7.0
	phosphorFloor      = -phosphorDrop - phosphorBase
	phosphorAfterglow  = 520.0
	phosphorStillLevel = 0.8
	phosphorNeighbour  = 0.45
	phosphorStroke     = 3.0
	phosphorSettled    = 0.001
)

var phosphorStillRows = [phosphorSide]uint8{28, 34, 65, 65, 65, 34, 28}

func newPhosphor() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 2.12)
	const near, far = -phosphorOverhang, phosphorExtent + phosphorOverhang
	cam.fit([]vec3{
		{near, near, phosphorFloor}, {far, far, phosphorFloor - 6}, {far, near, phosphorFloor},
		{near, far, phosphorFloor}, {0, 0, phosphorTile},
	}, 200, 160)
	p, front := cam.proj(), cam.facing()
	g := f.Root.group()

	outer, inner := rings(near, near, far, far, 11, 1.8)
	g.path(Hollow|Faded, ghost(p, front, outer, phosphorFloor, 12))
	g.solid().put(prism(p, front, outer, inner, phosphorFloor, -phosphorDrop))
	outer, inner = rings(0, 0, phosphorExtent, phosphorExtent, 7, 1.3)
	var drops Path
	for _, q := range extremes(p, outer) {
		drops = append(drops, seg(p(q.u, q.v, 0), p(q.u, q.v, -phosphorDrop))...)
	}
	g.path(Hollow|Dashed, drops)
	g.solid().put(prism(p, front, outer, inner, 0, phosphorTile))
	g.path(Hollow|Low, poly(p.ringAt(rrect(3.5, 3.5, phosphorExtent-3.5, phosphorExtent-3.5, 4.5, 5), phosphorTile)))

	var glow, still [phosphorSide * phosphorSide]float64
	var dots [phosphorSide * phosphorSide]*Node
	for i := range dots {
		r, c := i/phosphorSide, i%phosphorSide
		still[i] = float64(phosphorStillRows[r]>>(phosphorSide-1-c)&1) * phosphorStillLevel
		dots[i] = g.flatDot(cam, phosphorDot, Dot)
		dots[i].Center = p(phosphorMargin+float64(c)*phosphorPitch, phosphorMargin+float64(r)*phosphorPitch, phosphorTile)
	}

	excite := func(at Vec2) {
		c := int(math.Round((at[0] - phosphorMargin) / phosphorPitch))
		r := int(math.Round((at[1] - phosphorMargin) / phosphorPitch))
		for _, splash := range [...]struct {
			dr, dc int
			amount float64
		}{{0, 0, 1}, {1, 0, phosphorNeighbour}, {-1, 0, phosphorNeighbour}, {0, 1, phosphorNeighbour}, {0, -1, phosphorNeighbour}} {
			row, col := r+splash.dr, c+splash.dc
			if row < 0 || row >= phosphorSide || col < 0 || col >= phosphorSide {
				continue
			}
			glow[row*phosphorSide+col] = max(glow[row*phosphorSide+col], splash.amount)
		}
	}

	painting := false
	var previous *Vec2
	f.tick = func(dt, _ float64) bool {
		decay := math.Exp(-dt * 1000 / phosphorAfterglow)
		moving := false
		for i, dot := range dots {
			floor := still[i]
			if painting {
				floor = 0
			}
			glow[i] = max(glow[i]*decay, floor)
			if glow[i]-floor < phosphorSettled {
				glow[i] = floor
			} else {
				moving = true
			}
			dot.Opacity = 0.14 + 0.86*clamp(glow[i], 0, 1)
		}
		return moving
	}
	glow = still
	f.tick(0, 0)

	f.move = func(at Vec2, now float64) {
		laptopStartClock(f, now)
		painting = true
		q := cam.unproj(at[0], at[1], phosphorTile)
		if previous == nil {
			excite(q)
		} else {
			n := int(math.Ceil(math.Hypot(q[0]-previous[0], q[1]-previous[1]) / phosphorStroke))
			for k := 1; k <= n; k++ {
				t := float64(k) / float64(n)
				excite(Vec2{lerp(previous[0], q[0], t), lerp(previous[1], q[1], t)})
			}
		}
		previous = &q
	}
	f.leave = func(now float64) {
		laptopStartClock(f, now)
		painting, previous = false, nil
	}
	return f
}
