package theme

import (
	"encoding/base64"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ProjectIconSpec struct {
	Kind    string
	Glyph   string
	Color   string
	Emoji   string
	DataURL string
}

var ProjectGlyphOrder = []string{
	"monitor",
	"book-open",
	"wrench",
	"code",
	"terminal",
	"database",
	"globe",
	"cpu",
	"package",
	"rocket",
	"layers",
	"flame",
	"shield",
	"sparkles",
	"bot",
	"flask",
}

var ProjectIconColors = []string{
	"#10B981",
	"#22D3EE",
	"#3B82F6",
	"#5E6AD2",
	"#A855F7",
	"#F59E0B",
	"#EF4444",
	"#9CA3AF",
}

var ProjectIconEmojis = []string{
	"🐷", "📚", "🔧", "🚀", "⚡", "🧪", "🧭", "📦",
	"🎯", "🔥", "🌿", "🐳", "🎨", "🛡️", "🤖", "💎",
}

var projectGlyphBodies = map[string]string{
	"monitor":   `<rect width="20" height="14" x="2" y="3" rx="2"/><line x1="8" x2="16" y1="21" y2="21"/><line x1="12" x2="12" y1="17" y2="21"/>`,
	"book-open": `<path d="M12 7v14"/><path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/>`,
	"wrench":    `<path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/>`,
	"code":      `<polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/>`,
	"terminal":  `<polyline points="4 17 10 11 4 5"/><line x1="12" x2="20" y1="19" y2="19"/>`,
	"database":  `<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/>`,
	"globe":     `<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>`,
	"cpu":       `<rect width="16" height="16" x="4" y="4" rx="2"/><rect width="6" height="6" x="9" y="9" rx="1"/><path d="M15 2v2"/><path d="M15 20v2"/><path d="M2 15h2"/><path d="M2 9h2"/><path d="M20 15h2"/><path d="M20 9h2"/><path d="M9 2v2"/><path d="M9 20v2"/>`,
	"package":   `<path d="M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z"/><path d="M12 22V12"/><path d="m3.3 7 7.703 4.734a2 2 0 0 0 1.994 0L20.7 7"/>`,
	"rocket":    `<path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z"/><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"/><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"/>`,
	"layers":    `<path d="m12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83Z"/><path d="m22 17.65-9.17 4.16a2 2 0 0 1-1.66 0L2 17.65"/><path d="m22 12.65-9.17 4.16a2 2 0 0 1-1.66 0L2 12.65"/>`,
	"flame":     `<path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.072-2.143-.224-4.054 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.153.433-2.294 1-3a2.5 2.5 0 0 0 2.5 2.5z"/>`,
	"shield":    `<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>`,
	"sparkles":  `<path d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z"/>`,
	"bot":       `<path d="M12 8V4H8"/><rect width="16" height="12" x="4" y="8" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>`,
	"flask":     `<path d="M10 2v7.527a2 2 0 0 1-.211.896L4.72 20.55a1 1 0 0 0 .9 1.45h12.76a1 1 0 0 0 .9-1.45l-5.069-10.127A2 2 0 0 1 14 9.527V2"/><path d="M8.5 2h7"/>`,
}

var (
	projectGlyphMu    sync.Mutex
	projectGlyphCache map[string]*ui.SVG
	projectImgMu      sync.Mutex
	projectImgCache   map[string]ui.ImageSource
)

func lookupProjectGlyph(name string) *ui.SVG {
	projectGlyphMu.Lock()
	defer projectGlyphMu.Unlock()
	if projectGlyphCache == nil {
		projectGlyphCache = make(map[string]*ui.SVG, len(projectGlyphBodies))
	}
	if svg, ok := projectGlyphCache[name]; ok {
		return svg
	}
	body, ok := projectGlyphBodies[name]
	if !ok {
		return nil
	}
	raw := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`
	svg, err := ui.ParseSVG([]byte(raw))
	if err != nil {
		return nil
	}
	projectGlyphCache[name] = svg
	return svg
}

func lookupProjectImage(dataURL string) ui.ImageSource {
	trimmed := strings.TrimSpace(dataURL)
	if trimmed == "" {
		return nil
	}
	projectImgMu.Lock()
	defer projectImgMu.Unlock()
	if projectImgCache == nil {
		projectImgCache = make(map[string]ui.ImageSource)
	}
	if src, ok := projectImgCache[trimmed]; ok {
		return src
	}
	comma := strings.IndexByte(trimmed, ',')
	if comma <= 0 {
		return nil
	}
	header := strings.ToLower(trimmed[:comma])
	payload := trimmed[comma+1:]
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		raw, err = base64.RawStdEncoding.DecodeString(payload)
	}
	if err != nil || len(raw) == 0 {
		return nil
	}
	var src ui.ImageSource
	if strings.Contains(header, "svg") {
		src, err = ui.ParseSVG(raw)
	} else {
		src, err = ui.DecodeBitmap(raw)
	}
	if err != nil || src == nil {
		return nil
	}
	if len(projectImgCache) > 64 {
		clear(projectImgCache)
	}
	projectImgCache[trimmed] = src
	return src
}

func ProjectGlyph(name string, size float32, col style.Color) ui.Element {
	svg := lookupProjectGlyph(name)
	if svg == nil {
		return StaticIcon("folder", size, col)
	}
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Icon(svg, r, col)
	})
}

func ProjectIcon(spec ProjectIconSpec, expanded bool, size float32) ui.Element {
	switch spec.Kind {
	case "glyph":
		if svg := lookupProjectGlyph(spec.Glyph); svg != nil {
			col := style.Palette.Accent
			if len(spec.Color) == 7 && spec.Color[0] == '#' {
				col = style.Hex(spec.Color)
			}
			return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Icon(svg, r, col)
			})
		}
	case "emoji":
		if em := strings.TrimSpace(spec.Emoji); em != "" {
			return ui.Row().Style(
				style.Width(size),
				style.Height(size),
				style.Justify(style.Center),
				style.Align(style.Center),
				style.NoShrink(true),
			).Children(func() {
				ui.Text(em).Style(style.FontSize(max(11, size-1)))
			})
		}
	case "image":
		if src := lookupProjectImage(spec.DataURL); src != nil {
			return ui.Box().Style(
				style.Width(size),
				style.Height(size),
				style.Radius(3.5),
				style.Overflow(style.Clip),
				style.NoShrink(true),
			).Children(func() {
				ui.Image(func() ui.ImageSource { return src }).Fit(ui.Cover).Style(style.Width(size), style.Height(size))
			})
		}
	}
	if expanded {
		return StaticIcon("folder-open", size, style.Palette.Accent)
	}
	return StaticIcon("folder", size, style.Palette.TextMuted)
}
