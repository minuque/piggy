package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func PinButton(key, label string, side float32, pinned bool, onClick func()) {
	rest := s.Palette.TextMuted
	if pinned {
		rest = theme.AccentInk
	}
	pinButton(key, label, side, pinned, rest, onClick)
}

func UnpinButton(key, label string, side float32, onClick func()) {
	pinButton(key, label, side, true, s.Palette.TextMuted, onClick)
}

func pinButton(key, label string, side float32, pinned bool, rest s.Color, onClick func()) {
	hovered := ui.NewSignal(false)
	btn := SquareButton(label, side).Key(key).Tooltip("").Style(s.Hover(s.Background(s.Palette.Border))).OnClick(onClick)
	btn.OnHover(hovered.Set)
	btn.Children(func() {
		ui.Show(func() bool { return pinned && hovered.Get() }, func() {
			theme.StaticIcon("pin-off", theme.IconMD, s.Palette.Text)
		}, func() {
			theme.StaticIconFunc("pin", theme.IconMD, func() s.Color {
				if hovered.Get() {
					return s.Palette.Text
				}
				return rest
			})
		})
	})
}
