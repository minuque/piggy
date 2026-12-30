package hairline

import (
	"cmp"
	"math"
	"slices"
)

const (
	branchesStep       = 30.0
	branchesFork       = 58.0
	branchesRail       = 7.0
	branchesRailZ      = 2.6
	branchesPad        = 8.0
	branchesPadHeight  = 2.4
	branchesPuck       = 6.6
	branchesPuckHeight = 6.0
	branchesLift       = 36.0
	branchesStagger    = 45.0
	branchesX0         = -15.0
	branchesX1         = 7*branchesStep + 15
	branchesY0         = -16.0
	branchesY1         = branchesFork + 14
	branchesBoard      = 6.0
	branchesSeat       = branchesRailZ + branchesPadHeight
	branchesTop        = branchesSeat + branchesPuckHeight
	branchesReach      = 3.0
	branchesRestReach  = 2.2
	branchesRestDepth  = 0.5
	branchesMain       = 8
)

type branchesCommit struct {
	at           Vec2
	parent       int
	outer, inner ring
	body         solid
	drop         *Node
	z            *tween
	drawn        float64
}

func branchesCurve(a, b Vec2, ox, oy, ix float64) []Vec2 {
	const steps = 14
	px := [4]float64{a[0], a[0] + ox, b[0] - ix, b[0]}
	py := [4]float64{a[1], a[1] + oy, b[1], b[1]}
	out := make([]Vec2, steps+1)
	for k := range out {
		t := float64(k) / steps
		u := 1 - t
		for i, w := range [4]float64{u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t} {
			out[k][0] += w * px[i]
			out[k][1] += w * py[i]
		}
	}
	return out
}

