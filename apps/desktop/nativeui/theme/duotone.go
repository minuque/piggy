package theme

import (
	"embed"
	"encoding/json"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed icons/duotone.json
var duotoneFS embed.FS

type duotoneLayerDef struct {
	Role string `json:"role"`
	SVG  string `json:"svg"`
}

type duotoneIconDef struct {
	Layers []duotoneLayerDef `json:"layers"`
}

type duotoneLayer struct {
	body bool
	svg  *ui.SVG
}

var (
	duotoneOnce  sync.Once
	duotoneIcons map[string][]duotoneLayer
)

func loadDuotoneIcons() {
	duotoneOnce.Do(func() {
		rawBytes, err := duotoneFS.ReadFile("icons/duotone.json")
		if err != nil {
			panic(err)
		}
		var raw map[string]duotoneIconDef
		if err := json.Unmarshal(rawBytes, &raw); err != nil {
			panic(err)
		}
		duotoneIcons = make(map[string][]duotoneLayer, len(raw))
		for name, def := range raw {
			layers := make([]duotoneLayer, 0, len(def.Layers))
			for _, l := range def.Layers {
				parsed, parseErr := ui.ParseSVG([]byte(l.SVG))
				if parseErr != nil {
					panic("duotone svg " + name + ": " + parseErr.Error())
				}
				layers = append(layers, duotoneLayer{
					body: l.Role == "body",
					svg:  parsed,
				})
			}
			duotoneIcons[name] = layers
		}
	})
}

func lookupDuotone(name string) []duotoneLayer {
	loadDuotoneIcons()
	layers, ok := duotoneIcons[name]
	if !ok {
		panic("duotone icon not vendored: " + name)
	}
	return layers
}

func DuotoneIcon(name string, size float32, mark style.Color) ui.Element {
	layers := lookupDuotone(name)
	return ui.Box().Role(ui.RoleNone).Style(
		style.Width(size),
		style.Height(size),
		style.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		th := p.Theme()
		resolvedMark := th.Resolve(mark)
		surface := th.Resolve(style.Palette.Background)
		body := surface.Mix(resolvedMark, 0.38)
		for _, layer := range layers {
			if layer.body {
				p.Icon(layer.svg, r, body)
			} else {
				p.Icon(layer.svg, r, resolvedMark)
			}
		}
	})
}

func DuotoneIconTile(name string, mark style.Color) ui.Element {
	return ui.Box().Role(ui.RoleNone).Style(
		style.Width(40),
		style.Height(40),
		style.Radius(RadiusLG),
		style.Background(SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(BorderSubtle),
		style.Justify(style.Center),
		style.Align(style.Center),
		style.NoShrink(true),
	).Children(func() {
		DuotoneIcon(name, 22, mark)
	})
}
