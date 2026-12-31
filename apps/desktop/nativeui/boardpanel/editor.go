package boardpanel

import (
	"maps"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
)

const (
	toolSelect  = "select"
	vectorMax   = 40
	shapeMin    = 8.0
	shapeWidth  = 160.0
	shapeHeight = 80.0
)

type gesture int

const (
	resting gesture = iota
	panning
	marking
	holding
	moving
	shaping
	inking
)

type editor struct {
	st      *State
	stage   ui.Element
	size    func() ui.Size
	base    *tileCache
	lift    *tileCache
	cursor  *ui.Signal[s.CursorShape]
	typing  *ui.Signal[*boardedit.Spot]
	written *ui.Signal[string]

	mode        gesture
	button      int
	extend      bool
	fresh       bool
	press, last ui.Point
	from        boardedit.Point
	area        boardedit.Box
	target      string

	hidden    map[string]bool
	still     *boarddraw.Board
	stillOf   *boarddraw.Board
	lifted    *boarddraw.Board
	overlay   *boarddraw.Board
	drawn     *boarddraw.Board
	near      *boardedit.Doc
	followers map[string]bool
	moved     map[string]bool
	dx, dy    float64
	landing   bool

	work    func(*boardedit.Edit)
	shape   func(at boardedit.Point, mods ui.Modifiers)
	created string
	ink     []boardedit.Point
	weights []float64
}

func (e *editor) camera() camera {
	return e.st.cameraFor(e.st.camera.Peek(), e.st.Drawing.Peek(), e.size())
}

func (e *editor) world(x, y float32) boardedit.Point {
	cam := e.camera()
	return boardedit.Point{(float64(x) - cam.x) / cam.zoom, (float64(y) - cam.y) / cam.zoom}
}

func (e *editor) pin() { e.st.camera.Set(e.camera()) }

func (e *editor) doc() *boardedit.Doc {
	if b := e.st.current(); b != nil {
		return b.doc()
	}
	return nil
}

func (e *editor) ids() []string { return e.st.selectedIDs(e.st.Session.Peek()) }

func (e *editor) choose(ids []string) { e.st.setSelection(e.st.Session.Peek(), ids) }

func (e *editor) hit(at boardedit.Point) string {
	board, doc := e.st.Drawing.Peek(), e.doc()
	if board == nil || doc == nil {
		return ""
	}
	slack := hitSlack / e.camera().zoom
	id := board.At(at[0], at[1], slack)
	el := doc.Get(id)
	if el == nil {
		return ""
	}
	if box := el.Box(); el.Kind == boardedit.Frame && at[0] > box.X+slack && at[0] < box.X+box.Width-slack && at[1] > box.Y+slack && at[1] < box.Y+box.Height-slack {
		return ""
	}
	return id
}

func (e *editor) pointer(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 1 {
			return
		}
		e.begin(ev)
	case ui.PointerMove:
		e.drag(ev)
	case ui.PointerRelease:
		e.end(ev)
	case ui.PointerCancel:
		e.abort()
	}
}

func (e *editor) begin(ev ui.PointerEvent) {
	e.finishText()
	e.abort()
	e.stage.Focus()
	e.press, e.last, e.button = ev.Window, ev.Window, ev.Button
	e.extend, e.fresh = ev.Mods&ui.Shift != 0, false
	e.from = e.world(ev.X, ev.Y)
	if ev.Button != 0 || !e.st.Editing.Peek() {
		e.mode = panning
		return
	}
	e.pin()
	doc := e.doc()
	if doc == nil {
		return
	}
	switch tool := e.st.tool.Peek(); tool {
	case toolSelect:
		e.beginSelect(ev, doc)
	case boardedit.Text:
		e.write(e.hit(e.from), e.from)
	case boardedit.Freedraw:
		e.beginInk(ev)
	default:
		e.beginShape(tool)
	}
}

func (e *editor) beginSelect(ev ui.PointerEvent, doc *boardedit.Doc) {
	if grip, ok := e.gripAt(ev.X, ev.Y); ok {
		e.beginGrip(grip, doc)
		return
	}
	id := e.hit(e.from)
	if ev.Clicks == 2 {
		e.write(id, e.from)
		return
	}
	if id == "" {
		e.mode, e.area = marking, boardedit.Box{X: e.from[0], Y: e.from[1]}
		return
	}
	group, ids := doc.Together(id), e.ids()
	if !slices.Contains(ids, group[0]) {
		e.fresh = true
		if !e.extend {
			ids = nil
		}
		e.choose(append(ids, group...))
	}
	e.target, e.mode = id, holding
}

func (e *editor) drag(ev ui.PointerEvent) {
	if e.mode == resting {
		e.hover(ev)
		return
	}
	if e.mode == panning || e.mode == holding || e.mode == marking && e.area.Width == 0 && e.area.Height == 0 {
		if e.last == e.press && math.Hypot(float64(ev.Window.X-e.press.X), float64(ev.Window.Y-e.press.Y)) <= clickReach {
			return
		}
	}
	at := e.world(ev.X, ev.Y)
	switch e.mode {
	case panning:
		e.cursor.Set(s.CursorGrabbing)
		e.st.camera.Set(e.camera().moved(float64(ev.Window.X-e.last.X), float64(ev.Window.Y-e.last.Y)))
	case marking:
		e.area = between(e.from, at)
	case holding:
		e.liftSelection()
		e.move(at, ev.Mods)
	case moving:
		e.move(at, ev.Mods)
	case shaping, inking:
		e.shape(at, ev.Mods)
		if e.mode == inking {
			e.weights = append(e.weights, float64(ev.Pressure))
		}
		e.preview()
	}
	e.last = ev.Window
	e.stage.Repaint()
}

