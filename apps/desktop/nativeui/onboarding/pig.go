package onboarding

import (
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	pigX      = 36
	pigY      = 134
	pigWidth  = 380
	pigHeight = 342
	pigRoom   = 1.1

	pigHidden    = 100
	pigPeekTilt  = 14
	pigDuckTilt  = 10
	pigGazeReach = 8

	pigPeekDelay = 180 * time.Millisecond
	pigDuckDelay = 360 * time.Millisecond
	leaveDelay   = pigDuckDelay + 240*time.Millisecond
	chewPeriod   = time.Second
)

var (
	pigPeek = ui.Animation{Duration: 460 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)}
	pigDuck = ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.CubicBezier(0.65, 0, 0.35, 1)}
	pigGaze = ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut}
)

const pigBodyPath = "M 26.84 279.27 L 39.02 266.02 C 43.82 260.45 48.64 254.88 53.75 249.60 C 58.86 244.32 64.37 239.36 70.10 234.78 " +
	"C 75.83 230.19 83.75 226.75 86.48 221.52 C 89.21 216.29 84.46 208.68 83.89 201.14 " +
	"C 83.32 193.61 84.16 185.62 85.38 178.86 C 86.61 172.10 88.33 166.01 90.52 158.86 " +
	"C 92.72 151.71 95.55 144.04 100.62 139.97 C 105.69 135.89 113.25 135.73 120.26 137.42 " +
	"C 127.28 139.11 133.36 142.53 139.18 146.60 C 145.00 150.66 150.89 155.18 156.33 160.15 " +
	"C 161.77 165.13 166.58 170.74 170.02 177.09 C 173.46 183.43 175.73 190.19 182.71 191.09 " +
	"C 189.69 191.98 197.89 190.68 205.44 190.75 C 212.99 190.83 220.15 191.79 227.21 192.93 " +
	"C 234.26 194.08 241.19 195.50 247.97 197.24 C 254.76 198.98 261.41 201.04 267.93 203.45 " +
	"C 274.44 205.87 280.82 208.64 287.06 211.81 C 293.31 214.98 299.41 218.54 305.38 222.54 " +
	"C 311.35 226.54 317.22 232.73 322.83 233.03 C 328.45 233.33 333.86 226.23 340.10 222.50 " +
	"C 346.34 218.78 353.05 216.35 359.51 214.49 C 365.97 212.62 372.38 211.34 380.06 210.33 " +
	"C 387.73 209.32 396.41 208.76 402.22 211.87 C 408.03 214.99 411.21 221.46 412.29 228.60 " +
	"C 413.38 235.74 412.30 243.44 410.93 250.74 C 409.56 258.04 408.01 264.90 405.76 271.38 " +
	"C 403.51 277.85 400.54 283.94 396.30 289.72 C 392.05 295.50 384.51 300.73 382.96 306.57 " +
	"C 381.42 312.41 386.61 318.94 389.15 325.38 C 391.70 331.82 393.72 338.39 395.49 345.21 " +
	"C 397.25 352.04 398.71 359.08 399.79 366.24 C 400.88 373.41 401.59 380.71 401.88 388.04 " +
	"C 402.17 395.37 402.04 402.73 401.53 410.04 C 401.02 417.35 400.11 424.60 398.84 431.70 " +
	"C 397.57 438.79 395.94 445.74 393.96 452.44 C 391.98 459.14 389.66 465.60 387.02 471.71 L 380.08 488.62 L 380.08 500 " +
	"L 16 500 L 16 279.27"

var (
	pigBody       = parseShape(pigBodyPath)
	pigLeftEye    = ellipseShape(144.70, 310.73, 15.31, 20.21, 14.87)
	pigLeftGlint  = ellipseShape(147, 301.1, 4.6, 4.6, 0)
	pigRightEye   = ellipseShape(294.77, 345.41, 15.39, 20.30, 10.68)
	pigRightGlint = ellipseShape(295.8, 335.8, 4.6, 4.6, 0)
	pigSnout      = ellipseShape(210.25, 369.45, 36.72, 59.01, 103.11)
	pigSmile      = parseShape("M 177 422.18 Q 198 447.67 219 430.48")
	pigGrin       = parseShape("M 168 420 Q 198 466 228 430")
	pigDoze       = parseShape("M 127 306 Q 142 324 160 315 M 277 341 Q 292 359 310 350")
	pigHappy      = parseShape("M 127 318 Q 146 292 161 325 M 277 353 Q 296 327 311 360")
)

