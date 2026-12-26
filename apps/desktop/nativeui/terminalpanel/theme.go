package terminalpanel

import (
	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func buildThemes() (light, dark *terminal.Theme) {
	l := terminal.LightTheme()
	l.Background = s.Hex(theme.CodeSurfaceHex.Light)
	l.Foreground = s.Hex(theme.TextHex.Light)
	l.Cursor = s.Hex(theme.AccentHex.Light)
	l.Selection = s.Hex(theme.AccentHex.Light).Alpha(0.22)

	d := terminal.DarkTheme()
	d.Background = s.Hex(theme.CodeSurfaceHex.Dark)
	d.Foreground = s.Hex(theme.TextHex.Dark)
	d.Cursor = s.Hex(theme.AccentHex.Dark)
	d.Selection = s.Hex(theme.AccentHex.Dark).Alpha(0.30)

	return l, d
}

func fontFor(ts *theme.ThemeState) terminal.Font {
	sz := float32(13)
	if ts != nil && ts.CodeSize.Get() > 0 {
		sz = ts.CodeSize.Get()
	}
	family := "monospace"
	if ts != nil {
		if f := ts.MonoFont(); f != "" {
			family = f
		}
	}
	return terminal.Font{
		Family:     family,
		Size:       sz,
		LineHeight: 1.35,
	}
}
