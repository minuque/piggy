package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	iconButtonPad      = 5
	smallIconButtonPad = 4
)

func iconButton(icon, label string, size, pad float32, tint ...s.Color) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(s.Padding(pad))
	if len(tint) > 0 {
		return b.Children(func() { GlyphFor(b, icon, size, tint[0]) })
	}
	return b.Children(func() { MutedGlyphFor(b, icon, size) })
}

func IconButton(icon, label string, tint ...s.Color) ui.Element {
	return iconButton(icon, label, 18, iconButtonPad, tint...)
}

func SmallIconButton(icon, label string, tint ...s.Color) ui.Element {
	return iconButton(icon, label, 14, smallIconButtonPad, tint...)
}

func IconButtonFunc(iconFn, labelFn func() string, accentFn func() bool) ui.Element {
	if accentFn == nil {
		accentFn = func() bool { return false }
	}
	b := ui.Button("").Label(labelFn).Tooltip(labelFn).Style(s.Padding(iconButtonPad))
	return b.Children(func() {
		glyphDynamic(iconFn, 18, func() s.Color {
			if accentFn() {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted
		}, func() s.Color {
			if accentFn() {
				return s.Palette.Accent
			}
			return s.Palette.Text
		}, &b)
	})
}

func PrimaryIconButton(icon, label string) ui.Element {
	b := ui.PrimaryButton("").Label(label).Tooltip(label)
	return b.Children(func() { GlyphFor(b, icon, 18, s.Palette.AccentText) })
}
