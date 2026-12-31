package boardpanel

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
)

const (
	gripSide  = 8.0
	gripReach = 9.0
	gripGap   = 6.0
	gripRoom  = 40.0
	gripDots  = 40
)

type grip struct {
	x, y   float64
	dirX   int
	dirY   int
	path   bool
	at     int
	cursor s.CursorShape
}

func (e *editor) grips() []grip {
	doc := e.doc()
	ids := e.ids()
	if doc == nil || len(ids) == 0 || !e.st.Editing.Peek() || e.st.tool.Peek() != toolSelect || e.typing.Peek() != nil {
		return nil
	}
	cam := e.camera()
	only := doc.Get(ids[0])
	if len(ids) == 1 && only != nil {
		if only.Linear() {
			return pathGrips(only.Path(), cam)
		}
		if only.Angle() != 0 {
			return nil
		}
	}
	span, ok := doc.SpanOf(ids)
	if !ok {
		return nil
	}
	left, top := span.X*cam.zoom+cam.x-gripGap, span.Y*cam.zoom+cam.y-gripGap
	width, height := span.Width*cam.zoom+gripGap*2, span.Height*cam.zoom+gripGap*2
	var out []grip
	add := func(dirX, dirY int, cursor s.CursorShape) {
		out = append(out, grip{x: left + width*float64(dirX+1)/2, y: top + height*float64(dirY+1)/2, dirX: dirX, dirY: dirY, cursor: cursor})
	}
	add(-1, -1, s.CursorResizeNWSE)
	add(1, 1, s.CursorResizeNWSE)
	add(1, -1, s.CursorResizeNESW)
	add(-1, 1, s.CursorResizeNESW)
	if len(ids) > 1 || only.Kind == boardedit.Image {
		return out
	}
	if height > gripRoom || only.Kind == boardedit.Text {
		add(-1, 0, s.CursorResizeEW)
		add(1, 0, s.CursorResizeEW)
	}
	if width > gripRoom && only.Kind != boardedit.Text {
		add(0, -1, s.CursorResizeNS)
		add(0, 1, s.CursorResizeNS)
	}
	return out
}

func pathGrips(path []boardedit.Point, cam camera) []grip {
	if len(path) > gripDots {
		return nil
	}
	out := make([]grip, len(path))
	for i, p := range path {
		out[i] = grip{x: p[0]*cam.zoom + cam.x, y: p[1]*cam.zoom + cam.y, path: true, at: i, cursor: s.CursorPointer}
	}
	return out
}

func (e *editor) gripAt(x, y float32) (grip, bool) {
	for _, g := range e.grips() {
		if math.Abs(g.x-float64(x)) <= gripReach && math.Abs(g.y-float64(y)) <= gripReach {
			return g, true
		}
	}
	return grip{}, false
}

func (e *editor) beginGrip(g grip, doc *boardedit.Doc) {
	ids := e.ids()
	e.mode = shaping
	if g.path {
		e.beginPoint(ids[0], g.at, doc)
		return
	}
	from, _ := doc.SpanOf(ids)
	only := doc.Get(ids[0])
	sideways := only.Kind == boardedit.Text && len(ids) == 1 && g.dirY == 0
	locked := !sideways && (len(ids) > 1 || only.Kind == boardedit.Image || only.Kind == boardedit.Text)
	e.shape = func(at boardedit.Point, mods ui.Modifiers) {
		to := stretched(from, g, at[0]-e.from[0], at[1]-e.from[1], locked || mods&ui.Shift != 0 && g.dirX != 0 && g.dirY != 0)
		e.work = func(edit *boardedit.Edit) { edit.Resize(ids, from, to, sideways) }
	}
}

func stretched(from boardedit.Box, g grip, dx, dy float64, locked bool) boardedit.Box {
	least := func(size float64) float64 { return min(size, shapeMin) }
	width := max(from.Width+dx*float64(g.dirX), least(from.Width))
	height := max(from.Height+dy*float64(g.dirY), least(from.Height))
	if locked {
		k := max(width/max(from.Width, 1), height/max(from.Height, 1))
		width, height = from.Width*k, from.Height*k
	}
	to := boardedit.Box{X: from.X, Y: from.Y, Width: width, Height: height}
	if g.dirX < 0 {
		to.X = from.X + from.Width - width
	}
	if g.dirY < 0 {
		to.Y = from.Y + from.Height - height
	}
	return to
}

