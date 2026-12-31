package boardpanel

import (
	"embed"
	"io/fs"
	"sync"

	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
)

//go:embed fonts
var fontFiles embed.FS

var fonts = sync.OnceValue(func() *boarddraw.Fonts {
	files, err := fs.Sub(fontFiles, "fonts")
	if err != nil {
		panic(err)
	}
	return boarddraw.NewFonts(files)
})
