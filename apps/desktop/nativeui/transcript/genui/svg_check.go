package genui

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	svgShownWidth   = 720.0
	svgMeasureSide  = 1600.0
	svgMeasureLimit = 120
	svgCheckBudget  = 10 * time.Second
	svgMaxProblems  = 12
	svgCapHeight    = 0.71
	svgMinFont      = 10.0
	svgGoodFont     = 12.0
	svgInkAlpha     = 8
	svgCoarse       = 4.0
	svgBoxPadding   = 12.0
)

type SVGReport struct {
	Invalid []string
	Layout  []string
}

type svgMark struct {
	node    *svgNode
	label   string
	ink     svgBox
	rotated bool
}

type svgChecker struct {
	root     *svgNode
	view     svgBox
	deadline time.Time
	tol      float64
	report   *SVGReport
}

func CheckSVG(source, font string) SVGReport {
	var report SVGReport
	root, view, err := prepareSVG(source, font, theme.SchemeFor(false, ""), theme.SchemeFor(true, ""))
	if err != nil {
		report.Invalid = []string{err.Error()}
		return report
	}
	doc, err := drawSVG(root, nil)
	if err != nil {
		report.Invalid = []string{err.Error()}
		return report
	}
	if missing := doc.Unsupported(); len(missing) > 0 {
		report.Invalid = []string{"these cannot be drawn, remove them: " + strings.Join(missing, ", ")}
		return report
	}
	c := &svgChecker{root: root, view: view, deadline: time.Now().Add(svgCheckBudget), report: &report}
	natural, _ := doc.Size()
	c.run(min(float64(natural), svgShownWidth) / view.w)
	return report
}

func (c *svgChecker) problem(format string, args ...any) {
	if len(c.report.Layout) < svgMaxProblems {
		c.report.Layout = append(c.report.Layout, fmt.Sprintf(format, args...))
	}
}

func (c *svgChecker) run(shown float64) {
	pad := max(min(c.view.w, c.view.h)/2, 120)
	wide := svgBox{c.view.x - pad, c.view.y - pad, c.view.w + 2*pad, c.view.h + 2*pad}
	c.tol = max(1.5, 1.5*max(wide.w, wide.h)/svgMeasureSide)
	texts, shapes := c.collect()
	texts, shapes = c.measured(texts, wide), c.measured(shapes, wide)
	for _, t := range texts {
		if t.ink.w == 0 && !c.lacksGlyphs(t, wide) {
			c.problem("%s is not visible; move it inside the canvas or remove it", t.label)
		}
	}
	texts = slices.DeleteFunc(texts, func(m svgMark) bool { return m.ink.w == 0 })
	shapes = slices.DeleteFunc(shapes, func(m svgMark) bool { return m.ink.w == 0 })
	for _, t := range texts {
		c.checkCanvas(t)
		if !t.rotated {
			c.checkBox(t, shapes)
			c.checkFont(t, shown)
		}
	}
	for _, shape := range shapes {
		if !covers(shape.ink, c.view, c.tol) {
			c.checkCanvas(shape)
		}
	}
	c.checkOverlaps(texts)
}

func (c *svgChecker) collect() (texts, shapes []svgMark) {
	var walk func(n *svgNode, rotated bool)
	walk = func(n *svgNode, rotated bool) {
		turn := n.attr("transform") + n.attr("style")
		rotated = rotated || strings.Contains(turn, "rotate") || strings.Contains(turn, "matrix") || strings.Contains(turn, "skew")
		switch n.name {
		case "", "defs", "symbol", "clipPath", "mask", "marker", "pattern", "linearGradient", "radialGradient", "style", "title", "desc", "metadata":
			return
		case "text":
			if words := strings.Join(strings.Fields(n.content()), " "); words != "" && len(texts) < svgMeasureLimit {
				texts = append(texts, svgMark{node: n, label: quoteSVGText(words), rotated: rotated})
			}
			return
		case "rect", "circle", "ellipse", "polygon":
			if len(shapes) < svgMeasureLimit {
				shapes = append(shapes, svgMark{node: n, label: "The " + n.name})
			}
			return
		}
		for _, kid := range n.kids {
			walk(kid, rotated)
		}
	}
	walk(c.root, false)
	return texts, shapes
}

