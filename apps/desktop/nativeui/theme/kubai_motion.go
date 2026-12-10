package theme

import (
	"encoding/json"
	"math"
	"slices"
)

type pose struct {
	x, y, r, s, sx, sy float64
	a, w, gx, gy       float64
	hasA, hasW, hasG   bool
	o                  *[2]float64
}

func restPose() pose { return pose{s: 1, sx: 1, sy: 1, a: 1, w: 1, gx: 1, gy: 1} }

func (p pose) origin() (float64, float64) {
	if p.o == nil {
		return 12, 12
	}
	return p.o[0], p.o[1]
}

func (p pose) merge(q pose) pose {
	out := pose{x: p.x + q.x, y: p.y + q.y, r: p.r + q.r, s: p.s * q.s, sx: p.sx * q.sx, sy: p.sy * q.sy, a: 1, w: 1, gx: 1, gy: 1, o: p.o}
	if q.o != nil {
		out.o = q.o
	}
	switch {
	case p.hasA && q.hasA:
		out.a, out.hasA = p.a*q.a, true
	case p.hasA:
		out.a, out.hasA = p.a, true
	case q.hasA:
		out.a, out.hasA = q.a, true
	}
	switch {
	case p.hasW && q.hasW:
		out.w, out.hasW = math.Min(p.w, q.w), true
	case p.hasW:
		out.w, out.hasW = p.w, true
	case q.hasW:
		out.w, out.hasW = q.w, true
	}
	if p.hasG || q.hasG {
		out.gx, out.gy, out.hasG = p.gx*q.gx, p.gy*q.gy, true
	}
	return out
}

type numList []float64

func (n *numList) UnmarshalJSON(b []byte) error {
	var one float64
	if json.Unmarshal(b, &one) == nil {
		*n = numList{one}
		return nil
	}
	var many []float64
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*n = many
	return nil
}

type fxSpec struct {
	T       string          `json:"t"`
	On      json.RawMessage `json:"on"`
	By      bool            `json:"by"`
	Stagger *float64        `json:"stagger"`
	Amp     *float64        `json:"amp"`
	Dir     string          `json:"dir"`
	Hz      *float64        `json:"hz"`
	Z       *float64        `json:"z"`
	Deg     *float64        `json:"deg"`
	Delay   float64         `json:"delay"`
	Ms      float64         `json:"ms"`
	Dip     float64         `json:"dip"`
	Turns   *float64        `json:"turns"`
	Radius  *float64        `json:"R"`
	O       *[2]float64     `json:"o"`
	At      numList         `json:"at"`
	Step    float64         `json:"step"`
	Edge    numList         `json:"edge"`
	OBadge  bool            `json:"oBadge"`
	Ghost   bool            `json:"ghost"`
	X       numList         `json:"x"`
	Y       numList         `json:"y"`
	Rot     numList         `json:"r"`
	S       numList         `json:"s"`
	SX      numList         `json:"sx"`
	SY      numList         `json:"sy"`
	GX      numList         `json:"gx"`
	GY      numList         `json:"gy"`
	A       numList         `json:"a"`
}

func or(p *float64, d float64) float64 {
	if p == nil {
		return d
	}
	return *p
}

func clamp01(t float64) float64 { return math.Min(1, math.Max(0, t)) }

func impulse(t, f, z float64) float64 {
	if t <= 0 {
		return 0
	}
	s := 2 * math.Pi * f
	o := s * math.Sqrt(1-z*z)
	a := math.Atan(o/(z*s)) / o
	peak := math.Exp(-z*s*a) * math.Sin(o*a)
	return math.Exp(-z*s*t) * math.Sin(o*t) / peak
}

func settle(t, f, z float64) float64 {
	if t <= 0 {
		return 1
	}
	s := 2 * math.Pi * f
	o := s * math.Sqrt(1-z*z)
	return math.Exp(-z*s*t) * (math.Cos(o*t) + z*s/o*math.Sin(o*t))
}

func easeOut(t float64) float64 { return 1 - math.Pow(1-clamp01(t), 3) }

