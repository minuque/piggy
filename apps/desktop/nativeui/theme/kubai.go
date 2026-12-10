package theme

import (
	"embed"
	"encoding/json"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const strokeUnits = 1.5

var occBand = (strokeUnits + 2*(0.5*strokeUnits+0.75)) / 2

//go:embed icons/kubai.json
var kubaiJSON []byte

//go:embed icons/*.svg
var stillFS embed.FS

type kubaiPart struct {
	D     string `json:"d"`
	K     string `json:"k"`
	Key   string `json:"key"`
	Part  string `json:"part"`
	Cap   string `json:"cap"`
	Ghost bool   `json:"ghost"`
	Occ   bool   `json:"occ"`
	CutD  string `json:"cutD"`
}

type kubaiIcon struct {
	Parts []kubaiPart     `json:"parts"`
	FX    json.RawMessage `json:"fx"`
}

type effect struct {
	spec   fxSpec
	groups [][]string
	length float64
	origin *[2]float64
}

type motionPart struct {
	kubaiPart
	segs    []seg
	cut     []seg
	cutters []int
}

type motionIcon struct {
	parts   []motionPart
	effects []effect
	length  float64
	loop    bool
	still   *ui.SVG
}

var motionIcons map[string]*motionIcon

func lookupIcon(name string) *motionIcon {
	if motionIcons == nil {
		var raw map[string]kubaiIcon
		if err := json.Unmarshal(kubaiJSON, &raw); err != nil {
			panic(err)
		}
		motionIcons = make(map[string]*motionIcon, len(raw))
		for n, ic := range raw {
			motionIcons[n] = newMotionIcon(n, ic)
		}
	}
	ic, ok := motionIcons[name]
	if !ok {
		panic("kubai icon not vendored: " + name)
	}
	return ic
}

func newMotionIcon(name string, ic kubaiIcon) *motionIcon {
	data, err := stillFS.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	still, err := ui.ParseSVG(data)
	if err != nil {
		panic(err)
	}
	m := &motionIcon{still: still}
	for _, p := range ic.Parts {
		mp := motionPart{kubaiPart: p, segs: parseSegs(p.D)}
		switch {
		case p.CutD != "":
			mp.cut = parseSegs(p.CutD)
		case p.Occ:
			mp.cut = grow(mp.segs, occBand)
		}
		m.parts = append(m.parts, mp)
	}
	for i := range m.parts {
		for j := i + 1; j < len(m.parts); j++ {
			if m.parts[j].cut != nil && m.parts[j].Part != m.parts[i].Part {
				m.parts[i].cutters = append(m.parts[i].cutters, j)
			}
		}
	}
	var specs []fxSpec
	if len(ic.FX) > 0 && ic.FX[0] == '[' {
		_ = json.Unmarshal(ic.FX, &specs)
	} else if len(ic.FX) > 0 && string(ic.FX) != "null" {
		var one fxSpec
		_ = json.Unmarshal(ic.FX, &one)
		specs = []fxSpec{one}
	}
	for _, s := range specs {
		e := effect{spec: s, groups: s.groups(), origin: s.O}
		e.length = s.length(len(e.groups))
		if s.looping() {
			m.loop = true
		}
		if s.OBadge {
			if p := m.part(e.groups[0][0]); p != nil {
				x0, y0, x1, y1 := segBounds(p.segs)
				e.origin = &[2]float64{(x0 + x1) / 2, (y0 + y1) / 2}
			}
		}
		m.effects = append(m.effects, e)
		m.length = math.Max(m.length, e.length)
	}
	return m
}

func grow(segs []seg, band float64) []seg {
	x0, y0, x1, y1 := segBounds(segs)
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 {
		return segs
	}
	m := scaleAbout((w+2*band)/w, (h+2*band)/h, (x0+x1)/2, (y0+y1)/2)
	out := make([]seg, len(segs))
	for i, s := range segs {
		out[i] = s
		for k := range s.pts {
			out[i].pts[k] = m.apply(s.pts[k])
		}
	}
	return out
}

func (m *motionIcon) part(key string) *motionPart {
	for i := range m.parts {
		if m.parts[i].Key == key {
			return &m.parts[i]
		}
	}
	return nil
}

func (m *motionIcon) poses(e float64) map[string]pose {
	out := map[string]pose{}
	for _, fx := range m.effects {
		for gi, g := range fx.groups {
			p := fx.spec.pose(e, gi, len(fx.groups))
			p.o = fx.origin
			for _, key := range g {
				base, ok := out[key]
				if !ok {
					base = restPose()
				}
				out[key] = base.merge(p)
			}
		}
	}
	return out
}

func (m *motionIcon) partTransform(i int, poses map[string]pose, unit affine) (affine, pose) {
	all, ok := poses["all"]
	if !ok {
		all = restPose()
	}
	own, ok := poses[m.parts[i].Key]
	if !ok {
		own = restPose()
	}
	g := own
	if !own.hasG {
		g = all
	}
	t := identity
	if g.hasG {
		ox, oy := g.origin()
		t = scaleAbout(g.gx, g.gy, ox, oy)
	}
	t = t.then(poseAffine(own)).then(poseAffine(all)).then(unit)
	eff := all.merge(own)
	if m.parts[i].Ghost && !eff.hasA {
		eff.a, eff.hasA = 0, true
	}
	return t, eff
}

type drawOp struct {
	part  int
	path  *ui.Path
	clips []*ui.Path
	alpha float64
}

var clipFrame = []seg{
	{kind: segMove, pts: [3][2]float64{{-12, -12}}},
	{kind: segLine, pts: [3][2]float64{{36, -12}}},
	{kind: segLine, pts: [3][2]float64{{36, 36}}},
	{kind: segLine, pts: [3][2]float64{{-12, 36}}},
	{kind: segClose},
}

func (m *motionIcon) frame(size float32, e float64) []drawOp {
	k := float64(size) / 24
	unit := affine{k, 0, 0, k, 0, 0}
	poses := m.poses(e)
	ops := make([]drawOp, 0, len(m.parts))
	for i, part := range m.parts {
		t, eff := m.partTransform(i, poses, unit)
		op := drawOp{part: i, alpha: 1}
		if eff.hasA {
			op.alpha = clamp01(eff.a)
		}
		if op.alpha <= 0 || (eff.hasW && eff.w < 0.01) {
			continue
		}
		op.path = buildPath(part.segs, t)
		if eff.hasW && eff.w < 1 {
			op.path.Trim(0, float32(eff.w))
		}
		for _, j := range part.cutters {
			ct, _ := m.partTransform(j, poses, unit)
			clip := emitPath(buildPath(clipFrame, unit), m.parts[j].cut, ct)
			clip.FillRule(ui.EvenOdd)
			op.clips = append(op.clips, clip)
		}
		ops = append(ops, op)
	}
	return ops
}

func (m *motionIcon) draw(p *ui.Painter, size float32, col style.Color, e float64) {
	width := size * strokeUnits / 24
	for _, op := range m.frame(size, e) {
		c := col
		if op.alpha < 1 {
			c = col.Alpha(float32(op.alpha))
		}
		draw := func() { m.stroke(p, m.parts[op.part], op.path, width, c) }
		for _, clip := range op.clips {
			inner := draw
			draw = func() { p.ClipPath(clip, inner) }
		}
		draw()
	}
}

func (m *motionIcon) stroke(p *ui.Painter, part motionPart, path *ui.Path, width float32, c style.Color) {
	if part.K == "solid" {
		p.FillPath(path, c)
		return
	}
	if part.Cap == "butt" {
		path.Cap(ui.ButtCap)
	}
	path.Join(ui.RoundJoin)
	p.StrokePath(path, width, c)
}

func glyph(name string, size float32, col, hover style.Color, trigger *ui.Element) ui.Element {
	ic := lookupIcon(name)
	box := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true))
	var start time.Time
	var hovered bool
	if trigger != nil {
		trigger.OnHover(func(in bool) {
			if in && !hovered {
				c := ui.Current()
				if !c.Preferences().ReduceMotion && len(ic.effects) > 0 {
					start = c.Now()
					box.Repaint()
				}
			}
			if in != hovered && hover.IsSet() {
				box.Repaint()
			}
			hovered = in
		})
	}
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		now := p.Now()
		if trigger == nil {
			h := p.Hovered()
			if h && !hovered && !p.Preferences().ReduceMotion && len(ic.effects) > 0 {
				start = now
			}
			hovered = h
		}
		c := col
		if hovered && hover.IsSet() {
			c = hover
		}
		if ic.loop && !hovered {
			start = time.Time{}
		}
		e := float64(now.Sub(start).Microseconds()) / 1000
		moving := !start.IsZero() && (ic.loop || e < ic.length)
		if !moving {
			start = time.Time{}
			p.Icon(ic.still, r, c)
			return
		}
		p.Transform(ui.Translation(r.X, r.Y), func() {
			ic.draw(p, r.W, c, e)
		})
		p.RepaintNext()
	})
}

