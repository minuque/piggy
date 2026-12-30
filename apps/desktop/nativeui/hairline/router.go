package hairline

import (
	"math"
	"slices"
)

const (
	routerWidth      = 124.0
	routerDepth      = 58.0
	routerHeight     = 14.0
	routerTaper      = 3.0
	routerCorner     = 13.0
	routerRowY       = 11.0
	routerBossHeight = 5.0
	routerBossRadius = 4.6
	routerLength     = 56.0
	routerFootRadius = 3.3
	routerTipRadius  = 2.1
	routerElbow      = 0.21
	routerStop       = routerTipRadius + 1
	routerMaxLean    = 44.0
	routerBright     = 3
	routerSpread     = 1.5
)

var (
	routerBosses = [4]float64{18, 48, 78, 108}
	routerRest   = [4]float64{-9, 3, -4, 32}
)

func routerAxis(i int, lean, l float64) vec3 {
	sin, cos := math.Sincos(rad(lean))
	return vec3{
		routerBosses[i] + math.Sqrt2/2*sin*l,
		routerRowY - math.Sqrt2/2*sin*l,
		routerHeight + routerBossHeight - 1 + cos*l,
	}
}

type routerAntenna struct {
	el    solid
	sp    *spring
	drawn float64
	pivot Vec2
}

func newRouter() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 1.78)
	bounds := []vec3{{0, 0, 0}, {routerWidth, routerDepth, 0}, {routerWidth, 0, 0}, {0, routerDepth, 0}}
	for i := range routerBosses {
		for _, lean := range []float64{-routerMaxLean, 0, routerMaxLean} {
			bounds = append(bounds, routerAxis(i, lean, routerLength+routerTipRadius))
		}
	}
	cam.fit(bounds, 200, 166)
	p, front := cam.proj(), cam.facing()
	project := func(q vec3) Vec2 { return p(q[0], q[1], q[2]) }
	zero, across, up := p(0, 0, 0), p(math.Sqrt2/2, -math.Sqrt2/2, 0), p(0, 0, 1)
	perAcross, perUp := math.Hypot(across[0]-zero[0], across[1]-zero[1]), zero[1]-up[1]

	g := f.Root.group()
	shell := func(inset float64) ring {
		return rrect(inset, inset, routerWidth-inset, routerDepth-inset, routerCorner-inset, 6)
	}
	g.solid().put(solidPath{
		sil:    poly(hull(append(p.ringAt(shell(0), 0), p.ringAt(shell(routerTaper), routerHeight)...))),
		crease: open(p.ringAt(run(shell(routerTaper+1.6), front), routerHeight)),
	})
	for k := range 6 {
		const z = routerHeight * 0.56
		class := Dot | Low
		if k == 0 {
			class = Dot | Edge
		}
		g.ellipse(class, p(34+float64(k)*9, routerDepth-routerTaper*(z/routerHeight)+0.1, z), 1.05, 1.05)
	}
	for j := range 3 {
		for k := range 13 - j%2 {
			g.flatDot(cam, 0.5, Dot|Low).Center = p(26+float64(j%2)*3+float64(k)*6, 29+float64(j)*5.5, routerHeight)
		}
	}

	var ants [len(routerBosses)]*routerAntenna
	for i, x := range routerBosses {
		boss := g.solid()
		shift := func(r ring) ring {
			out := slices.Clone(r)
			for k := range out {
				out[k].u += x
				out[k].v += routerRowY
			}
			return out
		}
		boss.put(prism(p, front, shift(circ(routerBossRadius, 16)), shift(circ(routerBossRadius-1.1, 16)), routerHeight, routerHeight+routerBossHeight))
		ants[i] = &routerAntenna{el: g.solid(), sp: newSpring(routerRest[i], 0.05), drawn: math.NaN(), pivot: project(routerAxis(i, 0, 0))}
	}
	gap := math.Abs(ants[1].pivot[0]-ants[0].pivot[0]) / perAcross

	disc := func(c Vec2, r float64) []Vec2 {
		pts := make([]Vec2, 20)
		for k := range pts {
			sin, cos := math.Sincos(float64(k) * math.Pi / 10)
			pts[k] = Vec2{c[0] + r*perAcross*cos, c[1] + r*perAcross*sin}
		}
		return pts
	}
	draw := func(i int) {
		a := ants[i]
		lean := a.sp.x
		if lean == a.drawn {
			return
		}
		a.drawn = lean
		base := project(routerAxis(i, lean, 0))
		tip := project(routerAxis(i, lean, routerLength))
		e := project(routerAxis(i, lean, routerLength*routerElbow))
		length := math.Hypot(tip[0]-base[0], tip[1]-base[1])
		nx, ny := -(tip[1]-base[1])/length, (tip[0]-base[0])/length
		w := lerp(routerFootRadius, routerTipRadius, routerElbow)*perAcross - 1.1
		a.el.put(solidPath{
			sil:    poly(hull(append(disc(base, routerFootRadius), disc(tip, routerTipRadius)...))),
			crease: seg(Vec2{e[0] + nx*w, e[1] + ny*w}, Vec2{e[0] - nx*w, e[1] - ny*w}),
		})
	}
	f.tick = func(dt, _ float64) bool {
		moving := false
		for i, a := range ants {
			if f.step(a.sp, dt) {
				moving = true
			}
			draw(i)
		}
		return moving
	}
	for i := range ants {
		draw(i)
	}

	var lit *routerAntenna
	light := func(a *routerAntenna) {
		if a == lit {
			return
		}
		if lit != nil {
			lit.el.sil.light(false)
		}
		lit = a
		a.el.sil.light(true)
	}
	light(ants[routerBright])

	f.move = func(at Vec2, _ float64) {
		var across [len(routerBosses)]float64
		near := 0
		for i, a := range ants {
			across[i] = (at[0] - a.pivot[0]) / perAcross
			if math.Abs(across[i]) < math.Abs(across[near]) {
				near = i
			}
		}
		closest := math.Abs(across[near])
		for i, a := range ants {
			dx := math.Copysign(max(math.Abs(across[i])-routerStop, 0), across[i])
			hz := max((a.pivot[1]-at[1])/perUp, math.Sqrt(max(routerLength*routerLength-dx*dx, 0)), 0)
			aim := math.Atan2(dx, hz) * 180 / math.Pi
			share := clamp(1-(math.Abs(across[i])-closest)/gap/routerSpread, 0.1, 1)
			a.sp.t = clamp(aim, -routerMaxLean, routerMaxLean) * share
		}
		light(ants[near])
	}
	f.leave = func(float64) {
		for i, a := range ants {
			a.sp.t = routerRest[i]
		}
		light(ants[routerBright])
	}
	return f
}
