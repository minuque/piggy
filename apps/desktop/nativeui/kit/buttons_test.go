package kit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestButtonLabelsStayInsideTheButton(t *testing.T) {
	const label = "打开所在文件夹并选中该文件"
	buttons := map[string]func() ui.Element{
		"Button":           func() ui.Element { return SecondaryButton(label) },
		"SmallButton":      func() ui.Element { return SmallButton(ButtonSecondary, label) },
		"GhostButton":      func() ui.Element { return GhostButton(label) },
		"SmallGhostButton": func() ui.Element { return SmallGhostButton(label) },
		"RetryButton":      func() ui.Element { return RetryButton(label, nil, func() {}) },
		"GhostRetryButton": func() ui.Element { return GhostRetryButton(label, nil, func() {}) },
	}
	for name, build := range buttons {
		t.Run(name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Align(s.Start)).Children(func() { build().Style(s.Width(100)) })
			}, 300, 60)
			t.Cleanup(tt.Close)
			tt.Frame()
			img := tt.Image()
			blank := img.At(290, 50)
			for y := range 60 {
				for x := 110; x < 300; x++ {
					if img.At(x, y) != blank {
						t.Fatalf("文案画到了按钮外面 (%d, %d)", x, y)
					}
				}
			}
		})
	}
}
