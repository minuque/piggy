package transcript

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const annotateMaxExportSide = 2560

type annotateKind int

const (
	annotateOpStroke annotateKind = iota
	annotateOpArrow
	annotateOpText
)

type annotatePoint struct {
	X float32
	Y float32
}

type annotateOp struct {
	kind   annotateKind
	color  style.Color
	width  float32
	points []annotatePoint
	start  annotatePoint
	end    annotatePoint
	text   string
	at     annotatePoint
	size   float32
}

func annotateTextStrokeColor(c style.Color) style.Color {
	lum := 0.299*float32(c.R) + 0.587*float32(c.G) + 0.114*float32(c.B)
	if lum > 165 {
		return theme.Black
	}
	return theme.White
}

func arrowWings(start, end annotatePoint, width float32) (annotatePoint, annotatePoint, bool) {
	dx := float64(end.X - start.X)
	dy := float64(end.Y - start.Y)
	dist := math.Hypot(dx, dy)
	minLen := max(float64(width)*0.75, 1)
	if dist < minLen {
		return annotatePoint{}, annotatePoint{}, false
	}
	headLen := min(dist*0.8, max(float64(width)*4.2, 8))
	angle := math.Atan2(dy, dx)
	spread := math.Pi / 7.0
	left := annotatePoint{
		X: end.X - float32(headLen*math.Cos(angle-spread)),
		Y: end.Y - float32(headLen*math.Sin(angle-spread)),
	}
	right := annotatePoint{
		X: end.X - float32(headLen*math.Cos(angle+spread)),
		Y: end.Y - float32(headLen*math.Sin(angle+spread)),
	}
	return left, right, true
}

func buildStrokePath(pts []annotatePoint, ox, oy, sx, sy float32) *ui.Path {
	if len(pts) == 0 {
		return nil
	}
	path := new(ui.Path)
	path.Cap(ui.RoundCap).Join(ui.RoundJoin)
	x0, y0 := ox+pts[0].X*sx, oy+pts[0].Y*sy
	if len(pts) == 1 {
		path.MoveTo(x0, y0).LineTo(x0+0.05, y0)
		return path
	}
	path.MoveTo(x0, y0)
	if len(pts) == 2 {
		path.LineTo(ox+pts[1].X*sx, oy+pts[1].Y*sy)
		return path
	}
	for i := 1; i < len(pts)-1; i++ {
		cx := ox + pts[i].X*sx
		cy := oy + pts[i].Y*sy
		mx := ox + (pts[i].X+pts[i+1].X)*0.5*sx
		my := oy + (pts[i].Y+pts[i+1].Y)*0.5*sy
		path.QuadTo(cx, cy, mx, my)
	}
	last := pts[len(pts)-1]
	path.LineTo(ox+last.X*sx, oy+last.Y*sy)
	return path
}

func buildArrowPath(start, end annotatePoint, width, ox, oy, sx, sy float32) *ui.Path {
	left, right, ok := arrowWings(start, end, width)
	if !ok {
		return nil
	}
	path := new(ui.Path)
	path.Cap(ui.RoundCap).Join(ui.RoundJoin)
	ex, ey := ox+end.X*sx, oy+end.Y*sy
	path.MoveTo(ox+start.X*sx, oy+start.Y*sy).LineTo(ex, ey)
	path.MoveTo(ox+left.X*sx, oy+left.Y*sy).LineTo(ex, ey).LineTo(ox+right.X*sx, oy+right.Y*sy)
	return path
}

func drawAnnotateOp(p *ui.Painter, r ui.Rect, op annotateOp, sx, sy float32) {
	w := max(float32(1), op.width*sx)
	switch op.kind {
	case annotateOpStroke:
		if path := buildStrokePath(op.points, r.X, r.Y, sx, sy); path != nil {
			p.StrokePath(path, w, op.color)
		}
	case annotateOpArrow:
		if path := buildArrowPath(op.start, op.end, op.width, r.X, r.Y, sx, sy); path != nil {
			p.StrokePath(path, w, op.color)
		}
	}
}

func viewAnnotateTextOp(op annotateOp, sx, sy float32) {
	if op.text == "" {
		return
	}
	size := max(float32(1), op.size*sx)
	strokeW := max(float32(1), size*0.18)
	strokeCol := annotateTextStrokeColor(op.color)
	ui.Text(op.text).Style(
		style.Position(style.Absolute),
		style.Left(op.at.X*sx),
		style.Top(op.at.Y*sy),
		style.FontSize(size),
		style.FontWeight(theme.WeightSemibold),
		style.LineHeight(theme.LineTight),
		style.TextColor(op.color),
		ui.TextStroke(strokeW, strokeCol),
	)
}

func clampExportSize(natW, natH int) (int, int) {
	if natW <= 0 || natH <= 0 {
		return 0, 0
	}
	long := max(natW, natH)
	if long <= annotateMaxExportSide {
		return natW, natH
	}
	scale := float64(annotateMaxExportSide) / float64(long)
	w := max(1, int(math.Round(float64(natW)*scale)))
	h := max(1, int(math.Round(float64(natH)*scale)))
	return w, h
}

func renderAnnotatedImage(src ui.ImageSource, natW, natH float32, ops []annotateOp) *image.RGBA {
	outW, outH := clampExportSize(int(math.Round(float64(natW))), int(math.Round(float64(natH))))
	if outW <= 0 || outH <= 0 {
		return nil
	}
	scaleX := float32(outW) / natW
	scaleY := float32(outH) / natH
	wLen := style.Px(float32(outW))
	hLen := style.Px(float32(outH))
	return ui.Render(func() {
		ui.Box().Style(
			style.Width(wLen),
			style.Height(hLen),
			style.Overflow(style.Clip),
		).Children(func() {
			if src != nil {
				ui.Image(func() ui.ImageSource { return src }).Fit(ui.FillBox).Style(
					style.Position(style.Absolute),
					style.Left(0),
					style.Top(0),
					style.Width(wLen),
					style.Height(hLen),
				)
			}
			for _, op := range ops {
				cur := op
				switch cur.kind {
				case annotateOpStroke, annotateOpArrow:
					ui.Box().Style(
						style.Position(style.Absolute),
						style.Left(0),
						style.Top(0),
						style.Width(wLen),
						style.Height(hLen),
					).Draw(func(p *ui.Painter, r ui.Rect) {
						drawAnnotateOp(p, r, cur, scaleX, scaleY)
					})
				case annotateOpText:
					viewAnnotateTextOp(cur, scaleX, scaleY)
				}
			}
		})
	}, outW, outH, 1)
}

func flattenOnWhite(rgba *image.RGBA) *image.RGBA {
	bounds := rgba.Bounds()
	flat := image.NewRGBA(bounds)
	draw.Draw(flat, bounds, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, bounds, rgba, bounds.Min, draw.Over)
	return flat
}

func encodeAnnotatedImage(rgba *image.RGBA, maxBytes int) (string, []byte, error) {
	if rgba == nil {
		return "", nil, session.ErrAttachmentEmpty
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, rgba); err == nil && pngBuf.Len() <= maxBytes {
		return "image/png", pngBuf.Bytes(), nil
	}
	flat := flattenOnWhite(rgba)
	for _, quality := range []int{90, 80} {
		var jpgBuf bytes.Buffer
		if err := jpeg.Encode(&jpgBuf, flat, &jpeg.Options{Quality: quality}); err == nil && jpgBuf.Len() <= maxBytes {
			return "image/jpeg", jpgBuf.Bytes(), nil
		}
	}
	return "", nil, session.ErrAttachmentTooLarge
}