func glyphDynamic(nameFn func() string, size float32, colFn, hoverFn func() style.Color, trigger *ui.Element) ui.Element {
	box := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true))
	var curName string
	var ic *motionIcon
	var curCol, curHover style.Color
	var start time.Time
	var hovered bool
	if trigger != nil {
		trigger.OnHover(func(in bool) {
			if in && !hovered && ic != nil {
				c := ui.Current()
				if !c.Preferences().ReduceMotion && len(ic.effects) > 0 {
					start = c.Now()
					box.Repaint()
				}
			}
			if in != hovered && curHover.IsSet() {
				box.Repaint()
			}
			hovered = in
		})
	}
	ui.Effect(func() {
		next := nameFn()
		nextCol := colFn()
		changed := false
		if next != curName || ic == nil {
			curName = next
			ic = lookupIcon(curName)
			start = time.Time{}
			changed = true
		}
		if nextCol != curCol {
			curCol = nextCol
			changed = true
		}
		if hoverFn != nil {
			if nextHover := hoverFn(); nextHover != curHover {
				curHover = nextHover
				changed = true
			}
		}
		if changed {
			box.Repaint()
		}
	})
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		if ic == nil {
			return
		}
		now := p.Now()
		if trigger == nil {
			h := p.Hovered()
			if h && !hovered && !p.Preferences().ReduceMotion && len(ic.effects) > 0 {
				start = now
			}
			hovered = h
		}
		c := curCol
		if hovered && curHover.IsSet() {
			c = curHover
		}
		if ic.loop && !hovered {
			start = time.Time{}
		}
		e := float64(now.Sub(start).Microseconds()) / 1000
		moving := !start.IsZero() && (ic.loop || e < ic.length)
		if !moving {
			start = time.Time{}
			p.Icon(ic.still, r, c)
			return
		}
		p.Transform(ui.Translation(r.X, r.Y), func() {
			ic.draw(p, r.W, c, e)
		})
		p.RepaintNext()
	})
}

