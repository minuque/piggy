package hairline

import "math"

type spring struct{ x, v, t, k, c, m, eps float64 }

func newSpring(x, eps float64) *spring {
	return &spring{x: x, t: x, k: 100, c: 18, m: 1, eps: eps}
}

func (f *Figure) step(sp *spring, dt float64) bool {
	if f.reduced {
		sp.x, sp.v = sp.t, 0
		return false
	}
	n := max(1, math.Ceil(dt*240))
	h := dt / n
	for range int(n) {
		sp.v += (-sp.k*(sp.x-sp.t) - sp.c*sp.v) / sp.m * h
		sp.x += sp.v * h
	}
	if math.Abs(sp.x-sp.t) < sp.eps && math.Abs(sp.v) < sp.eps*10 {
		sp.x, sp.v = sp.t, 0
		return false
	}
	return true
}

func bezier(x1, y1, x2, y2 float64) func(float64) float64 {
	cx, cy := 3*x1, 3*y1
	bx, by := 3*(x2-x1)-cx, 3*(y2-y1)-cy
	ax, ay := 1-cx-bx, 1-cy-by
	atX := func(u float64) float64 { return ((ax*u+bx)*u + cx) * u }
	atY := func(u float64) float64 { return ((ay*u+by)*u + cy) * u }
	slope := func(u float64) float64 { return (3*ax*u+2*bx)*u + cx }
	return func(t float64) float64 {
		if t <= 0 {
			return 0
		}
		if t >= 1 {
			return 1
		}
		u := t
		for range 8 {
			e := atX(u) - t
			if math.Abs(e) < 1e-5 {
				break
			}
			d := slope(u)
			if math.Abs(d) < 1e-6 {
				break
			}
			u -= e / d
		}
		if !(u >= 0 && u <= 1) || math.Abs(atX(u)-t) > 1e-4 {
			lo, hi := 0.0, 1.0
			u = t
			for range 24 {
				if atX(u) < t {
					lo = u
				} else {
					hi = u
				}
				u = (lo + hi) / 2
			}
		}
		return atY(u)
	}
}

var easeLift = bezier(0.32, 0.72, 0, 1)

const (
	longAgo      = -1e9
	tweenDefault = 700
)

type tween struct{ from, to, t0, dur float64 }

func newTween(v, dur float64) *tween { return &tween{from: v, to: v, t0: longAgo, dur: dur} }

func (f *Figure) at(tw *tween, now float64) float64 {
	if f.reduced {
		return tw.to
	}
	return tw.from + (tw.to-tw.from)*easeLift(clamp((now-tw.t0)/tw.dur, 0, 1))
}

func (f *Figure) aim(tw *tween, to, now, delay float64) {
	if tw.to == to {
		return
	}
	tw.from = f.at(tw, now)
	tw.to = to
	tw.t0 = now + delay
}

func (f *Figure) done(tw *tween, now float64) bool { return f.reduced || now >= tw.t0+tw.dur }
