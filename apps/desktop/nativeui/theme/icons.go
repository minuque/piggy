package theme

import "github.com/egoist/mygo/ui"

func IconButton(c *ui.Context, icon, label string, tint ...ui.Color) ui.Element {
	col := c.Theme().Text
	if len(tint) > 0 {
		col = tint[0]
	}
	b := ui.Button(c, "").Label(label).Tooltip(label)
	return b.Children(func() { GlyphFor(c, b, icon, 16, col) })
}

func PrimaryIconButton(c *ui.Context, icon, label string) ui.Element {
	b := ui.PrimaryButton(c, "").Label(label).Tooltip(label)
	return b.Children(func() { GlyphFor(c, b, icon, 16, c.Theme().AccentText) })
}
