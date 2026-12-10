package terminalpanel

import (
	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func buildThemes() (light, dark *terminal.Theme) {
	l := terminal.LightTheme()
	l.Background = s.Hex("#F6F7F9")
	l.Foreground = s.Hex("#18181B")
	l.Cursor = s.Hex("#5E6AD2")
	l.Selection = s.RGBA(94, 106, 210, 0.22)

	d := terminal.DarkTheme()
	d.Background = s.Hex("#16171C")
	d.Foreground = s.Hex("#F3F4F6")
	d.Cursor = s.Hex("#5E6AD2")
	d.Selection = s.RGBA(94, 106, 210, 0.30)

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
