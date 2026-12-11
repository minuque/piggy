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
	fileIconOnce  sync.Once
	fileIconIdx   fileIconIndex
	fileIconMu    sync.Mutex
	fileIconCache = map[string]fileIcon{}
)

func fileIconToken(name string) string {
	fileIconOnce.Do(func() {
		data, err := fileIconFS.ReadFile("fileicons/index.json")
		if err == nil {
			_ = json.Unmarshal(data, &fileIconIdx)
		}
	})
	lower := strings.ToLower(name)
	if tok, ok := fileIconIdx.Names[lower]; ok {
		return tok
	}
	parts := strings.Split(lower, ".")
	for i := 1; i < len(parts); i++ {
		if tok, ok := fileIconIdx.Extensions[strings.Join(parts[i:], ".")]; ok {
			return tok
		}
	}
	return "default"
}

func lookupFileIcon(name string) (fileIcon, bool) {
	tok := fileIconToken(name)
	fileIconMu.Lock()
	defer fileIconMu.Unlock()
	if icon, ok := fileIconCache[tok]; ok {
		return icon, icon.svg != nil
	}
	icon := fileIcon{color: s.Palette.TextMuted}
	if data, err := fileIconFS.ReadFile("fileicons/" + tok + ".svg"); err == nil {
		icon.svg, _ = ui.ParseSVG(data)
	}
	if c, ok := fileIconIdx.Colors[tok]; ok {
		icon.color = s.LightDark(s.Hex(c[0]), s.Hex(c[1]))
	} else if c, ok := fileIconIdx.Colors["default"]; ok {
		icon.color = s.LightDark(s.Hex(c[0]), s.Hex(c[1]))
	}
	fileIconCache[tok] = icon
	return icon, icon.svg != nil
}

func FileIconSVG(filePath string) *ui.SVG {
	icon, _ := lookupFileIcon(path.Base(strings.TrimSuffix(strings.ReplaceAll(filePath, "\\", "/"), "/")))
	return icon.svg
}

func FileIcon(filePath string, dir bool, size float32) ui.Element {
	if dir {
		return FolderIcon(func() bool { return false }, size)
	}
	icon, ok := lookupFileIcon(path.Base(strings.TrimSuffix(filePath, "/")))
	if !ok {
		return Glyph("file-code", size, s.Palette.TextMuted)
	}
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Icon(icon.svg, r, icon.color)
	})
}

const (
	folderClosedSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M1 4a2 2 0 0 1 2-2h2.59a1.5 1.5 0 0 1 1.06.44L7.8 3.6a1.5 1.5 0 0 0 1.06.44H13a2 2 0 0 1 2 2V12a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2z"/></svg>`
	folderOpenSVG   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" opacity=".5" d="M1 4a2 2 0 0 1 2-2h2.59a1.5 1.5 0 0 1 1.06.44L7.8 3.6a1.5 1.5 0 0 0 1.06.44H13a2 2 0 0 1 2 2V12a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2z"/><path fill="currentColor" d="M2.6 7.04A1.5 1.5 0 0 1 4.04 6h10.4a1 1 0 0 1 .96 1.28l-1.6 5.47A1.75 1.75 0 0 1 12.12 14H2.5a1 1 0 0 1-.96-1.28z"/></svg>`
)

var (
	folderSVGOnce sync.Once
	folderSVGs    [2]*ui.SVG
)

func FolderIcon(open func() bool, size float32) ui.Element {
	folderSVGOnce.Do(func() {
		folderSVGs[0], _ = ui.ParseSVG([]byte(folderClosedSVG))
		folderSVGs[1], _ = ui.ParseSVG([]byte(folderOpenSVG))
	})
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