func Glyph(name string, size float32, col style.Color) ui.Element {
	return glyph(name, size, col, style.Color{}, nil)
}

func GlyphFunc(nameFn func() string, size float32, colFn func() style.Color) ui.Element {
	return glyphDynamic(nameFn, size, colFn, nil, nil)
}

func GlyphFor(trigger ui.Element, name string, size float32, col style.Color) ui.Element {
	return glyph(name, size, col, style.Color{}, &trigger)
}

func GlyphForFunc(trigger ui.Element, nameFn func() string, size float32, colFn func() style.Color) ui.Element {
	return glyphDynamic(nameFn, size, colFn, nil, &trigger)
}

func MutedGlyphFor(trigger ui.Element, name string, size float32) ui.Element {
	return glyph(name, size, style.Palette.TextMuted, style.Palette.Text, &trigger)
}

func DangerGlyphFor(trigger ui.Element, name string, size float32) ui.Element {
	return glyph(name, size, style.Palette.TextMuted, style.Palette.AccentText, &trigger)
}

func MutedGlyphForFunc(trigger ui.Element, nameFn func() string, size float32) ui.Element {
	return glyphDynamic(nameFn, size, func() style.Color { return style.Palette.TextMuted }, func() style.Color { return style.Palette.Text }, &trigger)
}

func StillGlyphFor(trigger ui.Element, name string, size float32, col, hover style.Color) ui.Element {
	ic := lookupIcon(name)
	box := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true))
	var hovered bool
	trigger.OnHover(func(in bool) {
		if in != hovered && hover.IsSet() {
			box.Repaint()
		}
		hovered = in
	})
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		c := col
		if hovered && hover.IsSet() {
			c = hover
		}
		p.Icon(ic.still, r, c)
	})
}

func GlyphSVG(name string) *ui.SVG {
	return lookupIcon(name).still
}
