package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

type WindowActions struct {
	AlwaysOnTop       *ui.Signal[bool]
	SetAlwaysOnTop    func(bool)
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
	if w.AlwaysOnTop == nil && !w.ShowFrameControls && between == nil {
		return
	}
	ui.Toolbar(func() {
		if w.AlwaysOnTop != nil {
			windowPinButton(w)
		}
		if between != nil {
			between()
		}
		if w.ShowFrameControls && (w.AlwaysOnTop != nil || between != nil) {
			ui.Divider().Style(
				s.Width(1),
				s.Height(16),
				s.AlignSelf(s.Center),
				s.Margin(0, 2),
			)
		}
		if w.ShowFrameControls {
			windowFrameButtons(w)
		}
	}).Label(locales.WindowControls()).Style(s.Padding(0), s.NoShrink(true))
}

func windowPinButton(w *WindowActions) {
	pinLabel := func() string {
		if w.AlwaysOnTop.Get() {
			return locales.WindowUnpin()
		}
		return locales.WindowPin()
	}
	pinBtn := ui.Toggle(w.AlwaysOnTop, "").
		Key("window-pin").
		Label(pinLabel).
		Tooltip(pinLabel).
		Style(
			s.Padding(iconButtonPad),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Checked(s.Background(SelectedBg)),
		).
		OnChange(func() {
			if w.SetAlwaysOnTop != nil {
				w.SetAlwaysOnTop(w.AlwaysOnTop.Peek())
			}
		})
	pinBtn.Children(func() {
		glyphDynamic(
			func() string { return "pin" },
			18,
			func() s.Color {
				if w.AlwaysOnTop.Get() {
					return s.Palette.Accent
				}
				return s.Palette.TextMuted
			},
			func() s.Color {
				if w.AlwaysOnTop.Get() {
					return s.Palette.Accent
				}
				return s.Palette.Text
			},
			&pinBtn,
		)
	})
}

func windowFrameButtons(w *WindowActions) {
	IconButton("minus", locales.WindowMinimize()).Key("window-minimize").OnClick(func() {
		if w.Minimize != nil {
			w.Minimize()
		}
	})
	IconButton("square", locales.WindowMaximize()).Key("window-maximize").OnClick(func() {
		if w.ToggleMaximize != nil {
			w.ToggleMaximize()
		}
	})
	closeBtn := ui.Button("").
		Key("window-close").
		Label(locales.WindowClose()).
		Tooltip(locales.WindowClose()).
		Style(
			s.Padding(iconButtonPad),
			s.Hover(s.Background(DangerSolid)),
			s.Pressed(s.Background(DangerSolid)),
		).
		OnClick(func() {
			if w.RequestClose != nil {
				w.RequestClose()
			}
		})
	closeBtn.Children(func() {
		StillGlyphFor(closeBtn, "x", 18, s.Palette.TextMuted, s.Palette.AccentText)
	})
}
