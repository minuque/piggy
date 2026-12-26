package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SchemeIDs struct {
	Light string
	Dark  string
}

var activeSchemes = ui.NewSignal(SchemeIDs{Light: DefaultLightScheme, Dark: DefaultDarkScheme})

func ActiveScheme(dark bool) Scheme {
	ids := activeSchemes.Get()
	if dark {
		return SchemeFor(true, ids.Dark)
	}
	return SchemeFor(false, ids.Light)
}

func ShownScheme() Scheme {
	return ActiveScheme(windowDark())
}

func windowDark() (dark bool) {
	defer func() { _ = recover() }()
	return ui.Current().Theme().Dark
}

func FrameBg() s.Color { return ShownScheme().Frame }

func SubtleBg() s.Color { return ShownScheme().Subtle }

func TerminalBg() s.Color { return ShownScheme().TerminalBg }

func MenuSelectedBg() s.Color {
	sc := ShownScheme()
	if sc.Dark {
		return sc.Popup.Mix(sc.Text, 0.08)
	}
	return sc.Popup.Mix(sc.Text, 0.061)
}

func MenuDangerBg() s.Color { return ShownScheme().Popup.Mix(DangerSolid, 0.14) }
