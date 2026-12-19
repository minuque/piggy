package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type WireframeKind int

const (
	WireframeChat WireframeKind = iota
	WireframeFiles
	WireframeBrowser
	WireframeNoResults
	WireframeLocked
)

func EmptyWireframe(kind WireframeKind) ui.Element {
	w, h := float32(120), float32(90)
	if kind == WireframeNoResults {
		w, h = 80, 60
	}
	return ui.Box().Role(ui.RoleNone).Style(
		style.Width(w),
		style.Height(h),
		style.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		th := p.Theme()
		surface := th.Resolve(SurfaceCard)
		if th.Dark {
			surface = th.Resolve(style.Palette.Surface)
		}
		line := th.Resolve(style.Palette.Border)
		muted := th.Resolve(style.Palette.TextMuted)
		accent := th.Resolve(EmptyAccent)

		slotCol := surface.Mix(muted, 0.14)
		barCol := surface.Mix(muted, 0.28)
		titleCol := surface.Mix(muted, 0.52)
		if th.Dark {
			slotCol = surface.Mix(muted, 0.18)
			barCol = surface.Mix(muted, 0.34)
			titleCol = surface.Mix(muted, 0.58)
		}

		drawCard := func(x, y, cw, ch, rad float32) {
			rc := ui.Rect{X: r.X + x, Y: r.Y + y, W: cw, H: ch}
			if !th.Dark {
				p.Shadow(rc, rad, 0, 2, 3, 0, style.RGBA(0, 0, 0, 0.06))
			}
			p.Fill(rc, surface, rad)
			p.Border(rc, line, 1, rad)
		}
		fillBar := func(x, y, bw, bh float32, col style.Color) {
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: bw, H: bh}, col, bh/2)
		}
		fillSlot := func(x, y, sw, sh, rad float32) {
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: sw, H: sh}, slotCol, rad)
		}
		drawActionDot := func(cx, cy, rad float32) {
			dot := ui.Rect{X: r.X + cx - rad, Y: r.Y + cy - rad, W: rad * 2, H: rad * 2}
			p.Fill(dot, accent, rad)
			white := style.Hex("#FFFFFF")
			arm := rad * 0.44
			plus := (&ui.Path{}).
				MoveTo(r.X+cx-arm, r.Y+cy).LineTo(r.X+cx+arm, r.Y+cy).
				MoveTo(r.X+cx, r.Y+cy-arm).LineTo(r.X+cx, r.Y+cy+arm).
				Cap(ui.RoundCap)
			p.StrokePath(plus, 1.5, white)
		}

		switch kind {
		case WireframeChat:
			drawCard(16, 14, 62, 22, 10)
			fillBar(24, 21, 30, 5, titleCol)
			fillBar(24, 29, 44, 4, barCol)

			drawCard(34, 42, 70, 34, 10)
			fillBar(42, 50, 38, 5, titleCol)
			fillBar(42, 59, 52, 4, barCol)
			fillBar(42, 66, 32, 4, barCol)

			drawActionDot(98, 70, 9)

		case WireframeFiles:
			drawCard(14, 14, 92, 62, 10)
			fillBar(23, 22, 26, 5, titleCol)
			fillSlot(54, 22, 18, 5, 2.5)
			p.Line(r.X+15, r.Y+33, r.X+105, r.Y+33, 1, line)
			for i, bw := range []float32{46, 62, 38, 54} {
				y := float32(40 + i*8)
				fillSlot(23, y, 8, 4, 2)
				fillBar(36, y, bw, 4, barCol)
			}

		case WireframeBrowser:
			drawCard(14, 14, 92, 62, 10)
			fillSlot(22, 21, 5, 5, 2.5)
			fillSlot(30, 21, 5, 5, 2.5)
			fillSlot(40, 21, 56, 5, 2.5)
			p.Line(r.X+15, r.Y+31, r.X+105, r.Y+31, 1, line)
			fillBar(24, 39, 36, 5, titleCol)
			fillBar(24, 48, 62, 4, barCol)
			fillSlot(24, 57, 46, 11, 5)
			drawActionDot(98, 69, 9)

		case WireframeNoResults:
			drawCard(14, 10, 52, 40, 9)
			fillBar(21, 17, 24, 4, titleCol)
			fillSlot(21, 26, 38, 6, 3)
			fillSlot(21, 36, 26, 6, 3)
			cx, cy := r.X+55, r.Y+38
			p.StrokePath((&ui.Path{}).Circle(cx, cy, 5), 1.5, muted)
			handle := (&ui.Path{}).MoveTo(cx+3.6, cy+3.6).LineTo(cx+7.5, cy+7.5).Cap(ui.RoundCap)
			p.StrokePath(handle, 1.5, muted)

		case WireframeLocked:
			drawCard(16, 14, 88, 62, 10)
			fillBar(25, 23, 34, 5, titleCol)
			fillSlot(25, 34, 70, 9, 4.5)
			fillSlot(25, 47, 70, 9, 4.5)
			fillSlot(25, 60, 48, 8, 4)

			badge := ui.Rect{X: r.X + 46, Y: r.Y + 31, W: 28, H: 28}
			p.Fill(badge, surface, 14)
			p.Border(badge, line, 1, 14)
			lockLayers := lookupDuotone("lock")
			lockBox := ui.Rect{X: r.X + 52, Y: r.Y + 37, W: 16, H: 16}
			lockMark := th.Resolve(EmptyNeutral)
			lockBody := surface.Mix(lockMark, 0.38)
			for _, layer := range lockLayers {
				if layer.body {
					p.Icon(layer.svg, lockBox, lockBody)
				} else {
					p.Icon(layer.svg, lockBox, lockMark)
				}
			}
		}
	})
}
