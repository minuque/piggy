package theme

import "github.com/egoist/mygo/ui"

const (
	PreviewHeight       = 80
	PreviewRadius       = RadiusMD
	PreviewOutline      = 2
	PreviewOutlineGap   = 1
	PreviewMinCellWidth = 176
)

func DrawSchemePreview(p *ui.Painter, r ui.Rect, sc Scheme) {
	p.Fill(r, sc.Border, PreviewRadius)
	inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
	p.Fill(inner, sc.Frame, PreviewRadius-1)

	side := inner.W * 0.28
	for i, w := range []float32{0.72, 0.56, 0.64, 0.44} {
		p.Fill(ui.Rect{X: inner.X + 6, Y: inner.Y + 10 + float32(i)*9, W: (side - 10) * w, H: 3}, sc.TextMuted.Alpha(0.6), 1.5)
	}

	card := ui.Rect{X: inner.X + side, Y: inner.Y + 6, W: inner.W - side - 6, H: inner.H - 12}
	p.Fill(card, sc.Border, RadiusSM)
	p.Fill(ui.Rect{X: card.X + 1, Y: card.Y + 1, W: card.W - 2, H: card.H - 2}, sc.Background, RadiusSM-1)

	left, width := card.X+8, card.W-16
	p.Fill(ui.Rect{X: left, Y: card.Y + 9, W: width * 0.56, H: 4}, sc.Text, 2)
	p.Fill(ui.Rect{X: left, Y: card.Y + 19, W: width * 0.88, H: 3}, sc.TextMuted, 1.5)
	p.Fill(ui.Rect{X: left, Y: card.Y + 27, W: width * 0.7, H: 3}, sc.TextMuted, 1.5)
	p.Fill(ui.Rect{X: left, Y: card.Y + 35, W: width * 0.34, H: 3}, sc.AccentInk, 1.5)

	composer := ui.Rect{X: left, Y: card.Y + card.H - 22, W: width, H: 16}
	p.Fill(composer, sc.Border, RadiusXS)
	p.Fill(ui.Rect{X: composer.X + 1, Y: composer.Y + 1, W: composer.W - 2, H: composer.H - 2}, sc.Popup, RadiusXS-1)
	p.Fill(ui.Rect{X: composer.X + composer.W - 19, Y: composer.Y + 4, W: 15, H: 8}, sc.Accent, Radius2XS)
}
