package boardpanel

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	zoomMin     = 0.05
	zoomMax     = 8.0
	zoomStep    = 1.15
	fitFactor   = 0.8
	wheelZoom   = 1.0016
	wheelMax    = 240.0
	clickReach  = 4.0
	hitSlack    = 6.0
	pickGap     = 4.0
	liftWorkers = 4
)

type camera struct{ zoom, x, y float64 }

func fit(bounds boarddraw.Box, size ui.Size) camera {
	w, h := float64(size.Width), float64(size.Height)
	if w <= 0 || h <= 0 {
		return camera{zoom: 1}
	}
	zoom := min(max(fitFactor*min(w/max(bounds.Width, 1), h/max(bounds.Height, 1)), zoomMin), 1)
	return camera{
		zoom: zoom,
		x:    w/2 - (bounds.X+bounds.Width/2)*zoom,
		y:    h/2 - (bounds.Y+bounds.Height/2)*zoom,
	}
}

func (c camera) zoomed(factor, x, y float64) camera {
	zoom := min(max(c.zoom*factor, zoomMin), zoomMax)
	k := zoom / c.zoom
	return camera{zoom: zoom, x: x - (x-c.x)*k, y: y - (y-c.y)*k}
}

func (c camera) moved(dx, dy float64) camera { return camera{c.zoom, c.x + dx, c.y + dy} }

func (c camera) snapped(scale float64) camera {
	return camera{c.zoom, math.Round(c.x*scale) / scale, math.Round(c.y*scale) / scale}
}

func (st *State) cameraFor(cam camera, board *boarddraw.Board, size ui.Size) camera {
	if cam.zoom == 0 && board != nil {
		return fit(board.Bounds(), size)
	}
	return cam
}

func (st *State) pick(x, y float64, cam camera, extend bool) {
	board := st.Drawing.Peek()
	if board == nil {
		return
	}
	sessionID := st.Session.Peek()
	id := board.At((x-cam.x)/cam.zoom, (y-cam.y)/cam.zoom, hitSlack/cam.zoom)
	ids := st.selectedIDs(sessionID)
	at := slices.Index(ids, id)
	switch {
	case id == "" && extend:
		return
	case id == "":
		ids = []string{}
	case !extend:
		ids = []string{id}
	case at >= 0:
		ids = slices.Delete(ids, at, at+1)
	default:
		ids = append(ids, id)
	}
	st.setSelection(sessionID, ids)
}

func viewDrawing(st *State) {
	c := ui.Current()
	stage := ui.Box().Key("board-canvas").Role(ui.RoleImage).Label(locales.BoardTitle())
	size := stage.Size()
	repaint := func() { stage.Repaint() }
	e := &editor{
		st: st, stage: stage, size: size.Peek,
		base: newTileCache(c, repaint), lift: newTileCache(c, repaint),
		cursor: ui.NewSignal(s.CursorDefault), typing: ui.NewSignal[*boardedit.Spot](nil), written: ui.NewSignal(""),
	}
	e.lift.bare, e.lift.workers = true, liftWorkers
	st.settle = func() {
		e.finishText()
		if e.mode != resting {
			e.abort()
		}
	}
	ui.OnCleanup(func() { st.settle = nil })

	stage.Focusable().Style(
		s.Position(s.Absolute),
		s.Left(0),
		s.Right(0),
		s.Top(0),
		s.Bottom(0),
		s.Overflow(s.Clip),
		s.Cursor(e.cursor.Get),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		e.paint(p, r, c.Theme())
	}).OnScroll(func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		if ev.Mods&(ui.Ctrl|ui.Super) != 0 {
			step := min(max(float64(-dy), -wheelMax), wheelMax)
			st.camera.Set(e.camera().zoomed(math.Pow(wheelZoom, step), float64(ev.X), float64(ev.Y)))
			return true
		}
		if ev.Mods&ui.Shift != 0 && dx == 0 {
			dx, dy = dy, 0
		}
		st.camera.Set(e.camera().moved(float64(-dx), float64(-dy)))
		return true
	}).OnPinch(func(ev ui.Pinch) {
		st.camera.Set(e.camera().zoomed(float64(ev.Scale), float64(ev.X), float64(ev.Y)))
	}).OnPointer(e.pointer).OnKey(e.key)
	e.viewText()

	type scene struct {
		board   *boarddraw.Board
		camera  camera
		picked  *selection
		tool    string
		editing bool
		dark    bool
	}
	ui.Watch(func() scene {
		return scene{st.Drawing.Get(), st.camera.Get(), st.picked.Get(), st.tool.Get(), st.Editing.Get(), c.Theme().Dark}
	}, func(_, _ scene) { repaint() })
	ui.Watch(st.Editing.Get, func(on, _ bool) {
		if on {
			stage.Focus()
		}
	})
	ui.Show(st.Editing.Get, func() { viewTools(st) })
	viewStyles(st)

	step := func(factor float64) func() {
		return func() {
			shown := size.Peek()
			st.camera.Set(e.camera().zoomed(factor, float64(shown.Width)/2, float64(shown.Height)/2))
		}
	}
	ui.Row().Key("board-zoom").Style(
		s.Position(s.Absolute),
		s.Right(theme.Space3),
		s.Bottom(theme.Space3),
		kit.FloatingBar(),
	).Children(func() {
		theme.IconButton("minus", locales.ZoomOut()).Key("board-zoom-out").OnClick(step(1 / zoomStep))
		ui.ButtonBase().Key("board-zoom-reset").Label(locales.ZoomReset()).Tooltip(locales.ZoomReset()).Style(
			s.Padding(theme.SpaceHalf, theme.Space1),
			s.MinWidth(theme.ControlXL),
			s.Justify(s.Center),
			s.Radius(theme.RadiusSM),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() { st.camera.Set(camera{}) }).Children(func() {
			ui.Text(func() string {
				cam := st.cameraFor(st.camera.Get(), st.Drawing.Get(), size.Get())
				return fmt.Sprintf("%.0f%%", cam.zoom*100)
			}).Style(theme.Text(theme.TextMD), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
		})
		theme.IconButton("plus", locales.ZoomIn()).Key("board-zoom-in").OnClick(step(zoomStep))
	})
}