func branchesStrip(line []Vec2) []Vec2 {
	left, right := make([]Vec2, len(line)), make([]Vec2, len(line))
	for i, at := range line {
		a, b := line[max(0, i-1)], line[min(len(line)-1, i+1)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		nx, ny := -dy/length, dx/length
		left[i] = Vec2{at[0] + nx*branchesRail/2, at[1] + ny*branchesRail/2}
		right[i] = Vec2{at[0] - nx*branchesRail/2, at[1] - ny*branchesRail/2}
	}
	slices.Reverse(right)
	return append(left, right...)
}

func newBranches() *Figure {
	f := newFigure()
	cam := newCamera(45, 0.5, 1.4)
	cam.fit([]vec3{
		{branchesX0, branchesY0, -branchesBoard}, {branchesX1, branchesY1, -branchesBoard},
		{branchesX1, branchesY0, -branchesBoard}, {branchesX0, branchesY1, -branchesBoard},
		{branchesX0, branchesY0, branchesTop + branchesLift}, {branchesX1, branchesY0, branchesTop + branchesLift},
	}, 200, 166)
	p, front := cam.proj(), cam.facing()

	var commits []*branchesCommit
	add := func(x, y float64, parent int) int {
		commits = append(commits, &branchesCommit{at: Vec2{x, y}, parent: parent, drawn: math.NaN()})
		return len(commits) - 1
	}
	for i := range branchesMain {
		add(float64(i)*branchesStep, 0, i-1)
	}
	first := add(2.5*branchesStep, branchesFork, 1)
	second := add(3.5*branchesStep, branchesFork, first)
	tip := add(4.5*branchesStep, branchesFork, second)

	g := f.Root.group()
	outer, inner := rings(branchesX0, branchesY0, branchesX1, branchesY1, 12, 2.2)
	g.solid().put(prism(p, front, outer, inner, -branchesBoard, 0))

	from, to := commits[1].at, commits[first].at
	fork := branchesCurve(from, to, (to[0]-from[0])*0.3, (to[1]-from[1])*0.5, (to[0]-from[0])*0.45)
	from, to = commits[tip].at, commits[6].at
	merge := branchesCurve(to, from, (from[0]-to[0])*0.3, (from[1]-to[1])*0.5, (from[0]-to[0])*0.45)
	slices.Reverse(merge)
	for _, line := range [][]Vec2{{commits[0].at, commits[branchesMain-1].at}, append(fork, merge[1:]...)} {
		strip := branchesStrip(line)
		for _, rail := range []struct {
			class Class
			z     float64
		}{{Low, 0}, {0, branchesRailZ}} {
			pts := make([]Vec2, len(strip))
			for i, at := range strip {
				pts[i] = p(at[0], at[1], rail.z)
			}
			g.path(rail.class, poly(pts))
		}
	}

	padOuter, padInner := circ(branchesPad, 24), circ(branchesPad-1.4, 24)
	puckOuter, puckInner := circ(branchesPuck, 24), circ(branchesPuck-1.2, 24)
	placed := func(r ring, at Vec2) ring {
		out := slices.Clone(r)
		for i := range out {
			out[i].u += at[0]
			out[i].v += at[1]
		}
		return out
	}
	for _, c := range slices.SortedStableFunc(slices.Values(commits), func(a, b *branchesCommit) int {
		return cmp.Compare(a.at[0]+a.at[1], b.at[0]+b.at[1])
	}) {
		g.solid().put(prism(p, front, placed(padOuter, c.at), placed(padInner, c.at), branchesRailZ, branchesSeat))
		c.drop = g.path(Dashed|Hollow, nil)
		c.body = g.solid()
		c.outer, c.inner = placed(puckOuter, c.at), placed(puckInner, c.at)
		c.z = newTween(0, tweenDefault)
	}

	draw := func(c *branchesCommit, z float64) {
		if z == c.drawn {
			return
		}
		c.drawn = z
		base := branchesSeat + z
		c.body.put(prism(p, front, c.outer, c.inner, base, base+branchesPuckHeight))
		c.drop.Path = seg(p(c.at[0], c.at[1], branchesSeat), p(c.at[0], c.at[1], base))
	}
	f.tick = func(_, now float64) bool {
		moving := false
		for _, c := range commits {
			draw(c, f.at(c.z, now))
			moving = moving || !f.done(c.z, now)
		}
		return moving
	}

	steps := make([]int, len(commits))
	lit := -1
	lift := func(a int, reach, depth, now float64) {
		targets := make([]float64, len(commits))
		held := make([]int, len(commits))
		for i, k := a, 0; i >= 0; i, k = commits[i].parent, k+1 {
			if float64(k) <= reach {
				targets[i] = branchesLift * depth * clamp(1-float64(k)/(reach+1), 0, 1)
				held[i], steps[i] = k, k
			}
		}
		for i, c := range commits {
			f.aim(c.z, targets[i], now, float64(steps[i])*branchesStagger)
		}
		steps = held
		if lit >= 0 {
			commits[lit].body.sil.light(false)
		}
		lit = a
		commits[a].body.sil.light(true)
	}
	lift(tip, branchesRestReach, branchesRestDepth, longAgo)
	for _, c := range commits {
		c.z = newTween(c.z.to, tweenDefault)
	}
	f.tick(0, 0)

	active := -1
	choose := func(a int, now float64) {
		if a == active {
			return
		}
		active = a
		if a < 0 {
			lift(tip, branchesRestReach, branchesRestDepth, now)
		} else {
			lift(a, branchesReach, 1, now)
		}
	}
	hit := func(at Vec2) int {
		q := cam.unproj(at[0], at[1], branchesTop)
		if q[0] < branchesX0 || q[0] > branchesX1 || q[1] < branchesY0 || q[1] > branchesY1 {
			return -1
		}
		best, nearest := -1, math.Inf(1)
		for i, c := range commits {
			if d := math.Hypot(c.at[0]-q[0], c.at[1]-q[1]); d < nearest {
				best, nearest = i, d
			}
		}
		return best
	}
	f.move = func(at Vec2, now float64) { choose(hit(at), now) }
	f.leave = func(now float64) { choose(-1, now) }
	return f
}