type shapeSegment struct {
	op     byte
	points []ui.Point
}

type shape []shapeSegment

func parseShape(d string) shape {
	var out shape
	fields := strings.Fields(d)
	for i := 0; i < len(fields); {
		seg := shapeSegment{op: fields[i][0]}
		count := map[byte]int{'M': 1, 'L': 1, 'Q': 2, 'C': 3}[seg.op]
		if count == 0 || i+2*count >= len(fields) {
			panic("onboarding: malformed shape " + d)
		}
		for n := range count {
			x, errX := strconv.ParseFloat(fields[i+1+2*n], 32)
			y, errY := strconv.ParseFloat(fields[i+2+2*n], 32)
			if errX != nil || errY != nil {
				panic("onboarding: malformed shape " + d)
			}
			seg.points = append(seg.points, ui.Point{X: float32(x), Y: float32(y)})
		}
		out = append(out, seg)
		i += 1 + 2*count
	}
	return out
}

func ellipseShape(cx, cy, rx, ry float32, degrees float64) shape {
	const k = 0.5522848
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	at := func(x, y float32) ui.Point {
		dx, dy := float64(x*rx), float64(y*ry)
		return ui.Point{X: cx + float32(dx*cos-dy*sin), Y: cy + float32(dx*sin+dy*cos)}
	}
	return shape{
		{'M', []ui.Point{at(1, 0)}},
		{'C', []ui.Point{at(1, k), at(k, 1), at(0, 1)}},
		{'C', []ui.Point{at(-k, 1), at(-1, k), at(-1, 0)}},
		{'C', []ui.Point{at(-1, -k), at(-k, -1), at(0, -1)}},
		{'C', []ui.Point{at(k, -1), at(1, -k), at(1, 0)}},
	}
}

func (sh shape) path(m ui.Matrix) *ui.Path {
	at := func(p ui.Point) (float32, float32) {
		return m.A*p.X + m.C*p.Y + m.X, m.B*p.X + m.D*p.Y + m.Y
	}
	path := (&ui.Path{}).Cap(ui.RoundCap)
	for _, seg := range sh {
		x, y := at(seg.points[0])
		switch seg.op {
		case 'M':
			path.MoveTo(x, y)
		case 'L':
			path.LineTo(x, y)
		case 'Q':
			x1, y1 := at(seg.points[1])
			path.QuadTo(x, y, x1, y1)
		case 'C':
			x1, y1 := at(seg.points[1])
			x2, y2 := at(seg.points[2])
			path.CubeTo(x, y, x1, y1, x2, y2)
		}
	}
	return path
}

type pigView struct {
	rise         *ui.Animated
	tilt         float32
	gazeX, gazeY *ui.Animated
	lid          *ui.Animated
	width        func() float32
	el           ui.Element
}

func pigRise(st *State) float32 {
	switch st.currentStepID() {
	case stepRuntime:
		if rt := st.Status.Get(); rt.Installing {
			return 46 - float32(rt.Progress)*0.12
		}
		return 46
	case stepModels:
		return 24
	}
	return 0
}

func pigChewing(st *State) bool {
	return st.folderOver.Get() || (st.currentStepID() == stepRuntime && st.Status.Get().Installing)
}