func (n *svgNode) content() string {
	if n.name == "" {
		return n.text
	}
	var out strings.Builder
	for _, kid := range n.kids {
		out.WriteString(kid.content())
	}
	return out.String()
}

func quoteSVGText(text string) string {
	if runes := []rune(text); len(runes) > 24 {
		text = string(runes[:23]) + "…"
	}
	return `"` + text + `"`
}

func (c *svgChecker) measured(marks []svgMark, region svgBox) []svgMark {
	scale := min(1, svgMeasureSide/max(region.w, region.h))
	var out []svgMark
	for _, m := range marks {
		if time.Now().After(c.deadline) {
			break
		}
		ink, ok := c.ink(m.node, region, scale/svgCoarse)
		if ok && ink.w > 0 {
			ink, ok = c.ink(m.node, ink.grown(2*svgCoarse/scale), scale)
		}
		if ok {
			m.ink = ink
			out = append(out, m)
		}
	}
	return out
}

func (c *svgChecker) ink(target *svgNode, region svgBox, scale float64) (svgBox, bool) {
	chain := map[*svgNode]bool{}
	for n := target; n != nil; n = n.parent {
		chain[n] = true
	}
	inside := func(n *svgNode) bool {
		for ; n != nil; n = n.parent {
			if n == target || n.name == "defs" || n.name == "style" {
				return true
			}
		}
		return false
	}
	w, h := max(int(math.Ceil(region.w*scale)), 1), max(int(math.Ceil(region.h*scale)), 1)
	root := *c.root
	root.attrs = slices.DeleteFunc(slices.Clone(root.attrs), func(a xml.Attr) bool {
		return a.Name.Space == "" && slices.Contains([]string{"viewBox", "width", "height", "preserveAspectRatio"}, a.Name.Local)
	})
	root.setAttr("viewBox", strings.Join([]string{svgNumber(region.x), svgNumber(region.y), svgNumber(float64(w) / scale), svgNumber(float64(h) / scale)}, " "))
	root.setAttr("width", svgNumber(float64(w)))
	root.setAttr("height", svgNumber(float64(h)))
	doc, err := drawSVG(&root, func(n *svgNode) bool { return n == &root || chain[n] || inside(n) })
	if err != nil {
		return svgBox{}, false
	}
	b := inkBounds(doc.Image(w, h, nil))
	if b.Empty() {
		return svgBox{}, true
	}
	return svgBox{
		region.x + float64(b.Min.X)/scale, region.y + float64(b.Min.Y)/scale,
		float64(b.Dx()) / scale, float64(b.Dy()) / scale,
	}, true
}

func inkBounds(img *image.RGBA) image.Rectangle {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	out := image.Rectangle{Min: image.Pt(w, h)}
	for y := range h {
		row := img.Pix[y*img.Stride : y*img.Stride+w*4]
		first, last := -1, -1
		for x := 3; x < len(row); x += 4 {
			if row[x] > svgInkAlpha {
				if first < 0 {
					first = x / 4
				}
				last = x / 4
			}
		}
		if first >= 0 {
			out.Min.X, out.Max.X = min(out.Min.X, first), max(out.Max.X, last+1)
			out.Min.Y, out.Max.Y = min(out.Min.Y, y), y+1
		}
	}
	if out.Min.X >= out.Max.X {
		return image.Rectangle{}
	}
	return out
}

func covers(outer, inner svgBox, tol float64) bool {
	return inner.x >= outer.x-tol && inner.y >= outer.y-tol && inner.right() <= outer.right()+tol && inner.bottom() <= outer.bottom()+tol
}

func holds(b svgBox, x, y float64) bool {
	return x >= b.x && x <= b.right() && y >= b.y && y <= b.bottom()
}

func (c *svgChecker) checkCanvas(m svgMark) {
	for _, side := range []struct {
		name string
		past float64
	}{
		{"left", c.view.x - m.ink.x},
		{"top", c.view.y - m.ink.y},
		{"right", m.ink.right() - c.view.right()},
		{"bottom", m.ink.bottom() - c.view.bottom()},
	} {
		if side.past > c.tol {
			c.problem("%s at (%.0f,%.0f) runs %.0f past the %s edge of the canvas; move it in or enlarge the viewBox", m.label, m.ink.x, m.ink.y, side.past, side.name)
			return
		}
	}
}

