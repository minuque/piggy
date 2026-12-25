package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"github.com/egoist/mygo"
)

func ScaleIconPNG(src []byte, size int) []byte {
	if size <= 0 || len(src) == 0 {
		return src
	}
	img, err := png.Decode(bytes.NewReader(src))
	if err != nil {
		return src
	}
	pixels, ok := img.(*image.NRGBA)
	if !ok {
		pixels = image.NewNRGBA(img.Bounds())
		draw.Draw(pixels, pixels.Rect, img, pixels.Rect.Min, draw.Src)
	}
	b := pixels.Rect
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || (w == size && h == size) {
		return src
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	sx, sy := float64(w)/float64(size), float64(h)/float64(size)
	for dy := range size {
		y0 := int(float64(dy) * sy)
		y1 := max(y0+1, int(float64(dy+1)*sy))
		for dx := range size {
			x0 := int(float64(dx) * sx)
			x1 := max(x0+1, int(float64(dx+1)*sx))
			var sr, sg, sb, sa, n float64
			for y := y0; y < y1 && y < h; y++ {
				for x := x0; x < x1 && x < w; x++ {
					c := pixels.NRGBAAt(b.Min.X+x, b.Min.Y+y)
					a := float64(c.A)
					sr += float64(c.R) * a
					sg += float64(c.G) * a
					sb += float64(c.B) * a
					sa += a
					n++
				}
			}
			if sa > 0 && n > 0 {
				dst.SetNRGBA(dx, dy, color.NRGBA{
					R: uint8(sr/sa + 0.5),
					G: uint8(sg/sa + 0.5),
					B: uint8(sb/sa + 0.5),
					A: uint8(sa/n + 0.5),
				})
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return src
	}
	return out.Bytes()
}

func ApplyWindowIcon(win *mygo.Window, src []byte) error {
	if win == nil || len(src) == 0 {
		return nil
	}
	return win.SetIcon(ScaleIconPNG(src, windowIconSize(win.NativeHandle())))
}
