package theme

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

//go:embed icons/*.svg
var iconFS embed.FS

var iconCache = map[string]*ui.SVG{}

func Icon(name string) *ui.SVG {
	if s, ok := iconCache[name]; ok {
		return s
	}
	data, err := iconFS.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	s, err := ui.ParseSVG(data)
	if err != nil {
		panic(err)
	}
	iconCache[name] = s
	return s
}

func IconButton(c *ui.Context, icon, label string) ui.Element {
	return ui.Button(c, "").Label(label).Tooltip(label).Children(func() {
		ui.Icon(c, Icon(icon)).Size(16, 16)
	})
}

func PrimaryIconButton(c *ui.Context, icon, label string) ui.Element {
	return ui.PrimaryButton(c, "").Label(label).Tooltip(label).Children(func() {
		ui.Icon(c, Icon(icon)).Size(16, 16)
	})
}
