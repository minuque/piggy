package kit

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var DropBlur = glass.Blur{Radius: 6}

type DropHintSpec struct {
	Icon     string
	Label    string
	TextSize float32
	Radius   float32
	Stacked  bool
	Veil     func() s.Color
	IconCol  func() s.Color
	TextCol  func() s.Color
}

func DropHint(el ui.Element, spec DropHintSpec) ui.Element {
	dir := s.Horizontal
	if spec.Stacked {
		dir = s.Vertical
	}
	return el.Material(DropBlur).Style(s.Radius(spec.Radius)).Children(func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Radius(spec.Radius),
			s.Direction(dir),
			s.Background(spec.Veil),
			s.Gap(theme.Space2),
			s.Justify(s.Center),
			s.Align(s.Center),
		).Children(func() {
			theme.GlyphFunc(func() string { return spec.Icon }, theme.IconMD, spec.IconCol).Style(theme.TextIcon(spec.TextSize))
			ui.Text(spec.Label).Style(theme.Text(spec.TextSize), s.TextColor(spec.TextCol), s.MaxLines(1))
		})
	})
}
