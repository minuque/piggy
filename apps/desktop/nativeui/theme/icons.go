package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func IconButton(icon, label string, tint ...s.Color) ui.Element {
	col := s.Palette.Text
	if len(tint) > 0 {
		col = tint[0]
	}
	b := ui.Button("").Label(label).Tooltip(label)
	return b.Children(func() { GlyphFor(b, icon, 18, col) })
}

func IconButtonFunc(iconFn, labelFn func() string, tintFn func() s.Color) ui.Element {
	if tintFn == nil {
		tintFn = func() s.Color { return s.Palette.Text }
	}
	b := ui.Button("").Label(labelFn).Tooltip(labelFn)
	return b.Children(func() { GlyphForFunc(b, iconFn, 18, tintFn) })
}

func PrimaryIconButton(icon, label string) ui.Element {
	b := ui.PrimaryButton("").Label(label).Tooltip(label)
	return b.Children(func() { GlyphFor(b, icon, 18, s.Palette.AccentText) })
}
