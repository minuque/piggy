package theme

import (
	"embed"
	"encoding/json"
	"path"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed fileicons/*.svg fileicons/index.json
var fileIconFS embed.FS

type fileIconIndex struct {
	Names      map[string]string    `json:"names"`
	Extensions map[string]string    `json:"extensions"`
	Colors     map[string][2]string `json:"colors"`
}

type fileIcon struct {
	svg   *ui.SVG
	color s.Color
}

var (
	fileIconIdx = sync.OnceValue(func() (idx fileIconIndex) {
		if data, err := fileIconFS.ReadFile("fileicons/index.json"); err == nil {
			_ = json.Unmarshal(data, &idx)
		}
		return idx
	})
	fileIcons      iconCache[fileIcon]
	fileIconColors iconCache[s.Color]
)

func fileBaseName(filePath string) string {
	return path.Base(strings.TrimSuffix(strings.ReplaceAll(filePath, "\\", "/"), "/"))
}

func fileIconToken(name string) string {
	idx := fileIconIdx()
	lower := strings.ToLower(name)
	if tok, ok := idx.Names[lower]; ok {
		return tok
	}
	stem, _, _ := strings.Cut(lower, ".")
	switch {
	case strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile"):
		return "docker"
	case (stem == "docker-compose" || stem == "compose") && (strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")):
		return "docker"
	case strings.HasPrefix(lower, ".env."):
		return "text"
	case strings.HasPrefix(stem, "requirements") && (strings.HasSuffix(lower, ".txt") || strings.HasSuffix(lower, ".in")):
		return "python"
	case strings.HasPrefix(stem, "license") || strings.HasPrefix(stem, "licence") || stem == "copying" || stem == "notice":
		return "text"
	}
	parts := strings.Split(lower, ".")
	for i := 1; i < len(parts); i++ {
		if tok, ok := idx.Extensions[strings.Join(parts[i:], ".")]; ok {
			return tok
		}
	}
	return "default"
}

func fileIconColor(pair [2]string) s.Color {
	key := pair[0] + "|" + pair[1]
	return fileIconColors.get(key, func() s.Color {
		return s.LightDark(s.Hex(pair[0]), s.Hex(pair[1]))
	})
}

func lookupFileIcon(name string) (fileIcon, bool) {
	tok := fileIconToken(name)
	icon := fileIcons.get(tok, func() fileIcon {
		icon := fileIcon{color: s.Palette.TextMuted}
		if data, err := fileIconFS.ReadFile("fileicons/" + tok + ".svg"); err == nil {
			icon.svg, _ = ui.ParseSVG(data)
		}
		colors := fileIconIdx().Colors
		c, ok := colors[tok]
		if !ok {
			c, ok = colors["default"]
		}
		if ok {
			icon.color = fileIconColor(c)
		}
		return icon
	})
	return icon, icon.svg != nil
}

func FileIconSVG(filePath string) *ui.SVG {
	icon, _ := lookupFileIcon(fileBaseName(filePath))
	return icon.svg
}

func FileIcon(filePath string, dir bool, size float32) ui.Element {
	if dir {
		return FolderIcon(func() bool { return false }, size)
	}
	icon, ok := lookupFileIcon(fileBaseName(filePath))
	if !ok {
		return Glyph("file-code", size, s.Palette.TextMuted)
	}
	return svgIcon(icon.svg, size, icon.color)
}

func FolderIcon(open func() bool, size float32) ui.Element {
	folderSVGs := [2]*ui.SVG{lookupStaticIcon("folder"), lookupStaticIcon("folder-open")}
	shown := 0
	box := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Icon(folderSVGs[shown], r, s.Palette.TextMuted)
	})
	ui.Effect(func() {
		next := 0
		if open() {
			next = 1
		}
		if next != shown {
			shown = next
			box.Repaint()
		}
	})
	return box
}
