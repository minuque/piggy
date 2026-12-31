package boardpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	outlinesMax  = 60
	outlineWidth = 1.5
	areaAlpha    = 0.08
)

func (e *editor) paint(p *ui.Painter, r ui.Rect, look *ui.Theme) {
	board := e.st.Drawing.Peek()
	if board == nil {
		return
	}
	cam := e.st.cameraFor(e.st.camera.Peek(), board, ui.Size{Width: r.W, Height: r.H}).snapped(float64(p.Scale()))
	board.Paper(p, r, look.Dark)
	e.base.paint(p, r, e.under(board), cam, look.Dark)
	if e.landing && !e.base.missing {
		e.landed()
	}
	if e.lifted != nil {
		shifted := camera{cam.zoom, cam.x + e.dx*cam.zoom, cam.y + e.dy*cam.zoom}.snapped(float64(p.Scale()))
		e.lift.paint(p, r, e.lifted, shifted, look.Dark)
		if e.lift.missing && e.lifted.Len() <= vectorMax {
			drawVector(p, r, e.lifted, shifted, look.Dark)
		}
	}
	if e.overlay != nil {
		drawVector(p, r, e.overlay, cam, look.Dark)
	}
	e.paintMarks(p, r, cam, look)
}

func drawVector(p *ui.Painter, r ui.Rect, board *boarddraw.Board, cam camera, dark bool) {
	zoom := float32(cam.zoom)
	view := boarddraw.Box{X: -cam.x / cam.zoom, Y: -cam.y / cam.zoom, Width: float64(r.W) / cam.zoom, Height: float64(r.H) / cam.zoom}
	p.Transform(ui.Scaling(zoom, zoom).Then(ui.Translation(r.X+float32(cam.x), r.Y+float32(cam.y))), func() { board.Draw(p, dark, view) })
}

func onScreen(r ui.Rect, box boardedit.Box, cam camera, gap float64) ui.Rect {
	return ui.Rect{
		X: r.X + float32(box.X*cam.zoom+cam.x-gap),
		Y: r.Y + float32(box.Y*cam.zoom+cam.y-gap),
		W: float32(box.Width*cam.zoom + gap*2),
		H: float32(box.Height*cam.zoom + gap*2),
	}
}

func (e *editor) paintMarks(p *ui.Painter, r ui.Rect, cam camera, look *ui.Theme) {
	doc := e.doc()
	if doc == nil {
		return
	}
	accent := look.Accent
	if e.mode == marking && e.area != (boardedit.Box{X: e.from[0], Y: e.from[1]}) {
		area := onScreen(r, e.area, cam, 0)
		p.Fill(area, accent.Alpha(areaAlpha), 0)
		p.Border(area, accent, 1, 0)
	}
	if e.mode == shaping && e.target != "" {
		if box, ok := doc.SpanOf([]string{e.target}); ok {
			p.Border(onScreen(r, box, cam, pickGap), accent, outlineWidth*2, theme.RadiusXS)
		}
	}
	if e.mode == shaping || e.typing.Peek() != nil {
		return
	}
	ids := e.ids()
	if e.mode == moving {
		cam.x, cam.y = cam.x+e.dx*cam.zoom, cam.y+e.dy*cam.zoom
	}
	grips := e.grips()
	width := float32(outlineWidth)
	if len(ids) > 1 {
		width = 1
	}
	if len(ids) <= outlinesMax {
		for _, id := range ids {
			if el := doc.Get(id); el == nil || el.Linear() && len(grips) > 0 && len(ids) == 1 {
				continue
			}
			if box, ok := doc.SpanOf([]string{id}); ok {
				p.Border(onScreen(r, box, cam, pickGap), accent, width, theme.RadiusXS)
			}
		}
	}
	if len(ids) > 1 && len(grips) > 0 {
		if box, ok := doc.SpanOf(ids); ok {
			p.StrokeDashed(onScreen(r, box, cam, gripGap), accent, 0, 1)
		}
	}
	if e.mode == moving {
		return
	}
	for _, g := range grips {
		dot := ui.Rect{X: r.X + float32(g.x-gripSide/2), Y: r.Y + float32(g.y-gripSide/2), W: gripSide, H: gripSide}
		radius := float32(theme.RadiusXS)
		if g.path {
			radius = gripSide / 2
		}
		p.Fill(dot, look.Background, radius)
		p.Border(dot, accent, outlineWidth, radius)
	}
}
