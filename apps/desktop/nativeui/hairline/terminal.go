package hairline

import (
	"math"
	"strconv"
	"strings"
)

const (
	terminalRows       = 7
	terminalPitch      = 11.0
	terminalHalfLine   = 2.1
	terminalThickness  = 1.8
	terminalCell       = 3.9
	terminalLift       = 5.5
	terminalBarHeight  = 3.4
	terminalSlab       = 3.0
	terminalWidth      = 150.0
	terminalTitle      = 17.0
	terminalPrompt     = 17.0
	terminalPad        = 11.0
	terminalInset      = 2.5
	terminalViewBottom = terminalPrompt
	terminalViewTop    = terminalPrompt + terminalRows*terminalPitch
	terminalHeight     = terminalViewTop + terminalTitle
	terminalEdgeFade   = 4.0
	terminalSpread     = 2.0
	terminalRestLine   = 18.0
	terminalRestSpread = 2.0
)

var terminalHistory = []string{
	"0 5 12", "2 7 3 9", "2 14", "4 6 10", "4 18", "2 3", "0 2", "0 2 6 8",
	"0 26", "0 20", "0 11 4", "2 9 12", "2 5 3 7", "4 16", "4 8 8", "2 4",
	"0 3 14", "0 24", "0 30", "0 17", "2 6 11", "2 13", "0 9 5", "0 4 7",
}

type terminalToken struct {
	x0, x1 float64
	body   solid
}

type terminalLine struct {
	tokens              []terminalToken
	lift                *spring
	drawnTop, drawnLift float64
}

type terminalZone uint8

const (
	terminalOff terminalZone = iota
	terminalOnPrompt
	terminalOnRows
)