func (e *editor) beginPoint(id string, at int, doc *boardedit.Doc) {
	el := doc.Get(id)
	path := el.Path()
	inner := at > 0 && at < len(path)-1
	e.shape = func(to boardedit.Point, mods ui.Modifiers) {
		if inner {
			e.work = func(edit *boardedit.Edit) { edit.SetPoint(id, at, to) }
			return
		}
		if mods&ui.Shift != 0 {
			to = squared(path[max(at-1, min(at+1, 1))], to)
		}
		e.target = ""
		if el.Kind == boardedit.Arrow {
			e.target = doc.TargetAt(to, id)
		}
		target := e.target
		e.work = func(edit *boardedit.Edit) { edit.SetEnd(id, at > 0, to, target) }
	}
}

func squared(from, to boardedit.Point) boardedit.Point {
	const turn = math.Pi / 12
	dx, dy := to[0]-from[0], to[1]-from[1]
	angle, length := math.Round(math.Atan2(dy, dx)/turn)*turn, math.Hypot(dx, dy)
	return boardedit.Point{from[0] + length*math.Cos(angle), from[1] + length*math.Sin(angle)}
}

func (e *editor) beginShape(kind string) {
	e.mode = shaping
	fresh := boardedit.Fresh()
	e.created, _ = fresh["id"].(string)
	style := e.st.look.Peek().fields(kind)
	for name, value := range fresh {
		style[name] = value
	}
	if kind == boardedit.Arrow || kind == boardedit.Line {
		source := ""
		if doc := e.doc(); doc != nil && kind == boardedit.Arrow {
			source = doc.TargetAt(e.from, "")
		}
		e.shape = func(at boardedit.Point, mods ui.Modifiers) {
			if mods&ui.Shift != 0 {
				at = squared(e.from, at)
			}
			e.target = ""
			if doc := e.doc(); doc != nil && kind == boardedit.Arrow {
				e.target = doc.TargetAt(at, "")
			}
			from, target := source, e.target
			if target == from {
				target = ""
			}
			e.work = func(edit *boardedit.Edit) { edit.AddLine(kind, e.from, at, from, target, style) }
		}
		return
	}
	e.shape = func(at boardedit.Point, mods ui.Modifiers) {
		if mods&ui.Shift != 0 {
			side := max(math.Abs(at[0]-e.from[0]), math.Abs(at[1]-e.from[1]))
			at = boardedit.Point{e.from[0] + math.Copysign(side, at[0]-e.from[0]), e.from[1] + math.Copysign(side, at[1]-e.from[1])}
		}
		box := between(e.from, at)
		e.work = func(edit *boardedit.Edit) { edit.AddShape(kind, box, style) }
	}
}

func (e *editor) finishShape(still bool) {
	created, tool := e.created, e.st.tool.Peek()
	if created == "" {
		e.land(e.work)
		return
	}
	reach := math.Hypot(float64(e.last.X-e.press.X), float64(e.last.Y-e.press.Y))
	if still || reach < shapeMin {
		if tool == boardedit.Arrow || tool == boardedit.Line || tool == boardedit.Frame {
			e.abort()
			return
		}
		e.from = boardedit.Point{e.from[0] - shapeWidth/2, e.from[1] - shapeHeight/2}
		e.shape(boardedit.Point{e.from[0] + shapeWidth, e.from[1] + shapeHeight}, 0)
	}
	work := e.work
	e.land(func(edit *boardedit.Edit) {
		work(edit)
		edit.Settle([]string{created})
	})
	e.choose([]string{created})
	e.st.tool.Set(toolSelect)
}

func (e *editor) beginInk(ev ui.PointerEvent) {
	e.mode = inking
	style := e.st.look.Peek().fields(boardedit.Freedraw)
	for name, value := range boardedit.Fresh() {
		style[name] = value
	}
	e.ink, e.weights = []boardedit.Point{e.from}, []float64{float64(ev.Pressure)}
	simulate := ev.Pointer != ui.PointerPen
	e.shape = func(at boardedit.Point, _ ui.Modifiers) { e.ink = append(e.ink, at) }
	e.work = func(edit *boardedit.Edit) {
		weights := e.weights
		if simulate {
			weights = nil
		}
		edit.AddStroke(e.ink, weights, simulate, style)
	}
	e.preview()
}

func (e *editor) hover(ev ui.PointerEvent) {
	shape := s.CursorDefault
	if e.st.Editing.Peek() {
		switch tool := e.st.tool.Peek(); tool {
		case toolSelect:
			if g, ok := e.gripAt(ev.X, ev.Y); ok {
				shape = g.cursor
			} else if e.hit(e.world(ev.X, ev.Y)) != "" {
				shape = s.CursorMove
			}
		case boardedit.Text:
			shape = s.CursorText
		default:
			shape = s.CursorCrosshair
		}
	}
	e.cursor.Set(shape)
}
