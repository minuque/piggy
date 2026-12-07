package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type WindowActions struct {
	Minimize       func()
	ToggleMaximize func()
	Close          func()
}

func WindowControls(w *WindowActions) {
	if w == nil {
		return
	}
	ui.Toolbar(func() {
		IconButton("minus", "最小化").Key("window-minimize").OnClick(func() {
			w.Minimize()
		})
		IconButton("square", "最大化").Key("window-maximize").OnClick(func() {
			w.ToggleMaximize()
		})
		IconButton("x", "关闭窗口").Key("window-close").OnClick(func() {
			w.Close()
		})
	}).Label("窗口").Style(s.Padding(0), s.NoShrink(true))
}
