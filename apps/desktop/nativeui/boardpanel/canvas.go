package boardpanel

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	zoomMin    = 0.05
	zoomMax    = 8.0
	zoomStep   = 1.15
	fitFactor  = 0.8
	wheelZoom  = 1.0016
	wheelMax   = 240.0
	clickReach = 4.0
	hitSlack   = 6.0
	pickGap    = 4.0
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

func (c camera) region(size ui.Size) boarddraw.Box {
	return boarddraw.Box{X: -c.x / c.zoom, Y: -c.y / c.zoom, Width: float64(size.Width) / c.zoom, Height: float64(size.Height) / c.zoom}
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
	look := func() camera { return st.cameraFor(st.camera.Peek(), st.Drawing.Peek(), size.Peek()) }
	dragging := ui.NewSignal(false)
	var pressed, last ui.Point
	var button int
	var extend, panned bool

	stage.Style(
		s.Position(s.Absolute),
		s.Left(0),
		s.Right(0),
		s.Top(0),
		s.Bottom(0),
		s.Overflow(s.Clip),
		s.Cursor(func() s.CursorShape {
			if dragging.Get() {
				return s.CursorGrabbing
			}
			return s.CursorDefault
		}),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		board := st.Drawing.Peek()
		if board == nil {
			return
		}
		dark := c.Theme().Dark
		shown := ui.Size{Width: r.W, Height: r.H}
		cam := st.cameraFor(st.camera.Peek(), board, shown)
		board.Paper(p, r, dark)
		view := ui.Scaling(float32(cam.zoom), float32(cam.zoom)).Then(ui.Translation(r.X+float32(cam.x), r.Y+float32(cam.y)))
		p.Transform(view, func() { board.Draw(p, dark, cam.region(shown)) })
		for _, id := range st.selectedIDs(st.Session.Peek()) {
			if box, ok := board.ElementBox(id); ok {
				p.Border(ui.Rect{
					X: r.X + float32(box.X*cam.zoom+cam.x-pickGap),
					Y: r.Y + float32(box.Y*cam.zoom+cam.y-pickGap),
					W: float32(box.Width*cam.zoom + pickGap*2),
					H: float32(box.Height*cam.zoom + pickGap*2),
				}, c.Theme().Accent, 1.5, theme.RadiusXS)
			}
		}
	}).OnScroll(func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		if ev.Mods&(ui.Ctrl|ui.Super) != 0 {
			step := min(max(float64(-dy), -wheelMax), wheelMax)
			st.camera.Set(look().zoomed(math.Pow(wheelZoom, step), float64(ev.X), float64(ev.Y)))
			return true
		}
		if ev.Mods&ui.Shift != 0 && dx == 0 {
			dx, dy = dy, 0
		}
		st.camera.Set(look().moved(float64(-dx), float64(-dy)))
		return true
	}).OnPinch(func(ev ui.Pinch) {
		st.camera.Set(look().zoomed(float64(ev.Scale), float64(ev.X), float64(ev.Y)))
	}).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 1 {
				return
			}
			pressed, last, button = ev.Window, ev.Window, ev.Button
			extend, panned = ev.Mods&ui.Shift != 0, false
			dragging.Set(true)
		case ui.PointerMove:
			if !dragging.Peek() {
				return
			}
			if !panned && math.Hypot(float64(ev.Window.X-pressed.X), float64(ev.Window.Y-pressed.Y)) <= clickReach {
				return
			}
			panned = true
			st.camera.Set(look().moved(float64(ev.Window.X-last.X), float64(ev.Window.Y-last.Y)))
			last = ev.Window
		case ui.PointerRelease:
			if dragging.Peek() && !panned && button == 0 {
				st.pick(float64(ev.X), float64(ev.Y), look(), extend)
			}
			dragging.Set(false)
		case ui.PointerCancel:
			dragging.Set(false)
		}
	})

	type scene struct {
		board  *boarddraw.Board
		camera camera
		picked *selection
		dark   bool
	}
	ui.Watch(func() scene {
		return scene{st.Drawing.Get(), st.camera.Get(), st.picked.Get(), c.Theme().Dark}
	}, func(_, _ scene) { stage.Repaint() })

	step := func(factor float64) func() {
		return func() {
			shown := size.Peek()
			st.camera.Set(look().zoomed(factor, float64(shown.Width)/2, float64(shown.Height)/2))
		}
	}
	ui.Row().Key("board-zoom").Style(
		s.Position(s.Absolute),
		s.Right(theme.Space3),
		s.Bottom(theme.Space3),
		s.Align(s.Center),
		s.Gap(theme.SpaceHalf),
		s.Padding(theme.SpaceHalf),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		theme.SmallIconButton("minus", locales.ZoomOut()).Key("board-zoom-out").OnClick(step(1 / zoomStep))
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
			}).Style(theme.Text(theme.TextSM), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
		})
		theme.SmallIconButton("plus", locales.ZoomIn()).Key("board-zoom-in").OnClick(step(zoomStep))
	})
}
