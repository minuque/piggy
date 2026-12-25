package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func Tag(text string, fg, bg s.Color, look ...s.Attr) ui.Element {
	return ui.Box().Style(
		s.Padding(theme.SpaceHalf, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.Background(bg),
		s.NoShrink(true),
	).Children(func() {
		CutTip(ui.Text(text).Style(
			theme.Text(theme.TextXS),
			s.TextColor(fg),
			s.FontFeatures("tnum"),
			s.MaxLines(1),
			s.Of(look...),
		))
	})
}
