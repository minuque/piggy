package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func DiffChip[V ui.StringValue](ts *theme.ThemeState, text V, fg, bg s.Color) {
	ui.Box().Style(
		s.Padding(theme.SpaceHalf, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.Background(bg),
		s.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(
			s.Font(ts.BodyFont),
			s.FontSize(func() float32 { return max(10, ts.CodeSize.Get()-1.5) }),
			s.FontWeight(500),
			s.TextColor(fg),
		)
	})
}
