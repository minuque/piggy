package theme

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func colorNear(got, want color.RGBA, tol uint8) bool {
	diff := func(a, b uint8) uint8 {
		if a > b {
			return a - b
		}
		return b - a
	}
	return diff(got.R, want.R) <= tol && diff(got.G, want.G) <= tol && diff(got.B, want.B) <= tol
}

func TestApplySetsThemeMatchingTooltipStyle(t *testing.T) {
	cases := []struct {
		name       string
		override   int
		wantBg     color.RGBA
		wantBorder color.RGBA
	}{
		{
			name:       "light",
			override:   1,
			wantBg:     color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
			wantBorder: color.RGBA{R: 0xE5, G: 0xE5, B: 0xE5, A: 0xFF},
		},
		{
			name:       "dark",
			override:   2,
			wantBg:     color.RGBA{R: 0x18, G: 0x18, B: 0x18, A: 0xFF},
			wantBorder: color.RGBA{R: 0x2A, G: 0x2A, B: 0x2A, A: 0xFF},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := NewThemeState()
			ts.ThemeOverride.Set(tc.override)
			tt := ui.NewTester(func() {
				c := ui.Current()
				ui.Effect(func() {
					ts.Apply(c)
				})
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Background(s.Palette.Background),
				).Children(func() {
					ui.Button("添加到对话").Tooltip("添加到对话")
				})
			}, 300, 160)

			if err := tt.Hover("添加到对话"); err != nil {
				t.Fatalf("hover button: %v", err)
			}
			tt.Advance(700 * time.Millisecond)

			tipRect, ok := tt.Find("添加到对话")
			if !ok {
				t.Fatalf("expected button rect")
			}
			img := tt.Image()
			cx := int(tipRect.X + tipRect.W/2)
			foundBg := false
			foundBorder := false
			for y := 4; y < int(tipRect.Y)-2; y++ {
				px := img.RGBAAt(cx, y)
				if colorNear(px, tc.wantBg, 2) {
					foundBg = true
				}
				if colorNear(px, tc.wantBorder, 6) {
					foundBorder = true
				}
			}
			if !foundBg {
				t.Fatalf("%s tooltip background %v not found above button", tc.name, tc.wantBg)
			}
			if !foundBorder {
				t.Fatalf("%s tooltip border %v not found above button", tc.name, tc.wantBorder)
			}
		})
	}
}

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
