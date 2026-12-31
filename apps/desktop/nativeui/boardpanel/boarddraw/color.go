package boarddraw

import (
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"golang.org/x/image/colornames"
)

func parseColor(raw string) (style.Color, bool) {
	name := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case name == "" || name == defaultBackgroundColor:
		return style.Transparent, true
	case strings.HasPrefix(name, "#"):
		c, err := style.ParseHex(name)
		return c, err == nil
	case strings.HasPrefix(name, "rgb"):
		return parseRGB(name)
	}
	c, ok := colornames.Map[name]
	return theme.ContentColor(c.R, c.G, c.B, 1), ok
}

func parseRGB(text string) (style.Color, bool) {
	_, inner, _ := strings.Cut(text, "(")
	fields := strings.FieldsFunc(strings.TrimSuffix(inner, ")"), func(r rune) bool { return strings.ContainsRune(", /", r) })
	if len(fields) != 3 && len(fields) != 4 {
		return style.Color{}, false
	}
	alpha := 1.0
	var channels [3]uint8
	for i, field := range fields {
		number, percent := strings.CutSuffix(field, "%")
		value, err := strconv.ParseFloat(number, 64)
		if err != nil || math.IsNaN(value) {
			return style.Color{}, false
		}
		if i == 3 {
			alpha = value
			if percent {
				alpha /= 100
			}
			continue
		}
		if percent {
			value *= 2.55
		}
		channels[i] = byteOf(value / 255)
	}
	return theme.ContentColor(channels[0], channels[1], channels[2], float32(min(max(alpha, 0), 1))), true
}

func byteOf(unit float64) uint8 { return uint8(math.Round(min(max(unit, 0), 1) * 255)) }

func darken(r, g, b uint8) (uint8, uint8, uint8) {
	invert := func(v uint8) float64 { return 0.93 - 0.86*float64(v)/255 }
	x, y, z := invert(r), invert(g), invert(b)
	return byteOf(-0.574*x + 1.430*y + 0.144*z), byteOf(0.426*x + 0.430*y + 0.144*z), byteOf(0.426*x + 1.430*y - 0.856*z)
}

func darkImage(img *image.RGBA) {
	for i := 0; i+3 < len(img.Pix); i += 4 {
		px := img.Pix[i : i+4]
		a := int(px[3])
		if a == 0 {
			continue
		}
		straight := func(v uint8) uint8 { return uint8(min(int(v)*255/a, 255)) }
		r, g, b := darken(straight(px[0]), straight(px[1]), straight(px[2]))
		px[0], px[1], px[2] = uint8(int(r)*a/255), uint8(int(g)*a/255), uint8(int(b)*a/255)
	}
}

func Shade(raw string, dark bool) style.Color {
	return ink{dark: dark, opacity: 1}.color(raw, defaultStrokeColor)
}

type ink struct {
	dark    bool
	opacity float64
}

func (k ink) color(raw, fallback string) style.Color {
	c, ok := parseColor(raw)
	if !ok {
		c, _ = parseColor(fallback)
	}
	alpha := float64(c.A) / 255 * min(max(k.opacity, 0), 1)
	r, g, b := c.R, c.G, c.B
	if k.dark {
		r, g, b = darken(r, g, b)
	}
	return theme.ContentColor(r, g, b, float32(alpha))
}
