package shared

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func CodeEditorTheme(t *ui.Theme) *editor.Theme {
	ct := editor.DefaultTheme(t)
	ct.Background = t.Resolve(theme.CodeSurfaceBg)
	return ct
}

func Chip(text string, fg, bg s.Color, mono bool, ts *theme.ThemeState) ui.Element {
	attrs := []s.Attr{
		theme.Text(theme.TextSM),
		s.FontWeight(500),
		s.TextColor(fg),
	}
	if mono && ts != nil {
		attrs = append(attrs, s.Font(ts.MonoFont))
	}
	return ui.Box().Style(
		s.Padding(theme.SpaceHalf, theme.Space2),
		s.Radius(theme.RadiusSM),
		s.Background(bg),
		s.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(attrs...)
	})
}

func IconBox(icon string, size, iconSize, radius float32) {
	ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Radius(radius),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		theme.StaticIcon(icon, iconSize, s.Palette.TextMuted)
	})
}

func Tag(text string, fg, bg s.Color) {
	ui.Text(text).Style(
		theme.Text(theme.TextXS),
		s.TextColor(fg),
		s.Background(bg),
		s.Padding(theme.SpaceHalf, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.NoShrink(true),
	)
}

func LabeledInput(label string, sig *ui.Signal[string], placeholder, key string, password, disabled bool) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		inp := ui.TextInput(sig).Placeholder(placeholder)
		if password {
			inp.Password(true)
		}
		inp.Key(key).Label(label).Disabled(disabled).Style(s.Width(s.Fill))
	})
}
