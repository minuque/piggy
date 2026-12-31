package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
)

type DiagramPalette struct {
	Bg         string
	Fg         string
	Muted      string
	Line       string
	Surface    string
	SurfaceAlt string
	Border     string
	Accent     string
	Critical   string
}

func MixHexSRGB(aHex, bHex string, aWeight float64) string {
	ar, ag, ab := parseHexRGB(aHex)
	br, bg, bb := parseHexRGB(bHex)
	mix := func(a, b uint8) uint8 {
		v := math.Round(float64(a)*aWeight + float64(b)*(1-aWeight))
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v)
	}
	return fmt.Sprintf("#%02X%02X%02X", mix(ar, br), mix(ag, bg), mix(ab, bb))
}

func parseHexRGB(hex string) (uint8, uint8, uint8) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) != 6 {
		return 0, 0, 0
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	return uint8(v >> 16), uint8((v >> 8) & 0xff), uint8(v & 0xff)
}

func ColorHex(c s.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func Mermaid(sc Scheme) DiagramPalette {
	return DiagramPalette{
		Bg:         ColorHex(sc.Background),
		Fg:         ColorHex(sc.Text),
		Muted:      ColorHex(sc.TextMuted),
		Line:       ColorHex(sc.TextMuted),
		Surface:    ColorHex(sc.Background),
		SurfaceAlt: ColorHex(sc.Surface),
		Border:     MixHexSRGB(ColorHex(sc.AccentInk), ColorHex(sc.TextMuted), 0.5),
		Accent:     ColorHex(sc.AccentInk),
		Critical:   ColorHex(sc.Danger),
	}
}

func SchemeKey() string {
	ids := activeSchemes.Get()
	return ids.Light + "/" + ids.Dark
}