func (e *editor) end(ev ui.PointerEvent) {
	mode := e.mode
	e.mode = resting
	still := e.last == e.press
	switch mode {
	case panning:
		if still && e.button == 0 {
			cam := e.camera()
			e.st.pick(float64(ev.X), float64(ev.Y), cam, e.extend)
		}
	case marking:
		e.mark(still)
	case holding:
		e.click()
	case moving:
		ids, dx, dy := e.ids(), e.dx, e.dy
		e.land(func(edit *boardedit.Edit) {
			edit.Move(ids, dx, dy)
			edit.Settle(ids)
		})
	case shaping:
		e.finishShape(still)
	case inking:
		e.land(e.work)
	}
	e.hover(ev)
	e.stage.Repaint()
}

func (e *editor) mark(still bool) {
	doc := e.doc()
	if doc == nil {
		return
	}
	ids := []string{}
	if e.extend {
		ids = e.ids()
	}
	if !still {
		for _, id := range doc.Within(e.area) {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	e.choose(ids)
}

func (e *editor) click() {
	doc := e.doc()
	if e.fresh || doc == nil {
		return
	}
	group := doc.Together(e.target)
	if e.extend {
		e.choose(slices.DeleteFunc(e.ids(), func(id string) bool { return slices.Contains(group, id) }))
		return
	}
	e.choose(group)
}

func (e *editor) abort() {
	e.mode, e.hidden, e.lifted, e.overlay, e.drawn = resting, nil, nil, nil, nil
	e.near, e.followers, e.moved, e.still, e.stillOf = nil, nil, nil, nil, nil
	e.work, e.shape, e.created, e.ink, e.weights = nil, nil, "", nil, nil
	e.dx, e.dy, e.landing = 0, 0, false
	e.stage.Repaint()
}

func (e *editor) hide(ids map[string]bool) {
	if e.hidden == nil {
		e.hidden = map[string]bool{}
	}
	before := len(e.hidden)
	maps.Copy(e.hidden, ids)
	if len(e.hidden) != before {
		e.stillOf = nil
	}
}

func (e *editor) under(board *boarddraw.Board) *boarddraw.Board {
	if len(e.hidden) == 0 {
		return board
	}
	if e.stillOf != board {
		e.stillOf, e.still = board, board.Part(func(id string) bool { return !e.hidden[id] }, false)
	}
	return e.still
}

func (e *editor) liftSelection() {
	doc, board := e.doc(), e.st.Drawing.Peek()
	if doc == nil || board == nil {
		return
	}
	e.mode = moving
	e.moved = doc.Carried(e.ids())
	e.near, e.followers = doc.Around(e.moved)
	e.hide(e.moved)
	e.hide(e.followers)
	e.lifted = board.Part(func(id string) bool { return e.moved[id] }, true)
	e.lift.forget()
}

func (e *editor) move(at boardedit.Point, mods ui.Modifiers) {
	e.dx, e.dy = at[0]-e.from[0], at[1]-e.from[1]
	if mods&ui.Shift != 0 {
		if math.Abs(e.dx) >= math.Abs(e.dy) {
			e.dy = 0
		} else {
			e.dx = 0
		}
	}
	if len(e.followers) > 0 {
		e.draw(e.near.Following(e.moved, e.dx, e.dy), e.followers)
	}
}

func (e *editor) draw(doc *boardedit.Doc, shown map[string]bool) {
	b := e.st.current()
	if b == nil {
		return
	}
	board, err := boarddraw.Compose(b.content(doc), fonts(), e.drawn)
	if err != nil {
		return
	}
	e.drawn = board
	e.overlay = board.Part(func(id string) bool { return shown[id] }, true)
}

func (e *editor) preview() {
	doc := e.doc()
	if doc == nil || e.work == nil {
		return
	}
	next := doc.Edit(e.work)
	touched := map[string]bool{}
	for _, id := range next.Changed(doc) {
		if el := next.Get(id); el == nil || !el.LooksLike(doc.Get(id)) {
			touched[id] = true
		}
	}
	e.hide(touched)
	if e.drawn == nil {
		e.drawn = e.st.Drawing.Peek()
	}
	e.draw(next, e.hidden)
}

func (e *editor) land(work func(*boardedit.Edit)) {
	e.landing = true
	e.hidden, e.still, e.stillOf = nil, nil, nil
	if work != nil {
		e.st.change(work)
	}
	e.work = nil
	e.stage.Repaint()
}

func (e *editor) landed() {
	e.landing, e.lifted, e.overlay, e.drawn = false, nil, nil, nil
	e.dx, e.dy = 0, 0
	e.lift.forget()
}

func between(a, b boardedit.Point) boardedit.Box {
	return boardedit.Box{X: min(a[0], b[0]), Y: min(a[1], b[1]), Width: math.Abs(a[0] - b[0]), Height: math.Abs(a[1] - b[1])}
}
