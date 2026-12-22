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
	IconSize float32
	FontSize float32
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
			theme.StaticIconFunc(spec.Icon, spec.IconSize, spec.IconCol)
			ui.Text(spec.Label).Style(s.FontSize(spec.FontSize), s.TextColor(spec.TextCol), s.MaxLines(1))
		})
	})
}
