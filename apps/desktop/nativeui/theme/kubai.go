package theme

import (
	"embed"
	"encoding/json"
	"math"
	"sync"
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

var (
	kubaiSources = sync.OnceValue(parseKubaiSources)
	motionIcons  iconCache[*motionIcon]
)

func parseKubaiSources() map[string]json.RawMessage {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(kubaiJSON, &raw); err != nil {
		panic(err)
	}
	return raw
}

func lookupIcon(name string) *motionIcon {
	return motionIcons.get(name, func() *motionIcon {
		raw, ok := kubaiSources()[name]
		if !ok {
			panic("kubai icon not vendored: " + name)
		}
		var src kubaiIcon
		if err := json.Unmarshal(raw, &src); err != nil {
			panic(err)
		}
		return newMotionIcon(name, src)
	})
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

type glyphView struct {
	box        ui.Element
	icon       *motionIcon
	col, hover style.Color
	followed   bool
	hovered    bool
	start      time.Time
}

func newGlyphView(size float32, trigger *ui.Element) *glyphView {
	g := &glyphView{
		box:      ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)),
		followed: trigger != nil,
	}
	if trigger != nil {
		OnHover(*trigger, g.triggerHovered)
	}
	g.box.Draw(g.draw)
	return g
}

func (g *glyphView) triggerHovered(in bool) {
	if in == g.hovered {
		return
	}
	g.hovered = in
	if in {
		c := ui.Current()
		g.play(c.Now(), c.Preferences().ReduceMotion)
	}
	if !g.start.IsZero() || g.hover.IsSet() {
		g.box.Repaint()
	}
}

func (g *glyphView) play(now time.Time, reduceMotion bool) {
	if !reduceMotion && len(g.icon.effects) > 0 {
		g.start = now
	}
}

func (g *glyphView) draw(p *ui.Painter, r ui.Rect) {
	now := p.Now()
	if !g.followed {
		h := p.Hovered()
		if h && !g.hovered {
			g.play(now, p.Preferences().ReduceMotion)
		}
		g.hovered = h
	}
	c := g.col
	if g.hovered && g.hover.IsSet() {
		c = g.hover
	}
	if g.icon.loop && !g.hovered {
		g.start = time.Time{}
	}
	e := float64(now.Sub(g.start).Microseconds()) / 1000
	if g.start.IsZero() || (!g.icon.loop && e >= g.icon.length) {
		g.start = time.Time{}
		p.Icon(g.icon.still, r, c)
		return
	}
	p.Transform(ui.Translation(r.X, r.Y), func() { g.icon.draw(p, r.W, c, e) })
	p.RepaintNext()
}

func glyph(name string, size float32, col, hover style.Color, trigger *ui.Element) ui.Element {
	g := newGlyphView(size, trigger)
	g.icon, g.col, g.hover = lookupIcon(name), col, hover
	return g.box
}

func GlyphDynamic(nameFn func() string, size float32, colFn, hoverFn func() style.Color, trigger *ui.Element) ui.Element {
	g := newGlyphView(size, trigger)
	ui.Effect(func() {
		icon, col, hover := lookupIcon(nameFn()), colFn(), style.Color{}
		if hoverFn != nil {
			hover = hoverFn()
		}
		if icon == g.icon && col == g.col && hover == g.hover {
			return
		}
		if icon != g.icon {
			g.icon, g.start = icon, time.Time{}
		}
		g.col, g.hover = col, hover
		g.box.Repaint()
	})
	return g.box
}

func Glyph(name string, size float32, col style.Color) ui.Element {
	return glyph(name, size, col, style.Color{}, nil)
}

func GlyphFunc(nameFn func() string, size float32, colFn func() style.Color) ui.Element {
	return GlyphDynamic(nameFn, size, colFn, nil, nil)
}

func GlyphFor(trigger ui.Element, name string, size float32, col style.Color) ui.Element {
	return glyph(name, size, col, style.Color{}, &trigger)
}

func GlyphForFunc(trigger ui.Element, nameFn func() string, size float32, colFn func() style.Color) ui.Element {
	return GlyphDynamic(nameFn, size, colFn, nil, &trigger)
}

func MutedGlyphFor(trigger ui.Element, name string, size float32) ui.Element {
	return glyph(name, size, style.Palette.TextMuted, style.Palette.Text, &trigger)
}

func ToneGlyphFor(trigger ui.Element, name string, size float32, tone style.Color) ui.Element {
	return glyph(name, size, style.Palette.TextMuted, tone, &trigger)
}

func DangerGlyphFor(trigger ui.Element, name string, size float32) ui.Element {
	return glyph(name, size, style.Palette.TextMuted, style.Palette.AccentText, &trigger)
}

func StillGlyphFor(trigger ui.Element, name string, size float32, col, hover style.Color) ui.Element {
	return hoverIcon(trigger, lookupIcon(name).still, size, col, hover)
}

func GlyphSVG(name string) *ui.SVG {
	return lookupIcon(name).still
}
