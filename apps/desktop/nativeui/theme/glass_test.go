package theme

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	glassTestW = 120
	glassTestH = 80
)

func renderGlassPane(t *testing.T, scale float32, material bool, content func()) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		pane := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip))
		GlassPane(pane, RadiusXL, func() bool { return material }).Children(content)
	}, glassTestW, glassTestH)
	t.Cleanup(tt.Close)
	tt.SetDark(true)
	tt.SetScale(scale)
	tt.Frame()
	return tt.Image()
}

func TestGlassPaneRimIsUniformOverContent(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 5.0 / 3, 1.75, 2, 2.5} {
		bare := renderGlassPane(t, scale, true, func() {})
		covered := renderGlassPane(t, scale, true, func() {
			ui.Box().Style(s.Width(glassTestW/2), s.Height(s.Fill))
			ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
			ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Background(s.Hex("#404040")))
		})
		b := bare.Bounds()
		mid := bare.RGBAAt(b.Dx()/2, b.Dy()/2)
		edge := int(scale*(2*PaneBorder)) + 1
		seen := false
		for y := b.Dy() - edge; y < b.Dy(); y++ {
			rim := bare.RGBAAt(b.Dx()/2, y)
			if rim.R <= mid.R {
				continue
			}
			seen = true
			for x := int(RadiusXL * scale); x < b.Dx()-int(RadiusXL*scale); x++ {
				if got, rim := covered.RGBAAt(x, y), bare.RGBAAt(x, y); got != rim {
					t.Fatalf("scale %v: (%d,%d) = %v，底边描边应是 %v，内容和分隔线不能透出来形成交点", scale, x, y, got, rim)
				}
			}
		}
		if !seen {
			t.Fatalf("scale %v: 玻璃描边没有画出来", scale)
		}
	}
}
