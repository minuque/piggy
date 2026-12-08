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

func FileIcon(filePath string, dir bool, size float32) ui.Element {
	if dir {
		return Glyph("folder", size, s.Palette.TextMuted)
	}
	icon, ok := lookupFileIcon(path.Base(strings.TrimSuffix(filePath, "/")))
	if !ok {
		return Glyph("file-code", size, s.Palette.TextMuted)
	}
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Icon(icon.svg, r, icon.color)
	})
}
