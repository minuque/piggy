package theme

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ProgressIconButton(iconFn, labelFn func() string, progressFn func() float64) ui.Element {
	b := ui.Button("").Label(labelFn).Tooltip(labelFn).Style(s.Padding(iconButtonPad))
	accent := func() s.Color { return s.Palette.Accent }
	return b.Children(func() {
		ui.Show(func() bool { return progressFn() >= 0 }, func() {
			progressRing(18, progressFn)
		}, func() {
			glyphDynamic(iconFn, 18, accent, accent, &b)
		})
	})
}

func progressRing(size float32, progressFn func() float64) ui.Element {
	el := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center)).Role(ui.RoleProgress)
	var progress float64
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		const k = 0.5522847498
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := min(r.W, r.H)/2 - 1
		var ring ui.Path
		ring.MoveTo(cx, cy-rad)
		ring.CubeTo(cx+rad*k, cy-rad, cx+rad, cy-rad*k, cx+rad, cy)
		ring.CubeTo(cx+rad, cy+rad*k, cx+rad*k, cy+rad, cx, cy+rad)
		ring.CubeTo(cx-rad*k, cy+rad, cx-rad, cy+rad*k, cx-rad, cy)
		ring.CubeTo(cx-rad, cy-rad*k, cx-rad*k, cy-rad, cx, cy-rad)
		p.StrokePath(&ring, 2, s.Palette.Border)
		p.StrokePath(ring.Trim(0, float32(progress)), 2, s.Palette.Accent)
	})
	ui.Effect(func() {
		progress = max(0, min(1, progressFn()))
		el.Repaint()
	})
	el.Children(func() {
		ui.Text(func() string {
			return strconv.Itoa(int(max(0, min(1, progressFn())) * 100))
		}).Style(s.FontSize(8), s.FontWeight(600), s.TextColor(s.Palette.Accent))
	})
	return el
}
