package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"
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

var (
	DiagramLight = DiagramPalette{
		Bg:         BackgroundHex.Light,
		Fg:         TextHex.Light,
		Muted:      TextMutedHex.Light,
		Line:       TextMutedHex.Light,
		Surface:    SubtleHex.Light,
		SurfaceAlt: SurfaceHex.Light,
		Border:     BorderHex.Light,
		Accent:     AccentHex.Light,
		Critical:   DangerHex.Light,
	}
	DiagramDark = DiagramPalette{
		Bg:         SurfaceCardHex.Dark,
		Fg:         TextHex.Dark,
		Muted:      TextMutedHex.Dark,
		Line:       TextMutedHex.Dark,
		Surface:    SurfaceHoverHex.Dark,
		SurfaceAlt: SurfacePressedHex.Dark,
		Border:     "#373B49",
		Accent:     AccentHex.Dark,
		Critical:   DangerHex.Dark,
	}
	MermaidLight = DiagramPalette{
		Bg:         BackgroundHex.Light,
		Fg:         TextHex.Light,
		Muted:      TextMutedHex.Light,
		Line:       TextMutedHex.Light,
		Surface:    BackgroundHex.Light,
		SurfaceAlt: SurfaceHex.Light,
		Border:     MixHexSRGB(AccentInkHex.Light, TextMutedHex.Light, 0.5),
		Accent:     AccentInkHex.Light,
		Critical:   DangerHex.Light,
	}
	MermaidDark = DiagramPalette{
		Bg:         BackgroundHex.Dark,
		Fg:         TextHex.Dark,
		Muted:      TextMutedHex.Dark,
		Line:       TextMutedHex.Dark,
		Surface:    BackgroundHex.Dark,
		SurfaceAlt: SurfaceHex.Dark,
		Border:     MixHexSRGB(AccentInkHex.Dark, TextMutedHex.Dark, 0.5),
		Accent:     AccentInkHex.Dark,
		Critical:   DangerHex.Dark,
	}
)
