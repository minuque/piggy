package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func Chip(text string, fg, bg s.Color, look ...s.Attr) ui.Element {
	return badge(text, bg, theme.RadiusSM, theme.Space2, append([]s.Attr{theme.Text(theme.TextSM), s.FontWeight(500), s.TextColor(fg)}, look...))
}

func Tag(text string, fg, bg s.Color) ui.Element {
	return badge(text, bg, theme.RadiusXS, theme.Space1, []s.Attr{theme.Text(theme.TextXS), s.TextColor(fg), s.FontFeatures("tnum")})
}

func badge(text string, bg s.Color, radius, padX float32, look []s.Attr) ui.Element {
	return ui.Box().Style(
		s.Padding(theme.SpaceHalf, padX),
		s.Radius(radius),
		s.Background(bg),
		s.NoShrink(true),
	).Children(func() {
		CutTip(ui.Text(text).Style(append(look, s.MaxLines(1))...))
	})
}
