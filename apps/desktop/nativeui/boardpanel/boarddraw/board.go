package boarddraw

import (
	"image"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

type Box struct{ X, Y, Width, Height float64 }

type mark struct {
	path     *ui.Path
	fill     bool
	color    string
	fallback string
	width    float32
}

type item struct {
	el     *element
	marks  []mark
	frame  *element
	origin point
	center point
	box    Box
	hole   *Box
	owner  *element
}

type Board struct {
	renderContext
	scene  *scene
	setter typesetter
	items  []item
	bounds Box
	images map[string]*picture
	parts  map[uint64]*part
	named  map[string]*part
	clear  bool
}

func isFrame(el *element) bool {
	return el.kind == elementTypeFrame || el.kind == elementTypeMagicFrame
}

func (b *Board) frameLabel(frame *element) *element {
	name := frame.name
	if !frame.hasName {
		name = "Frame"
		if frame.kind == elementTypeMagicFrame {
			name = "AI Frame"
		}
	}
	label := &element{
		kind:        elementTypeText,
		x:           frame.x,
		text:        strings.ReplaceAll(name, "\n", " "),
		strokeColor: frameNameColor,
		opacity:     100,
		fontSize:    frameNameFontSize,
		fontFamily:  fontFamilyHelvetica,
		lineHeight:  frameNameLineHeight,
	}
	label.width, label.height = b.setter.measure(label.text, label.fontFamily, label.fontSize, label.lineHeight)
	label.y = frame.y - frameNameOffsetY - label.height
	if label.width > frame.width {
		label.text = b.setter.truncate(label.text, label.fontFamily, label.fontSize, frame.width)
		label.width = frame.width
	}
	return label
}

func (b *Board) embedLabel(el *element) *element {
	text := el.link
	if text == "" {
		text = "Web Embed"
	}
	size := max(min(el.width/2, el.width/float64(len([]rune(text)))), el.width/30)
	label := &element{
		kind:        elementTypeText,
		text:        b.setter.wrap(text, fontFamilyHelvetica, size, el.width-20),
		strokeColor: el.strokeColor,
		opacity:     el.opacity,
		angle:       el.angle,
		frameID:     el.frameID,
		fontSize:    size,
		fontFamily:  fontFamilyHelvetica,
		lineHeight:  familyOf(fontFamilyHelvetica).lineHeight,
		textAlign:   textAlignCenter,
	}
	label.width, label.height = b.setter.measure(label.text, label.fontFamily, size, label.lineHeight)
	label.x = el.x + (el.width-label.width)/2
	label.y = el.y + (el.height-label.height)/2
	return label
}

func boundsOf(items []item) Box {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for i := range items {
		if items[i].frame != nil {
			continue
		}
		box := items[i].box
		minX, minY = min(minX, box.X), min(minY, box.Y)
		maxX, maxY = max(maxX, box.X+box.Width), max(maxY, box.Y+box.Height)
	}
	if minX > maxX {
		return Box{}
	}
	return Box{minX, minY, maxX - minX, maxY - minY}
}

func (b *Board) frameOf(el *element) *element {
	if el.frameID == "" {
		return nil
	}
	if frame := b.byID[el.frameID]; frame != nil && frame != el && isFrame(frame) {
		return frame
	}
	return nil
}

func (b *Board) item(el *element, twin *item) item {
	it := item{el: el, frame: b.frameOf(el), origin: point{el.x, el.y}}
	box := b.absoluteCoords(el, nil)
	it.center = point{box.cx, box.cy}
	edges := b.elementBounds(el)
	it.box = Box{edges[0], edges[1], edges[2] - edges[0], edges[3] - edges[1]}
	if container := b.container(el); el.kind == elementTypeText && container != nil && container.kind == elementTypeArrow {
		it.origin = point{box.x1, box.y1}
	}
	if text := b.boundTextElement(el); text != nil && el.kind == elementTypeArrow {
		at := b.boundTextPosition(el, text, nil)
		it.hole = &Box{at[0] - boundTextPadding, at[1] - boundTextPadding, text.width + boundTextPadding*2, text.height + boundTextPadding*2}
	}
	if twin != nil {
		it.marks = twin.marks
		return it
	}
	for _, shape := range elementShapes(el, b.scene.viewBackground, b.budget) {
		it.marks = append(it.marks, marksOf(shape)...)
	}
	if el.kind == elementTypeFreedraw {
		outline := freedrawOutline(el.points, el.pressures, el.simulatePress, el.strokeWidth)
		it.marks = append(it.marks, mark{path: outline, fill: true, color: el.strokeColor, fallback: defaultStrokeColor})
	}
	if el.kind == elementTypeImage {
		if b.images[el.fileID] == nil {
			b.images[el.fileID] = openPicture(b.scene.files[el.fileID])
		}
	}
	return it
}

func marksOf(shape drawable) []mark {
	o := shape.o
	var marks []mark
	for _, set := range shape.sets {
		if len(set.ops) == 0 {
			continue
		}
		path := pathOf(set.ops)
		switch set.kind {
		case setPath:
			if len(o.strokeLineDash) == 2 {
				path.Dash(0, float32(o.strokeLineDash[0]), float32(o.strokeLineDash[1]))
			}
			marks = append(marks, mark{path: path, color: o.stroke, fallback: defaultStrokeColor, width: float32(o.strokeWidth)})
		case setFillPath:
			if shape.shape == "curve" || shape.shape == "polygon" || shape.shape == "path" {
				path.FillRule(ui.EvenOdd)
			}
			marks = append(marks, mark{path: path, fill: true, color: o.fill, fallback: defaultBackgroundColor})
		case setFillSketch:
			weight := o.fillWeight
			if weight < 0 {
				weight = o.strokeWidth / 2
			}
			marks = append(marks, mark{path: path, color: o.fill, fallback: defaultBackgroundColor, width: float32(weight)})
		}
	}
	return marks
}

func pathOf(ops []roughOp) *ui.Path {
	path := new(ui.Path).Cap(ui.RoundCap).Join(ui.RoundJoin)
	for _, op := range ops {
		d := op.data
		switch op.kind {
		case opMove:
			path.MoveTo(float32(d[0]), float32(d[1]))
		case opLineTo:
			path.LineTo(float32(d[0]), float32(d[1]))
		case opBCurveTo:
			path.CubeTo(float32(d[0]), float32(d[1]), float32(d[2]), float32(d[3]), float32(d[4]), float32(d[5]))
		}
	}
	return path
}

func (b *Board) Draw(p *ui.Painter, dark bool, view Box) {
	t := typesetter{fonts: b.setter.fonts, shape: p.ShapeText}
	for i := range b.items {
		it := &b.items[i]
		if !it.reach().meets(view) {
			continue
		}
		draw := func() { b.drawItem(p, t, it, dark) }
		if it.frame != nil && b.scene.frameEnabled && b.scene.frameClip {
			p.Clip(rectOf(it.frame.x, it.frame.y, it.frame.width, it.frame.height), frameRadius, draw)
			continue
		}
		draw()
	}
}

func rectOf(x, y, w, h float64) ui.Rect {
	return ui.Rect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)}
}

