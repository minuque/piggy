package kit

import (
	"time"

	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const LoaderFrameRate = 30

const spinnerTurn = 800 * time.Millisecond

func Spinner(size float32, col s.Color) ui.Element {
	phase := time.Duration(ui.Current().Now().UnixNano()) % spinnerTurn
	return loading.Ring(loading.Options{Size: size, Color: col, Duration: spinnerTurn, FrameRate: LoaderFrameRate}).
		Style(s.Rotate(float32(phase) / float32(spinnerTurn) * 360))
}
