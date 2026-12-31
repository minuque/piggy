package kit

import (
	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const LoaderFrameRate = 30

func Spinner(size float32, col s.Color) ui.Element {
	return loading.Ring(loading.Options{Size: size, Color: col, FrameRate: LoaderFrameRate})
}
