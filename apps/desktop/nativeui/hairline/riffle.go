package hairline

import (
	"math"
	"slices"
)

const (
	riffleCount     = 8
	riffleWidth     = 84.0
	riffleHeight    = 54.0
	riffleGap       = 13.0
	riffleTabWidth  = 22.0
	riffleTabHeight = 7.0
	riffleThickness = 1.4
	riffleRest      = -12.0
	riffleBack      = -24.0
	riffleForward   = 20.0
	riffleLift      = 16.0
	riffleStagger   = 40.0
	riffleX0        = -5.0
	riffleX1        = riffleWidth + 5
	riffleY0        = -9.0
	riffleY1        = (riffleCount-1)*riffleGap + 9
	riffleWall      = 20.0
	riffleRadius    = 6.0
	riffleRim       = 2.4
	rifflePunches   = 8
	riffleHitHalf   = riffleWidth/2 + 6
)

var riffleTabs = [3]float64{6, 31, 56}

type riffleCard struct {
	depth, tab              float64
	number                  int
	shape                   []Vec2
	back, face, head, rules *Node
	punch                   [rifflePunches]*Node
	lean, lift              *tween
}

func newRiffle() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 1.62)
	cam.fit([]vec3{
		{riffleX0, riffleY0, 0}, {riffleX1, riffleY1, -8}, {riffleX1, riffleY0, 0}, {riffleX0, riffleY1, 0},
		{riffleX0, riffleY0, riffleHeight + riffleTabHeight}, {riffleX1, riffleY0, riffleHeight + riffleTabHeight + riffleLift},
	}, 200, 166)
	p, front := cam.proj(), cam.facing()
	outer := rrect(riffleX0, riffleY0, riffleX1, riffleY1, riffleRadius, 6)
	inner := rrect(riffleX0+riffleRim, riffleY0+riffleRim, riffleX1-riffleRim, riffleY1-riffleRim, riffleRadius-riffleRim, 6)

	g := f.Root.group()
	g.path(Hollow|Faded, ghost(p, front, outer, 0, 14))
	g.path(Edge, poly(hull(append(p.ringAt(outer, 0), p.ringAt(outer, riffleWall)...))))
	g.path(Hollow, poly(p.ringAt(inner, riffleWall)))
	g.path(Hollow|Low, open(p.ringAt(run(inner, func(q sample) bool { return !front(q) }), 2.5)))

	cards := make([]*riffleCard, riffleCount)
	for i := range cards {
		tab := riffleTabs[(riffleCount-1-i)%len(riffleTabs)]
		cg := g.group()
		card := &riffleCard{
			depth: float64(i) * riffleGap, tab: tab, number: riffleCount - i,
			shape: fillet(
				[]Vec2{{0, 0}, {riffleWidth, 0}, {riffleWidth, riffleHeight}, {tab + riffleTabWidth, riffleHeight}, {tab + riffleTabWidth, riffleHeight + riffleTabHeight}, {tab, riffleHeight + riffleTabHeight}, {tab, riffleHeight}, {0, riffleHeight}},
				[]float64{1, 1, 3.2, 1.8, 2.4, 2.4, 1.8, 3.2}, 4,
			),
			back: cg.path(Low, nil), face: cg.path(Edge, nil), head: cg.path(Hollow, nil), rules: cg.path(Hollow|Low, nil),
			lean: newTween(riffleRest, tweenDefault), lift: newTween(0, tweenDefault),
		}
		for k := range card.punch {
			class := Dot | Low
			if k == card.number-1 {
				class = Dot | Edge
			}
			card.punch[k] = cg.ellipse(class, Vec2{}, 1.05, 1.05)
		}
		cards[i] = card
	}

	leftToRight := func(pts []Vec2) []Vec2 {
		if pts[0][0] > pts[len(pts)-1][0] {
			slices.Reverse(pts)
		}
		return pts
	}
	innerFront := leftToRight(p.ringAt(run(inner, front), riffleWall))
	outerTop := leftToRight(p.ringAt(run(outer, front), riffleWall))
	outerBottom := leftToRight(p.ringAt(run(outer, front), 0))
	leftTop, rightTop := outerTop[0], outerTop[len(outerTop)-1]
	reversedBottom := slices.Clone(outerBottom)
	slices.Reverse(reversedBottom)
	onFront := func(r ring) []Vec2 {
		pts := make([]Vec2, len(r))
		for i, q := range r {
			pts[i] = p(q.u, riffleY1, q.v)
		}
		return pts
	}
	const pullX = (riffleX0 + riffleX1) / 2
	g.path(Bare, poly(slices.Concat(innerFront, []Vec2{rightTop}, reversedBottom, []Vec2{leftTop})))
	g.path(Hollow|Low, open(outerTop))
	g.path(Hollow, open(innerFront))
	g.path(Hollow|Edge, open(slices.Concat([]Vec2{leftTop}, outerBottom, []Vec2{rightTop})))
	g.path(Hollow, poly(onFront(rrect(pullX-11, 6.5, pullX+11, 12.5, 3, 5))))
	g.path(Hollow|Low, poly(onFront(rrect(pullX-9.4, 8, pullX+9.4, 11, 1.5, 5))))

	draw := func(card *riffleCard, degrees, lift float64) {
		sin, cos := math.Sincos(rad(degrees))
		onFace := func(u, v float64) Vec2 { return p(u, card.depth+v*sin, v*cos+lift) }
		onBack := func(u, v float64) Vec2 {
			return p(u, card.depth+v*sin-riffleThickness*cos, v*cos+riffleThickness*sin+lift)
		}
		back, face := make([]Vec2, len(card.shape)), make([]Vec2, len(card.shape))
		for i, at := range card.shape {
			back[i], face[i] = onBack(at[0], at[1]), onFace(at[0], at[1])
		}
		card.back.Path, card.face.Path = poly(back), poly(face)
		rule := func(v float64) Path { return seg(onFace(6, v), onFace(riffleWidth-6, v)) }
		card.head.Path = rule(riffleHeight - 11)
		card.rules.Path = join(rule(riffleHeight-18), rule(riffleHeight-25), rule(riffleHeight-32), rule(riffleHeight-39))
		for k, dot := range card.punch {
			dot.Center = onFace(
				card.tab+riffleTabWidth/2+(float64(k%4)-1.5)*3.6,
				riffleHeight+riffleTabHeight/2+(0.5-float64(k/4))*2.8,
			)
		}
	}
	f.tick = func(_, now float64) bool {
		moving := false
		for _, card := range cards {
			draw(card, f.at(card.lean, now), f.at(card.lift, now))
			moving = moving || !f.done(card.lean, now) || !f.done(card.lift, now)
		}
		return moving
	}
	f.tick(0, 0)

	sin, cos := math.Sincos(rad(riffleRest))
	top := func(depth float64) Vec2 {
		return p(riffleWidth/2, depth+riffleHeight*sin, riffleHeight*cos)
	}
	origin, next := top(0), top(riffleGap)
	step := Vec2{next[0] - origin[0], next[1] - origin[1]}
	px0, px1 := p(0, 0, 0), p(1, 0, 0)
	across := Vec2{px1[0] - px0[0], px1[1] - px0[1]}
	det := step[0]*across[1] - step[1]*across[0]
	hit := func(at Vec2) int {
		qx, qy := at[0]-origin[0], at[1]-origin[1]
		s, r := (qx*across[1]-qy*across[0])/det, (step[0]*qy-step[1]*qx)/det
		if math.Abs(r) > riffleHitHalf || s < -0.5 || s > riffleCount+1 {
			return -1
		}
		return int(clamp(math.Round(s), 0, riffleCount-1))
	}

	active := -1
	choose := func(a int, now float64) {
		if a == active {
			return
		}
		from := a
		if a < 0 {
			from = active
		}
		active = a
		for i, card := range cards {
			delay := math.Abs(float64(i-from)) * riffleStagger
			lean, lift := riffleForward, 0.0
			switch {
			case a < 0:
				lean = riffleRest
			case i < a:
				lean = riffleBack
			case i == a:
				lean, lift = 0, riffleLift
			}
			f.aim(card.lean, lean, now, delay)
			f.aim(card.lift, lift, now, delay)
			card.face.light(i == a)
			card.head.light(i == a)
			mark := card.punch[card.number-1]
			if i == a {
				mark.Class &^= Edge
			} else {
				mark.Class |= Edge
			}
		}
	}
	f.move = func(at Vec2, now float64) { choose(hit(at), now) }
	f.leave = func(now float64) { choose(-1, now) }
	return f
}
