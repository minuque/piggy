package boarddraw

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	gridMargin    = 40
	gridSideMax   = 2000
	gridLinesMax  = 40
	gridStepMin   = 10
	gridStep      = 100
	gridLabelSize = 12
	plainMargin   = 20
	plainSideMax  = 8000
	scaleMax      = 2
)

type GridPicture struct {
	PNG           []byte
	Width, Height int
	Step          int
	Region        Box
}

func (b *Board) GridPNG(dark bool, step int) (GridPicture, error) {
	if step <= 0 {
		step = gridStep
	}
	step = max(step, gridStepMin)
	for max(b.bounds.Width, b.bounds.Height)/float64(step) > gridLinesMax {
		step *= 2
	}
	unit := float64(step)
	left := math.Floor((b.bounds.X-gridMargin)/unit) * unit
	top := math.Floor((b.bounds.Y-gridMargin)/unit) * unit
	region := Box{
		X:      left,
		Y:      top,
		Width:  math.Ceil((b.bounds.X+b.bounds.Width+gridMargin)/unit)*unit - left,
		Height: math.Ceil((b.bounds.Y+b.bounds.Height+gridMargin)/unit)*unit - top,
	}
	scale := min(scaleMax, gridSideMax/max(region.Width, region.Height))
	img := b.render(region, scale, dark, func(p *ui.Painter) { drawGrid(p, region, scale, unit, dark) })
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return GridPicture{}, err
	}
	return GridPicture{PNG: out.Bytes(), Width: img.Rect.Dx(), Height: img.Rect.Dy(), Step: step, Region: region}, nil
}

func (b *Board) Image(dark bool, sideMax int) *image.RGBA {
	picture, _ := b.Overview(dark, sideMax)
	return picture
}

func (b *Board) Overview(dark bool, sideMax int) (*image.RGBA, Box) {
	region := Box{b.bounds.X - plainMargin, b.bounds.Y - plainMargin, b.bounds.Width + plainMargin*2, b.bounds.Height + plainMargin*2}
	region.Width, region.Height = math.Ceil(region.Width), math.Ceil(region.Height)
	return b.render(region, min(scaleMax, float64(sideMax)/max(region.Width, region.Height)), dark, nil), region
}

func (b *Board) PNG(dark bool) ([]byte, error) {
	var out bytes.Buffer
	err := png.Encode(&out, b.Image(dark, plainSideMax))
	return out.Bytes(), err
}

func drawGrid(p *ui.Painter, region Box, scale, step float64, dark bool) {
	look := theme.BoardGridLight
	if dark {
		look = theme.BoardGridDark
	}
	pixel := 1 / scale
	snapped := func(at float64) float32 { return float32(math.Round(at*scale) * pixel) }
	width, height := float32(region.Width), float32(region.Height)
	for x := 0.0; x <= region.Width; x += step {
		p.Fill(ui.Rect{X: snapped(x), W: float32(pixel), H: height}, look.Line, 0)
	}
	for y := 0.0; y <= region.Height; y += step {
		p.Fill(ui.Rect{Y: snapped(y), W: width, H: float32(pixel)}, look.Line, 0)
	}
	size := gridLabelSize * pixel
	label := func(value, x, y float64) {
		text := strconv.FormatFloat(value, 'f', -1, 64)
		layout := p.ShapeText(text, style.Of(style.Font(theme.DefaultCodeFont), style.FontSize(float32(size))), 0)
		p.Fill(rectOf(x-2*pixel, y-pixel, float64(layout.Width)+4*pixel, size+2*pixel), look.Plate, 0)
		p.Text(layout, float32(x), float32(y)+(float32(size)-layout.Height)/2, look.Text)
	}
	for x := 0.0; x <= region.Width; x += step {
		label(region.X+x, x+4*pixel, 2*pixel)
	}
	for y := 0.0; y <= region.Height; y += step {
		if y*scale+4 > gridLabelSize+6 {
			label(region.Y+y, 4*pixel, y+4*pixel)
		}
	}
}

func (b *Board) Tile(col, row, side int, scale float64, dark bool) *image.RGBA {
	if !b.clear {
		return b.tileOn(col, row, side, scale, dark, b.Paper)
	}
	on := func(shade uint8) *image.RGBA {
		return b.tileOn(col, row, side, scale, dark, func(p *ui.Painter, r ui.Rect, _ bool) {
			p.Fill(r, theme.ContentColor(shade, shade, shade, 1), 0)
		})
	}
	return seeThrough(on(0), on(255))
}

func seeThrough(black, white *image.RGBA) *image.RGBA {
	for i := 0; i < len(black.Pix); i += 4 {
		gap := 255
		for c := range 3 {
			gap = min(gap, int(white.Pix[i+c])-int(black.Pix[i+c]))
		}
		alpha := uint8(255 - max(gap, 0))
		black.Pix[i+3] = alpha
		for c := range 3 {
			black.Pix[i+c] = min(black.Pix[i+c], alpha)
		}
	}
	return black
}

func (b *Board) tileOn(col, row, side int, scale float64, dark bool, paper func(*ui.Painter, ui.Rect, bool)) *image.RGBA {
	left, top, unit := float64(col*side), float64(row*side), float64(side)/scale
	return ui.RenderDraw(side, side, 1, func(p *ui.Painter, r ui.Rect) {
		paper(p, r, dark)
		view := ui.Scaling(float32(scale), float32(scale)).Then(ui.Translation(float32(-left), float32(-top)))
		p.Transform(view, func() { b.Draw(p, dark, Box{left / scale, top / scale, unit, unit}) })
	})
}
