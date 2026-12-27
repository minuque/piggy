package theme

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
)

func contrastRatio(a, b s.Color) float64 {
	luminance := func(c s.Color) float64 {
		channel := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
	}
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestAccentColorsStayReadable(t *testing.T) {
	const minimum = 4.5
	for _, dark := range []bool{false, true} {
		th := BuildTheme(SchemeFor(dark, ""))
		ink := th.Resolve(AccentInk)
		for name, bg := range map[string]s.Color{
			"Palette.Background": s.Palette.Background,
			"SurfaceCard":        SurfaceCard,
			"HoverBg":            HoverBg,
			"SelectedBg":         SelectedBg,
		} {
			if got := contrastRatio(ink, th.Resolve(bg).Over(th.Background)); got < minimum {
				t.Errorf("dark=%v: AccentInk on %s has contrast %.2f, text needs %.1f", dark, name, got, minimum)
			}
		}
		if got := contrastRatio(th.AccentText, th.Accent); got < minimum {
			t.Errorf("dark=%v: AccentText on Accent has contrast %.2f, button labels need %.1f", dark, got, minimum)
		}
	}
}
