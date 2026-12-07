package theme

import "github.com/egoist/mygo/ui"

type WindowActions struct {
	Minimize       func()
	ToggleMaximize func()
	Close          func()
}

func WindowControls(c *ui.Context, w *WindowActions) {
	if w == nil {
		return
	}
	ui.Toolbar(c, func() {
		if IconButton(c, "minus", "最小化").Key("window-minimize").Clicked() {
			w.Minimize()
		}
		if IconButton(c, "square", "最大化").Key("window-maximize").Clicked() {
			w.ToggleMaximize()
		}
		if IconButton(c, "x", "关闭窗口").Key("window-close").Clicked() {
			w.Close()
		}
	}).Label("窗口").Padding(0).Shrink(0)
}
