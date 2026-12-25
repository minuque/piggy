package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type WindowActions struct {
	ShowFrameControls bool
	Minimize          func()
	ToggleMaximize    func()
	RequestClose      func()
}

func WindowControls(w *WindowActions) {
	WindowControlsWith(w, nil)
}

func WindowControlsWith(w *WindowActions, between func()) {
	if w == nil {
		return
	}
	if !w.ShowFrameControls && between == nil {
		return
	}
	ui.Toolbar(func() {
		if between != nil {
			between()
		}
		if w.ShowFrameControls && between != nil {
			ui.Divider().Style(
				s.Width(1),
				s.Height(16),
				s.AlignSelf(s.Center),
				s.Margin(0, theme.SpaceHalf),
			)
		}
		if w.ShowFrameControls {
			windowFrameButtons(w)
		}
	}).Label(locales.WindowControls()).Style(s.Padding(0), s.NoShrink(true))
}

func windowFrameButtons(w *WindowActions) {
	theme.IconButton("minus", locales.WindowMinimize()).Key("window-minimize").OnClick(func() {
		if w.Minimize != nil {
			w.Minimize()
		}
	})
	theme.IconButton("square", locales.WindowMaximize()).Key("window-maximize").OnClick(func() {
		if w.ToggleMaximize != nil {
			w.ToggleMaximize()
		}
	}).MaximizeButton()
	theme.CloseButton(locales.WindowClose()).Key("window-close").OnClick(func() {
		if w.RequestClose != nil {
			w.RequestClose()
		}
	})
}
