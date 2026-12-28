package theme

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderGlassPane(t *testing.T, material, covered bool) []byte {
	t.Helper()
	fill := s.Hex("#181818")
	tt := ui.NewTester(func() {
		pane := ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(fill),
			s.Overflow(s.Clip),
		)
		GlassPane(pane, RadiusXL, func() bool { return material }).Children(func() {
			child := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			if covered {
				child.Style(s.Background(fill))
			}
		})
	}, 120, 80)
	t.Cleanup(tt.Close)
	tt.SetDark(true)
	tt.Frame()
	return tt.Image().Pix
}

func TestGlassPaneRimStaysAboveOpaqueContent(t *testing.T) {
	bare := renderGlassPane(t, true, false)
	if !bytes.Equal(bare, renderGlassPane(t, true, true)) {
		t.Fatal("不透明内容盖住了玻璃卡片的描边，描边要画在子元素之上")
	}
	if bytes.Equal(bare, renderGlassPane(t, false, false)) {
		t.Fatal("玻璃描边没有画出来")
	}
}
