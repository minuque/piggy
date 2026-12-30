package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
)

const (
	FigureSM = 160
	FigureMD = 180

	figureStroke = 0.9
	figureEdge   = 0.46
	figureMid    = 0.31
	figureLow    = 0.14
	figureFade   = 0.7
)

type FigureSpec struct {
	Name   hairline.Name
	Width  float32
	Danger bool
	Plate  func() s.Color
}

type figurePointer struct {
	x, y   float64
	moved  bool
	inside bool
	left   bool
}

func Figure(spec FigureSpec) ui.Element {
	fig := hairline.New(spec.Name)
	scale := spec.Width / hairline.Width
	var pointer figurePointer
	el := ui.Box().Role(ui.RoleNone).Style(
		s.Width(spec.Width),
		s.Height(scale*hairline.Height),
		s.NoShrink(true),
	)
	el.OnPointerMove(func(x, y float32) {
		pointer.x, pointer.y = float64(x/scale), float64(y/scale)
		pointer.moved, pointer.inside, pointer.left = true, true, false
		el.Repaint()
	})
	el.OnHover(func(in bool) {
		if in || !pointer.inside {
			return
		}
		pointer.inside, pointer.moved, pointer.left = false, false, true
		el.Repaint()
	})
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		now := float64(p.Now().UnixMicro()) / 1000
		if pointer.moved {
			fig.Move(pointer.x, pointer.y, now)
		}
		if pointer.left {
			fig.Leave(now)
		}
		pointer.moved, pointer.left = false, false
		if fig.Advance(now, p.ReduceMotion()) {
			p.RepaintNext()
		}
		newFigureInk(p, spec).draw(p, fig, r, scale)
	})
}

type figureInk struct{ plate, lit, edge, mid, low s.Color }

func newFigureInk(p *ui.Painter, spec FigureSpec) figureInk {
	th := p.Theme()
	plate := th.Resolve(s.Palette.Background)
	if spec.Plate != nil {
		plate = th.Resolve(spec.Plate())
	}
	text := th.Resolve(s.Palette.Text)
	lit := text
	if spec.Danger {
		lit = th.Resolve(s.Palette.Danger)
	}
	return figureInk{
		plate: plate,
		lit:   lit,
		edge:  plate.Mix(text, figureEdge),
		mid:   plate.Mix(text, figureMid),
		low:   plate.Mix(text, figureLow),
	}
}

func (ink figureInk) stroke(class hairline.Class) s.Color {
	switch {
	case class&hairline.Lit != 0:
		return ink.lit
	case class&hairline.Low != 0:
		return ink.low
	case class&hairline.Edge != 0:
		return ink.edge
	}
	return ink.mid
}

func (ink figureInk) dot(class hairline.Class) s.Color {
	switch {
	case class&hairline.Low != 0:
		return ink.low
	case class&hairline.Edge != 0:
		return ink.edge
	}
	return ink.lit
}

func (ink figureInk) draw(p *ui.Painter, fig *hairline.Figure, r ui.Rect, scale float32) {
	fig.Root.Walk(func(n *hairline.Node) {
		path := figurePath(n, r, scale)
		if path == nil {
			return
		}
		alpha := float32(n.Opacity)
		if n.Class&hairline.Dot != 0 {
			p.FillPath(path, ink.dot(n.Class).Alpha(alpha))
			return
		}
		if n.Class&hairline.Hollow == 0 {
			p.FillPath(path, ink.plate.Alpha(alpha))
		}
		if n.Class&hairline.Bare != 0 {
			return
		}
		path.Cap(ui.RoundCap).Join(ui.RoundJoin)
		col := ink.stroke(n.Class).Alpha(alpha)
		if n.Class&hairline.Faded != 0 {
			p.StrokePathGradient(path, figureStroke, ui.LinearGradient{
				Angle: 180,
				From:  col.Alpha(figureFade),
				To:    col.Alpha(0),
			})
			return
		}
		if n.Class&hairline.Dashed != 0 {
			path.Dash(0, 1, 3)
		}
		p.StrokePath(path, figureStroke, col)
	})
}

func figurePath(n *hairline.Node, r ui.Rect, scale float32) *ui.Path {
	at := func(pt hairline.Vec2) (x, y float32) {
		return r.X + float32(pt[0])*scale, r.Y + float32(pt[1])*scale
	}
	if n.RX > 0 {
		const steps = 24
		path := &ui.Path{}
		for i := range steps {
			x, y := at(n.EllipsePoint(float64(i) / steps))
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		return path.Close()
	}
	if len(n.Path) == 0 {
		return nil
	}
	path := &ui.Path{}
	for _, sub := range n.Path {
		for i, pt := range sub.Points {
			x, y := at(pt)
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		if sub.Closed {
			path.Close()
		}
	}
	return path
}