func newTerminal() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 1.62)
	upright := func(u, v, w float64) vec3 { return vec3{u, w, v} }
	cam.fit([]vec3{
		upright(0, 0, -terminalSlab), upright(terminalWidth, 0, -terminalSlab),
		upright(0, terminalHeight, -terminalSlab), upright(terminalWidth, terminalHeight, -terminalSlab),
		upright(terminalWidth, 0, terminalBarHeight+2.8), upright(0, terminalHeight, terminalBarHeight+1.3),
		upright(terminalPad, terminalViewTop-4, terminalLift+terminalThickness),
	}, 200, 166)
	ground := cam.proj()
	p := projector(func(u, v, w float64) Vec2 { return ground(u, w, v) })
	front := side(func(q sample) bool { return 0.612*q.nu+0.5*q.nv > 0 })

	g := f.Root.group()
	outer, inner := rings(0, 0, terminalWidth, terminalHeight, 9, 2)
	g.solid().put(prism(p, front, outer, inner, -terminalSlab, 0))

	lines := make([]*terminalLine, len(terminalHistory))
	count := float64(len(lines))
	restTop := count - terminalRows - 2.6
	for j, text := range terminalHistory {
		line := &terminalLine{lift: newSpring(0, 0.01), drawnTop: math.NaN()}
		at := 0
		for i, field := range strings.Fields(text) {
			n, err := strconv.Atoi(field)
			if err != nil {
				panic(err)
			}
			if i == 0 {
				at = n
				continue
			}
			x0 := terminalPad + float64(at)*terminalCell
			line.tokens = append(line.tokens, terminalToken{x0, x0 + float64(n)*terminalCell - 1.4, g.solid()})
			at += n + 1
		}
		lines[j] = line
	}

	outer, inner = rings(terminalInset, terminalInset, terminalWidth-terminalInset, terminalViewBottom, 6, 1.4)
	g.solid().put(prism(p, front, outer, inner, 0, terminalBarHeight))
	middle := (terminalInset + terminalViewBottom) / 2
	chevron := fillet(
		[]Vec2{{0, 6.2}, {8.5, 0}, {0, -6.2}, {0, -3.1}, {4.25, 0}, {0, 3.1}},
		[]float64{0.9, 1.1, 0.9, 0.5, 0.6, 0.5}, 4,
	)
	for i, at := range chevron {
		chevron[i] = p(terminalPad+at[0], middle+at[1], terminalBarHeight)
	}
	prompt := g.path(Hollow, poly(chevron))
	outer, inner = rings(terminalPad+13, middle-5.2, terminalPad+13+terminalCell*1.5, middle+5.2, 1.2, 0.8)
	cursor := g.solid()
	cursor.put(prism(p, front, outer, inner, terminalBarHeight, terminalBarHeight+2.8))

	outer, inner = rings(terminalInset, terminalViewTop, terminalWidth-terminalInset, terminalHeight-terminalInset, 6, 1.4)
	g.solid().put(prism(p, front, outer, inner, 0, terminalBarHeight))
	for i := range 3 {
		cx, cv := terminalPad+float64(i)*8.5, (terminalViewTop+terminalHeight-terminalInset)/2
		outer, inner = rings(cx-2.8, cv-2.8, cx+2.8, cv+2.8, 2.8, 0.8)
		g.solid().put(prism(p, front, outer, inner, terminalBarHeight, terminalBarHeight+1.3))
	}

	cut := func(r ring) ring {
		for i := range r {
			r[i].v = clamp(r[i].v, terminalViewBottom, terminalViewTop)
		}
		return r
	}
	smooth := func(t float64) float64 {
		t = clamp(t, 0, 1)
		return t * t * (3 - 2*t)
	}
	draw := func(j int, top float64) {
		line := lines[j]
		if top == line.drawnTop && line.lift.x == line.drawnLift {
			return
		}
		line.drawnTop, line.drawnLift = top, line.lift.x
		vc := terminalViewTop - (float64(j)-top+0.5)*terminalPitch
		v0, v1 := max(vc-terminalHalfLine, terminalViewBottom), min(vc+terminalHalfLine, terminalViewTop)
		fade := smooth((terminalViewTop-vc-terminalHalfLine)/terminalEdgeFade) * smooth((vc-terminalHalfLine-terminalViewBottom)/terminalEdgeFade)
		w := line.lift.x * fade
		for _, token := range line.tokens {
			if v1-v0 < 0.05 {
				token.body.put(solidPath{})
				continue
			}
			outline := cut(rrect(token.x0, vc-terminalHalfLine, token.x1, vc+terminalHalfLine, terminalHalfLine, 4))
			bevel := cut(rrect(token.x0+0.7, vc-terminalHalfLine+0.7, token.x1-0.7, vc+terminalHalfLine-0.7, terminalHalfLine-0.7, 4))
			token.body.put(prism(p, front, outline, bevel, w, w+terminalThickness))
		}
	}

	scroll := newSpring(restTop, 0.002)
	f.tick = func(dt, _ float64) bool {
		moving := f.step(scroll, dt)
		for j, line := range lines {
			if f.step(line.lift, dt) {
				moving = true
			}
			draw(j, scroll.x)
		}
		return moving
	}

	onPlane := func(at Vec2, w float64) Vec2 {
		o, a, b := p(0, 0, w), p(1, 0, w), p(0, 1, w)
		ax, ay, bx, by := a[0]-o[0], a[1]-o[1], b[0]-o[0], b[1]-o[1]
		det := ax*by - ay*bx
		return Vec2{((at[0]-o[0])*by - (at[1]-o[1])*bx) / det, (ax*(at[1]-o[1]) - ay*(at[0]-o[0])) / det}
	}
	hit := func(at Vec2) (terminalZone, float64) {
		bar := onPlane(at, terminalBarHeight)
		if bar[0] > terminalInset && bar[0] < terminalWidth-terminalInset {
			if bar[1] > terminalInset && bar[1] < terminalViewBottom {
				return terminalOnPrompt, 0
			}
			if bar[1] > terminalViewTop && bar[1] < terminalHeight-terminalInset {
				return terminalOnRows, 0
			}
		}
		q := onPlane(at, 0)
		switch {
		case q[0] < 0 || q[0] > terminalWidth || q[1] < 0 || q[1] > terminalHeight:
			return terminalOff, 0
		case q[1] <= terminalViewBottom:
			return terminalOnPrompt, 0
		}
		return terminalOnRows, clamp((terminalViewTop-terminalPitch/2-q[1])/((terminalRows-1)*terminalPitch), 0, 1)
	}

	var lit []*Node
	retarget := func(zone terminalZone, depth float64) {
		top, chosen, spread := restTop, terminalRestLine, terminalRestSpread
		switch zone {
		case terminalOnPrompt:
			top, chosen, spread = count-terminalRows, -1, terminalSpread
		case terminalOnRows:
			top, spread = depth*(count-terminalRows), terminalSpread
			chosen = clamp(math.Round(depth*(count-1)), math.Ceil(top), math.Floor(top+terminalRows-1))
		}
		scroll.t = top
		for j, line := range lines {
			line.lift.t = 0
			if chosen >= 0 {
				line.lift.t = terminalLift * clamp(1-math.Abs(float64(j)-chosen)/spread, 0, 1)
			}
		}
		for _, n := range lit {
			n.light(false)
		}
		if chosen < 0 {
			lit = []*Node{cursor.sil, prompt}
		} else {
			lit = nil
			for _, token := range lines[int(chosen)].tokens {
				lit = append(lit, token.body.sil)
			}
		}
		for _, n := range lit {
			n.light(true)
		}
	}
	retarget(terminalOff, 0)
	for _, line := range lines {
		line.lift.x = line.lift.t
	}
	f.tick(0, 0)
	f.move = func(at Vec2, now float64) {
		laptopStartClock(f, now)
		retarget(hit(at))
	}
	f.leave = func(now float64) {
		laptopStartClock(f, now)
		retarget(terminalOff, 0)
	}
	return f
}
