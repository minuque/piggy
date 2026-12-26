package terminalpanel

import (
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func buildThemes() (light, dark *terminal.Theme) {
	return terminalTheme(terminal.LightTheme(), theme.ActiveScheme(false), 0.22),
		terminalTheme(terminal.DarkTheme(), theme.ActiveScheme(true), 0.30)
}

func (s *State) SyncTheme() {
	light, dark := buildThemes()
	s.mu.Lock()
	s.light, s.dark = light, dark
	var open []*terminal.Terminal
	for _, panes := range s.panes {
		for _, pane := range panes {
			if pane.Term != nil {
				open = append(open, pane.Term)
			}
		}
	}
	s.mu.Unlock()
	for _, term := range open {
		term.SetTheme(light, dark)
	}
}

func (s *State) themes() (light, dark *terminal.Theme) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.light == nil {
		s.light, s.dark = buildThemes()
	}
	return s.light, s.dark
}

func terminalTheme(base *terminal.Theme, sc theme.Scheme, selection float32) *terminal.Theme {
	base.Background = sc.TerminalBg
	base.Foreground = sc.Text
	base.Cursor = sc.TerminalCursor
	base.Selection = sc.TerminalCursor.Alpha(selection)
	if sc.ANSI != nil {
		base.Palette = *sc.ANSI
	}
	return base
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
