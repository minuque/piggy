package transcript

import (
	"bytes"
	"errors"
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

const (
	annotateMaxExportSide  = 2560
	annotateFastJPEGPixels = 1_000_000
)

var errEncodeLimitExceeded = errors.New("encoded image exceeds size limit")

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	if w.limit > 0 && w.buf.Len()+len(p) > w.limit {
		return 0, errEncodeLimitExceeded
	}
	return w.buf.Write(p)
}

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

func drawAnnotateTextOp(p *ui.Painter, op annotateOp, sx, sy float32) {
	if op.text == "" {
		return
	}
	size := max(float32(1), op.size*sx)
	strokeW := max(float32(1), size*0.18)
	strokeCol := annotateTextStrokeColor(op.color)
	attrs := style.Of(
		style.FontSize(size),
		style.FontWeight(theme.WeightSemibold),
		style.LineHeight(theme.LineTight),
	)
	layout := p.ShapeText(op.text, attrs, 0)
	x, y := op.at.X*sx, op.at.Y*sy
	rad := strokeW * 0.5
	for i := range 8 {
		ang := float64(i) * math.Pi / 4
		p.Text(layout, x+float32(math.Cos(ang))*rad, y+float32(math.Sin(ang))*rad, strokeCol)
	}
	p.Text(layout, x, y, op.color)
}

func snapshotBaseImage(src ui.ImageSource, natW, natH float32) ui.ImageSource {
	if src == nil {
		return nil
	}
	if _, ok := src.(*ui.Bitmap); ok && max(natW, natH) < 2*annotateMaxExportSide {
		return src
	}
	outW, outH := clampExportSize(int(math.Round(float64(natW))), int(math.Round(float64(natH))))
	if outW <= 0 || outH <= 0 {
		return src
	}
	base := ui.RenderDraw(outW, outH, 1, func(p *ui.Painter, r ui.Rect) {
		p.Image(src, r, ui.FillBox)
	})
	return ui.NewBitmap(base)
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
	return ui.RenderDraw(outW, outH, 1, func(p *ui.Painter, r ui.Rect) {
		if src != nil {
			p.Image(src, r, ui.FillBox)
		}
		for _, op := range ops {
			switch op.kind {
			case annotateOpStroke, annotateOpArrow:
				drawAnnotateOp(p, r, op, scaleX, scaleY)
			case annotateOpText:
				drawAnnotateTextOp(p, op, scaleX, scaleY)
			}
		}
	})
}

func flattenOnWhite(rgba *image.RGBA) *image.RGBA {
	bounds := rgba.Bounds()
	flat := image.NewRGBA(bounds)
	draw.Draw(flat, bounds, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flat, bounds, rgba, bounds.Min, draw.Over)
	return flat
}

func looksPhotographic(rgba *image.RGBA) bool {
	b := rgba.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 16 || h < 16 {
		return false
	}
	rowStep := max(1, h/24)
	colStep := max(1, w/48)
	samples := 0
	changes := 0
	for y := 0; y < h; y += rowStep {
		row := y * rgba.Stride
		for x := 0; x+colStep < w; x += colStep {
			i0 := row + x*4
			i1 := row + (x+colStep)*4
			dr := int(rgba.Pix[i0]) - int(rgba.Pix[i1])
			dg := int(rgba.Pix[i0+1]) - int(rgba.Pix[i1+1])
			db := int(rgba.Pix[i0+2]) - int(rgba.Pix[i1+2])
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if dr+dg+db > 6 {
				changes++
			}
			samples++
		}
	}
	return samples > 0 && float64(changes)/float64(samples) >= 0.35
}

func encodeJPEGWithinLimit(img image.Image, maxBytes int) ([]byte, bool) {
	for _, quality := range []int{90, 80} {
		var jpgBuf bytes.Buffer
		if err := jpeg.Encode(&jpgBuf, img, &jpeg.Options{Quality: quality}); err == nil && jpgBuf.Len() <= maxBytes {
			return jpgBuf.Bytes(), true
		}
	}
	return nil, false
}

func encodePNGWithinLimit(img image.Image, maxBytes int, level png.CompressionLevel) ([]byte, bool) {
	enc := png.Encoder{CompressionLevel: level}
	lw := limitedBuffer{limit: maxBytes}
	if err := enc.Encode(&lw, img); err == nil {
		return lw.buf.Bytes(), true
	}
	return nil, false
}

func encodeAnnotatedResult(rgba *image.RGBA, maxBytes int) (string, []byte, *image.RGBA, error) {
	if rgba == nil {
		return "", nil, nil, session.ErrAttachmentEmpty
	}
	opaque := rgba.Opaque()
	pixels := rgba.Bounds().Dx() * rgba.Bounds().Dy()
	if opaque && pixels >= annotateFastJPEGPixels && looksPhotographic(rgba) {
		if data, ok := encodeJPEGWithinLimit(rgba, maxBytes); ok {
			return "image/jpeg", data, rgba, nil
		}
		return "", nil, nil, session.ErrAttachmentTooLarge
	}
	level := png.DefaultCompression
	if pixels >= annotateFastJPEGPixels {
		level = png.BestSpeed
	}
	if data, ok := encodePNGWithinLimit(rgba, maxBytes, level); ok {
		return "image/png", data, rgba, nil
	}
	flat := rgba
	if !opaque {
		flat = flattenOnWhite(rgba)
	}
	if data, ok := encodeJPEGWithinLimit(flat, maxBytes); ok {
		return "image/jpeg", data, flat, nil
	}
	return "", nil, nil, session.ErrAttachmentTooLarge
}

func encodeAnnotatedImage(rgba *image.RGBA, maxBytes int) (string, []byte, error) {
	mimeType, data, _, err := encodeAnnotatedResult(rgba, maxBytes)
	return mimeType, data, err
}
