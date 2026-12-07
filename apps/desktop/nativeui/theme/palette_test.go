package theme

import (
	"image/color"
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
			wantBorder: color.RGBA{R: 0xE2, G: 0xE4, B: 0xEB, A: 0xFF},
		},
		{
			name:       "dark",
			override:   2,
			wantBg:     color.RGBA{R: 0x1B, G: 0x1C, B: 0x22, A: 0xFF},
			wantBorder: color.RGBA{R: 0x2F, G: 0x32, B: 0x3E, A: 0xFF},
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
