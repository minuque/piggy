package theme

import (
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var staticIconBodies = map[string]string{
	"minimize-2":     `<polyline points="4 14 10 14 10 20"/><polyline points="20 10 14 10 14 4"/><line x1="14" x2="21" y1="10" y2="3"/><line x1="3" x2="10" y1="21" y2="14"/>`,
	"git-branch":     `<line x1="6" x2="6" y1="3" y2="15"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>`,
	"circle-alert":   `<circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/>`,
	"triangle-alert": `<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>`,
	"puzzle":         `<path d="M15.39 4.39a1 1 0 0 0 1.68-.474 2.5 2.5 0 1 1 3.014 3.015 1 1 0 0 0-.474 1.68l1.683 1.682a2.414 2.414 0 0 1 0 3.414L19.61 15.39a1 1 0 0 1-1.68-.474 2.5 2.5 0 1 0-3.014 3.015 1 1 0 0 1 .474 1.68l-1.683 1.682a2.414 2.414 0 0 1-3.414 0L8.61 19.61a1 1 0 0 0-1.68.474 2.5 2.5 0 1 1-3.014-3.015 1 1 0 0 0 .474-1.68l-1.683-1.682a2.414 2.414 0 0 1 0-3.414L4.39 8.61a1 1 0 0 1 1.68.474 2.5 2.5 0 1 0 3.014-3.015 1 1 0 0 1-.474-1.68l1.683-1.682a2.414 2.414 0 0 1 3.414 0z"/>`,
	"rotate-ccw":     `<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/>`,
	"square":         `<rect width="14" height="14" x="5" y="5" rx="2" fill="currentColor" stroke="none"/>`,
	"arrow-right":    `<path d="M5 12h14"/><path d="m12 5 7 7-7 7"/>`,
	"chevron-right":  `<path d="m9 18 6-6-6-6"/>`,
	"check":          `<path d="M20 6 9 17l-5-5"/>`,
	"x":              `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`,
}

var (
	staticIconMu    sync.Mutex
	staticIconCache map[string]*ui.SVG
)

func lookupStaticIcon(name string) *ui.SVG {
	staticIconMu.Lock()
	defer staticIconMu.Unlock()
	if staticIconCache == nil {
		staticIconCache = make(map[string]*ui.SVG, len(staticIconBodies))
	}
	if svg, ok := staticIconCache[name]; ok {
		return svg
	}
	body, ok := staticIconBodies[name]
	if !ok {
		panic("static icon not defined: " + name)
	}
	raw := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`
	svg, err := ui.ParseSVG([]byte(raw))
	if err != nil {
		panic(err)
	}
	staticIconCache[name] = svg
	return svg
}

func StaticIcon(name string, size float32, col style.Color) ui.Element {
	svg := lookupStaticIcon(name)
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Icon(svg, r, col)
	})
}

func StaticIconFor(trigger ui.Element, name string, size float32, col, hover style.Color) ui.Element {
	svg := lookupStaticIcon(name)
	box := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true))
	var hovered bool
	trigger.OnHover(func(in bool) {
		if in != hovered && hover.IsSet() {
			box.Repaint()
		}
		hovered = in
	})
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		c := col
		if hovered && hover.IsSet() {
			c = hover
		}
		p.Icon(svg, r, c)
	})
}