func newPig(st *State, width func() float32) *pigView {
	c := ui.Current()
	pig := &pigView{
		rise:  ui.NewAnimated(pigHidden, pigPeek),
		tilt:  pigPeekTilt,
		gazeX: ui.NewAnimated(0, pigGaze),
		gazeY: ui.NewAnimated(0, pigGaze),
		lid:   ui.NewAnimated(1, ui.Animation{Duration: theme.MotionFast}),
		width: width,
	}
	pig.el = ui.Box().Key("ob-pig").Style(
		s.Position(s.Absolute),
		s.Left(0),
		s.Bottom(0),
		s.Width(func() s.Length { return s.Px(width() * pigRoom) }),
		s.Height(func() s.Length { return s.Px(width() * pigRoom * pigHeight / pigWidth) }),
	)
	pig.el.Draw(func(p *ui.Painter, r ui.Rect) { pig.draw(st, p, r) })
	ui.Effect(func() {
		pig.rise.Get()
		pig.gazeX.Get()
		pig.gazeY.Get()
		pig.lid.Get()
		st.keyFocused.Get()
		st.leaving.Get()
		pigChewing(st)
		pig.el.Repaint()
	})

	var cancels []func()
	peeked := false
	cancels = append(cancels, c.After(pigPeekDelay, func() {
		peeked = true
		pig.rise.Animate(pigRise(st), pigPeek)
	}))
	ui.Watch(func() float32 { return pigRise(st) }, func(v, _ float32) {
		if peeked && !st.leaving.Peek() {
			pig.rise.Animate(v, pigPeek)
		}
	})
	ui.Watch(st.leaving.Get, func(leaving, _ bool) {
		if !leaving {
			return
		}
		cancels = append(cancels, c.After(pigDuckDelay, func() {
			pig.tilt = pigDuckTilt
			pig.rise.Animate(pigHidden, pigDuck)
		}))
	})

	var stopBlink func()
	var blink func()
	blink = func() {
		stopBlink = c.After(2600*time.Millisecond+rand.N(2600*time.Millisecond), func() {
			pig.lid.Play([]ui.Keyframe{{At: 0, Value: 1}, {At: 80 * time.Millisecond, Value: 0.08}, {At: 210 * time.Millisecond, Value: 1}})
			blink()
		})
	}
	blink()
	ui.OnCleanup(func() {
		stopBlink()
		for _, cancel := range cancels {
			cancel()
		}
	})
	return pig
}

func (pig *pigView) lookAt(x, y float32) {
	b := pig.el.Bounds()
	w := pig.width()
	h := w * pigHeight / pigWidth
	dx := x - (b.X + w*0.5)
	dy := y - (b.Y + b.H - h*(0.48-pig.rise.Target()/pigHidden))
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		return
	}
	reach := min(1, dist/260) * pigGazeReach
	pig.gazeX.Set(dx / dist * reach)
	pig.gazeY.Set(dy / dist * reach)
}

func (pig *pigView) pose(r ui.Rect) (ui.Matrix, float32) {
	w := pig.width()
	h := w * pigHeight / pigWidth
	left, top := r.X, r.Y+r.H-h
	k := w / pigWidth
	v := pig.rise.Peek() / pigHidden
	return ui.Translation(-pigX, -pigY).
		Then(ui.Scaling(k, k)).
		Then(ui.Translation(left, top)).
		Then(ui.Rotation(-pig.tilt*v).Around(left+w*0.3, top+h)).
		Then(ui.Translation(0, h*v)), k
}

func (pig *pigView) draw(st *State, p *ui.Painter, r ui.Rect) {
	pose, k := pig.pose(r)
	fill := func(sh shape, m ui.Matrix, col s.Color) { p.FillPath(sh.path(m.Then(pose)), col) }
	stroke := func(sh shape, width float32) { p.StrokePath(sh.path(pose), width*k, theme.PigInk) }
	leaving := st.leaving.Peek()

	fill(pigBody, ui.Identity, theme.PigSkin)
	switch {
	case leaving:
		stroke(pigHappy, 9)
	case st.keyFocused.Peek():
		stroke(pigDoze, 9)
	default:
		gaze := ui.Translation(pig.gazeX.Peek(), pig.gazeY.Peek())
		lid := ui.Scaling(1, pig.lid.Peek())
		left := lid.Around(144.70, 310.73).Then(gaze)
		right := lid.Around(294.77, 345.41).Then(gaze)
		fill(pigLeftEye, left, theme.PigInk)
		fill(pigLeftGlint, left, theme.White)
		fill(pigRightEye, right, theme.PigInk)
		fill(pigRightGlint, right, theme.White)
	}

	chew := float32(0)
	if ui.Untrack(func() bool { return pigChewing(st) }) && !p.ReduceMotion() {
		phase := float64(p.Now().UnixMilli()%chewPeriod.Milliseconds()) / float64(chewPeriod.Milliseconds())
		chew = float32(1-math.Cos(phase*2*math.Pi)) / 2
		p.RepaintNext()
	}
	fill(pigSnout, ui.Scaling(1-0.07*chew, 1+0.08*chew).Around(210.25, 369.45).Then(ui.Translation(0, -5*chew)), theme.PigSnout)

	if leaving {
		stroke(pigGrin, 10)
	} else {
		stroke(pigSmile, 10)
	}
}
