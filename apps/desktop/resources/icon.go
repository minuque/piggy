package resources

import (
	"bytes"
	"image/png"
	"sync"

	_ "embed"

	"github.com/egoist/mygo/ui"
)

//go:embed icon.svg
var IconSVG []byte

var (
	appIconPNGOnce sync.Once
	appIconPNG     []byte
)

func AppIconPNG() []byte {
	appIconPNGOnce.Do(func() {
		svg, err := ui.ParseSVG(IconSVG)
		if err != nil {
			return
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, svg.Image(512, 512, nil)); err != nil {
			return
		}
		appIconPNG = buf.Bytes()
	})
	return appIconPNG
}
