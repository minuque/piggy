package boarddraw

import (
	"encoding/base64"
	"image/color"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const imageSideMax = 4096

type picture struct {
	light, dark *ui.Bitmap
}

func openPicture(file rawFile) *picture {
	_, encoded, ok := strings.Cut(file.DataURL, ";base64,")
	if !ok {
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil
	}
	if strings.HasPrefix(file.MimeType, "image/svg") {
		return openVector(data)
	}
	bitmap, err := ui.DecodeBitmapScaled(data, imageSideMax)
	if err != nil {
		return nil
	}
	return &picture{light: bitmap, dark: bitmap}
}

func openVector(data []byte) *picture {
	svg, err := ui.ParseSVG(data)
	if err != nil {
		return nil
	}
	w, h := svg.Size()
	if w <= 0 || h <= 0 {
		return nil
	}
	scale := min(2, imageSideMax/float64(max(w, h)))
	pw, ph := int(math.Ceil(float64(w)*scale)), int(math.Ceil(float64(h)*scale))
	light, dark := svg.Image(pw, ph, color.Black), svg.Image(pw, ph, color.Black)
	darkImage(dark)
	return &picture{light: ui.NewBitmap(light), dark: ui.NewBitmap(dark)}
}

func (pic *picture) draw(p *ui.Painter, el *element, pen ink) {
	box := rectOf(0, 0, el.width, el.height)
	if pic == nil {
		p.Fill(box, pen.color("#e7e7e7", "#e7e7e7"), 0)
		return
	}
	bitmap := pic.light
	if pen.dark {
		bitmap = pic.dark
	}
	var src ui.Rect
	if c := el.crop; c != nil {
		w, h := bitmap.Size()
		kx, ky := float64(w)/c.NaturalWidth, float64(h)/c.NaturalHeight
		src = rectOf(c.X*kx, c.Y*ky, c.Width*kx, c.Height*ky)
	}
	radius := float32(0)
	if el.roundness != nil {
		radius = float32(cornerRadius(min(el.width, el.height), el))
	}
	p.Clip(box, radius, func() {
		p.ImageRegion(bitmap, src, box, ui.ImageOptions{FlipX: el.scale[0] < 0, FlipY: el.scale[1] < 0, Tint: theme.White.Alpha(float32(pen.opacity))})
	})
}
