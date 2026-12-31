package shared

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ControlWidth      = 240
	ControlWidthSmall = 140
)

func IconBox(icon string) {
	iconBox(icon, theme.ControlLG, theme.IconLG)
}

func HeroIconBox(icon string) {
	iconBox(icon, theme.ControlXL, theme.IconXL)
}

func iconBox(icon string, size, iconSize float32) {
	ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Radius(theme.RadiusMD),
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

func LabeledInput(label string, sig *ui.Signal[string], placeholder, key string, password, disabled bool) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		inp := kit.TextInput(sig).Placeholder(placeholder)
		if password {
			inp.Password(true)
		}
		inp.Key(key).Label(label).Disabled(disabled).Style(s.Width(s.Fill))
	})
}

func IconLabelButton(icon, label string) ui.Element {
	btn := kit.SecondaryButton("").Label(label)
	return btn.Children(func() {
		theme.StaticIcon(icon, theme.IconMD, s.Palette.Text).Style(theme.TextIcon(theme.TextMD))
		ui.Text(label).Style(s.SingleLine(true))
	})
}

func PathButton(key, icon, path string, onClick func()) ui.Element {
	name := filepath.Base(path)
	btn := kit.SmallGhostButton("").Key(key).Label(name).Tooltip(path).Style(s.NoShrink(false), s.MinWidth(0)).OnClick(onClick)
	btn.Children(func() {
		theme.StaticIconFor(btn, icon, theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.ListIcon())
		ui.Text(name).Style(s.SingleLine(true), s.MinWidth(0))
	})
	return btn
}