func easeInOut(t float64) float64 {
	t = clamp01(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(-2*t+2, 3)/2
}

const keysStep, keysSettle = 150.0, 0.42

func (f *fxSpec) props() []string {
	var out []string
	for _, k := range []string{"x", "y", "r", "s", "sx", "sy", "gx", "gy", "a"} {
		if len(f.list(k)) > 0 {
			out = append(out, k)
		}
	}
	return out
}

func (f *fxSpec) list(k string) numList {
	switch k {
	case "x":
		return f.X
	case "y":
		return f.Y
	case "r":
		return f.Rot
	case "s":
		return f.S
	case "sx":
		return f.SX
	case "sy":
		return f.SY
	case "gx":
		return f.GX
	case "gy":
		return f.GY
	case "a":
		return f.A
	}
	return nil
}

func (f *fxSpec) keyFrames() int {
	n := 1
	for _, k := range f.props() {
		n = max(n, len(f.list(k)))
	}
	return n
}

func (f *fxSpec) length(groups int) float64 {
	turns := or(f.Turns, 1)
	switch f.T {
	case "bounce":
		if f.By {
			return 720 + float64(groups-1)*or(f.Stagger, 90)
		}
		return 720
	case "beat":
		return 760
	case "wiggle":
		return 1000 + f.Delay
	case "shake":
		if f.Ms > 0 {
			return f.Ms
		}
		return 520
	case "rotate":
		if math.Abs(or(f.Deg, 360)) >= 180 {
			return 1050
		}
		return 820
	case "flip":
		return 820 * turns
	case "orbit":
		return 700 * turns
	case "draw":
		return 380 + float64(groups-1)*or(f.Stagger, 150) + 40
	case "from":
		l := 760 + f.Delay
		if f.By {
			l += float64(groups-1) * or(f.Stagger, 80)
		}
		return l
	case "turn":
		if f.Ms > 0 {
			return f.Ms
		}
		return 1100
	case "keys":
		if f.Ms > 0 {
			return f.Ms + keysSettle*1000
		}
		l := 190 + float64(f.keyFrames()-1)*keysStep + keysSettle*1000
		if f.By {
			l += 70
		}
		return l
	}
	return 0
}

func (f *fxSpec) looping() bool { return f.T == "turn" }

func setProp(p *pose, k string, v float64) {
	switch k {
	case "x":
		p.x = v
	case "y":
		p.y = v
	case "r":
		p.r = v
	case "s":
		p.s = v
	case "sx":
		p.sx = v
	case "sy":
		p.sy = v
	case "gx":
		p.gx, p.hasG = v, true
	case "gy":
		p.gy, p.hasG = v, true
	case "a":
		p.a, p.hasA = v, true
	}
}

func restValue(k string) float64 {
	switch k {
	case "x", "y", "r":
		return 0
	}
	return 1
}

func sign(v float64) float64 {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func (f *fxSpec) pose(e float64, i, groups int) pose {
	p := restPose()
	turns := or(f.Turns, 1)
	switch f.T {
	case "bounce":
		if f.By {
			e -= float64(i) * or(f.Stagger, 90)
		}
		s := e / 1000
		amp := or(f.Amp, 1.6)
		a := impulse(s-0.07, 1.9, 0.45)
		squash := 0.0
		if s > 0 && s < 0.07 {
			squash = math.Sin(math.Pi * s / 0.07)
		}
		c := impulse(s-0.07, 3.8, 0.5)
		if f.Dir == "down" {
			p.y = amp * a
		} else {
			p.y = -amp * math.Max(a, -0.35)
		}
		p.sy = 1 - 0.07*squash + 0.03*math.Max(c, -0.6)
		p.sx = 1 + 0.04*squash
	case "beat":
		hump := func(o float64) float64 {
			a := (e - o) / 200
			if a > 0 && a < 1 {
				return math.Pow(math.Sin(math.Pi*a), 2)
			}
			return 0
		}
		amp := or(f.Amp, 0.12)
		p.s = 1 + amp*hump(0) + amp*0.7*hump(240) + 0.015*math.Max(0, impulse((e-420)/1000, 3, 0.5))
	case "wiggle":
		n := (e - f.Delay) / 1000
		if n > 0 {
			decay := math.Exp(-n*3.6) * clamp01(n/0.05)
			p.r = or(f.Deg, 10) * decay * math.Sin(2*math.Pi*or(f.Hz, 3)*n)
		}
	case "shake":
		s := e / f.length(groups)
		amp := 0.7
		if len(f.X) > 0 {
			amp = f.X[0]
		}
		p.x = amp * math.Sin(2*math.Pi*7*s) * math.Sin(math.Pi*clamp01(s))
	case "rotate":
		deg := or(f.Deg, 360)
		big := math.Abs(deg) >= 180
		fr, z := 1.9, 0.5
		if big {
			fr, z = 1.25, 0.62
		}
		p.r = deg * (1 - settle(e/1000, fr, z))
		if f.Dip > 0 {
			p.s = 1 - f.Dip*clamp01(e/50)*clamp01((f.length(groups)-e)/260)
		}
	case "flip":
		p.sx = math.Cos(2 * math.Pi * turns * easeInOut(e/f.length(groups)))
	case "orbit":
		s := 2 * math.Pi * turns * easeInOut(e/f.length(groups))
		r := or(f.Radius, 0.9)
		p.x = r * math.Sin(s)
		p.y = r * (math.Cos(s) - 1) * 0.9
	case "draw":
		p.w, p.hasW = easeOut((e-float64(i)*or(f.Stagger, 150))/380), true
	case "from":
		e -= f.Delay
		if f.By {
			e -= float64(i) * or(f.Stagger, 80)
		}
		s := e / 1000
		k := settle(math.Max(s, 0), or(f.Hz, 2.2), or(f.Z, 0.55))
		for _, prop := range []string{"x", "y", "r", "s", "sx", "sy", "gx", "gy"} {
			if l := f.list(prop); len(l) > 0 {
				w := restValue(prop)
				setProp(&p, prop, w+(l[0]-w)*k)
			}
		}
		if len(f.A) > 0 {
			setProp(&p, "a", f.A[0]+(1-f.A[0])*easeOut(s/0.18))
		}
	case "turn":
		ms := f.Ms
		if ms == 0 {
			ms = 1100
		}
		from := float64(0)
		if i < len(f.At) {
			from = f.At[i]
		}
		ang := from + f.Step*(math.Mod(e, ms)/ms)
		edgeLow, edgeHigh := 70.0, 90.0
		if len(f.Edge) >= 2 {
			edgeLow, edgeHigh = f.Edge[0], f.Edge[1]
		}
		near := math.Abs(math.Mod(ang+540, 360) - 180)
		rad := math.Pi / 180
		gx := 1.0
		if d := math.Sin(from * rad); d != 0 {
			gx = math.Sin(ang*rad) / d
		}
		p.gx, p.hasG = gx, true
		p.a, p.hasA = 1-clamp01((near-edgeLow)/(edgeHigh-edgeLow)), true
	case "keys":
		f.keysPose(&p, e, i)
	}
	return p
}

func (f *fxSpec) keysPose(p *pose, e float64, i int) {
	if f.By {
		e -= float64(i) * or(f.Stagger, 70)
	}
	span := 190 + float64(f.keyFrames()-1)*keysStep
	if f.Ms > 0 {
		span = f.Ms
	}
	for _, k := range f.props() {
		frames := f.list(k)
		rest := restValue(k)
		start := rest
		if k == "a" && f.Ghost {
			start = 0
		}
		h := append([]float64{start}, frames...)
		last := frames[len(frames)-1]
		switch {
		case e <= 0:
			setProp(p, k, start)
		case e < span:
			b := span / float64(len(frames))
			dir := func(g int) float64 { return sign(h[g+1] - h[g]) }
			x := min(len(frames)-1, int(math.Floor(e/b)))
			q := x + 1
			if d := dir(x); d != 0 {
				for x > 0 && dir(x-1) == d {
					x--
				}
				for q < len(frames) && dir(q) == d {
					q++
				}
			}
			l := (e - float64(x)*b) / (float64(q-x) * b)
			ease := easeInOut(l)
			if x == 0 {
				ease = easeOut(l)
			}
			setProp(p, k, h[x]+(h[q]-h[x])*ease)
		case k == "a":
			setProp(p, k, last+(start-last)*easeOut((e-span)/(keysSettle*600)))
		default:
			setProp(p, k, rest+(last-rest)*settle((e-span)/1000, 2.2, 0.55))
		}
	}
}

func (f *fxSpec) groups() [][]string {
	var all string
	if json.Unmarshal(f.On, &all) == nil || len(f.On) == 0 {
		return [][]string{{"all"}}
	}
	var raw []json.RawMessage
	_ = json.Unmarshal(f.On, &raw)
	var gs [][]string
	for _, r := range raw {
		var one string
		if json.Unmarshal(r, &one) == nil {
			gs = append(gs, []string{one})
			continue
		}
		var many []string
		_ = json.Unmarshal(r, &many)
		gs = append(gs, many)
	}
	if f.By || slices.Contains([]string{"draw", "variable", "turn", "leaf", "scan"}, f.T) {
		return gs
	}
	var flat []string
	for _, g := range gs {
		flat = append(flat, g...)
	}
	return [][]string{flat}
}
