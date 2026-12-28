package kit

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	RefIconEms   = 0.95
	RefGapEms    = 0.22
	RefMiddleEms = 0.35
)

var refIcons = map[string]string{
	"file":       "file-code",
	"dir":        "folder",
	"attachment": "paperclip",
	"session":    "message-square",
	"terminal":   "terminal",
	"browser":    "globe",
	"board":      "palette",
	"code":       "code",
	"commit":     "git-compare",
	"reply":      "quote",
}

func RefIcon(kind, filePath string) *ui.SVG {
	if filePath != "" && (kind == "file" || kind == "attachment") {
		if svg := theme.FileIconSVG(filePath); svg != nil {
			return svg
		}
	}
	name := refIcons[kind]
	if name == "" {
		return nil
	}
	if kind == "reply" {
		return theme.StaticSVG(name)
	}
	return theme.GlyphSVG(name)
}