func addRect(path *ui.Path, r ui.Rect) {
	path.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
}

func (b *Board) drawItem(p *ui.Painter, t typesetter, it *item, dark bool) {
	el := it.el
	pen := ink{dark: dark, opacity: el.opacity / 100}
	if it.frame != nil {
		pen.opacity *= it.frame.opacity / 100
	}
	body := func() {
		p.Transform(ui.Translation(float32(it.origin[0]), float32(it.origin[1])), func() {
			switch {
			case el.kind == elementTypeText:
				t.draw(p, el, pen.color(el.strokeColor, defaultStrokeColor))
			case el.kind == elementTypeImage:
				b.images[el.fileID].draw(p, el, pen)
			case isFrame(el):
				b.drawFrame(p, el, pen)
			}
			for _, m := range it.marks {
				if m.fill {
					p.FillPath(m.path, pen.color(m.color, m.fallback))
				} else {
					p.StrokePath(m.path, m.width, pen.color(m.color, m.fallback))
				}
			}
		})
	}
	if el.angle != 0 && !isFrame(el) {
		straight := body
		body = func() {
			p.Transform(ui.Rotation(float32(el.angle*180/math.Pi)).Around(float32(it.center[0]), float32(it.center[1])), straight)
		}
	}
	if it.hole != nil {
		area := it.box.grown(100 + el.strokeWidth*2)
		clip := new(ui.Path).FillRule(ui.EvenOdd)
		addRect(clip, rectOf(area.X, area.Y, area.Width, area.Height))
		addRect(clip, rectOf(it.hole.X, it.hole.Y, it.hole.Width, it.hole.Height))
		p.ClipPath(clip, body)
		return
	}
	body()
}

func (b *Board) drawFrame(p *ui.Painter, el *element, pen ink) {
	if !b.scene.frameEnabled || !b.scene.frameOutline {
		return
	}
	color := frameStrokeColor
	if el.kind == elementTypeMagicFrame {
		color = "#7affd7"
	}
	r := rectOf(-frameStrokeWidth/2, -frameStrokeWidth/2, el.width+frameStrokeWidth, el.height+frameStrokeWidth)
	p.Border(r, pen.color(color, frameStrokeColor), frameStrokeWidth, frameRadius+frameStrokeWidth/2)
}

func (b *Board) render(region Box, scale float64, dark bool, over func(p *ui.Painter)) *image.RGBA {
	w, h := int(math.Ceil(region.Width)), int(math.Ceil(region.Height))
	return ui.RenderDraw(w, h, float32(scale), func(p *ui.Painter, r ui.Rect) {
		b.Paper(p, r, dark)
		p.Transform(ui.Translation(float32(-region.X), float32(-region.Y)), func() { b.Draw(p, dark, region) })
		if over != nil {
			over(p)
		}
	})
}