func (c *svgChecker) checkBox(t svgMark, shapes []svgMark) {
	home := math.Inf(1)
	for _, s := range shapes {
		if covers(s.ink, t.ink, c.tol) {
			home = min(home, s.ink.w*s.ink.h)
		}
	}
	mid := t.ink.y + t.ink.h/2
	probes := []float64{t.ink.x + t.ink.w/2, t.ink.x, t.ink.right()}
	hit, found := svgBox{}, false
	for _, s := range shapes {
		b := s.ink
		if b.w*b.h >= home || b.w < 2*t.ink.h || b.h < t.ink.h || covers(b, t.ink, c.tol) {
			continue
		}
		if slices.ContainsFunc(probes, func(x float64) bool { return holds(b, x, mid) }) && (!found || b.w*b.h < hit.w*hit.h) {
			hit, found = b, true
		}
	}
	switch {
	case !found:
	case t.ink.w > hit.w-2*c.tol:
		c.problem("%s is %.0f wide but its box at (%.0f,%.0f) is %.0f wide; widen the box to at least %.0f or split the text into more lines", t.label, t.ink.w, hit.x, hit.y, hit.w, math.Ceil(t.ink.w+2*svgBoxPadding))
	default:
		c.problem("%s crosses the border of the box at (%.0f,%.0f), %.0fx%.0f; move it fully inside or outside", t.label, hit.x, hit.y, hit.w, hit.h)
	}
}

func (c *svgChecker) lacksGlyphs(t svgMark, region svgBox) bool {
	ink, ok := c.letterInk(t, region, min(1, svgMeasureSide/max(region.w, region.h)))
	return ok && ink.w > 0
}

func (c *svgChecker) letterInk(t svgMark, region svgBox, scale float64) (svgBox, bool) {
	sampled := false
	var sample func(n, parent *svgNode) *svgNode
	sample = func(n, parent *svgNode) *svgNode {
		out := *n
		out.parent, out.kids = parent, nil
		if n.name == "" {
			switch {
			case strings.TrimSpace(n.text) == "":
			case sampled:
				out.text = ""
			default:
				out.text, sampled = "H", true
			}
		}
		for _, kid := range n.kids {
			out.kids = append(out.kids, sample(kid, &out))
		}
		return &out
	}
	letter := sample(t.node, t.node.parent)
	parent := t.node.parent
	at := slices.Index(parent.kids, t.node)
	parent.kids[at] = letter
	defer func() { parent.kids[at] = t.node }()
	return c.ink(letter, region, scale)
}

func (c *svgChecker) checkFont(t svgMark, shown float64) {
	if time.Now().After(c.deadline) {
		return
	}
	pad := max(t.ink.h, 8)
	region := svgBox{t.ink.x - pad, t.ink.y - pad, t.ink.w + 2*pad, t.ink.h + 2*pad}
	ink, ok := c.letterInk(t, region, min(8, svgMeasureSide/max(region.w, region.h)))
	if !ok || ink.h == 0 {
		return
	}
	size := ink.h / svgCapHeight
	if size*shown < svgMinFont {
		c.problem("%s has a font size of about %.0f, which reads as %.0fpx in the conversation; use at least %.0f", t.label, size, size*shown, math.Ceil(svgGoodFont/shown))
	}
}

func (c *svgChecker) checkOverlaps(texts []svgMark) {
	flat := slices.DeleteFunc(slices.Clone(texts), func(m svgMark) bool { return m.rotated })
	slices.SortStableFunc(flat, func(a, b svgMark) int { return cmp.Compare(a.ink.y, b.ink.y) })
	for i, a := range flat {
		for _, b := range flat[i+1:] {
			w := min(a.ink.right(), b.ink.right()) - max(a.ink.x, b.ink.x)
			h := min(a.ink.bottom(), b.ink.bottom()) - max(a.ink.y, b.ink.y)
			if w > c.tol && h > c.tol && a.label != b.label {
				c.problem("%s and %s overlap at (%.0f,%.0f); move them apart", a.label, b.label, max(a.ink.x, b.ink.x), b.ink.y)
			}
		}
	}
}
