package kit

import "github.com/egoist/mygo/ui"

var openModals = map[*ui.Context]int{}

func trackModal() {
	c := ui.Current()
	openModals[c]++
	ui.OnCleanup(func() {
		openModals[c]--
		if openModals[c] == 0 {
			delete(openModals, c)
		}
	})
}

func modalOpen() bool { return openModals[ui.Current()] > 0 }

func Dialog(open *ui.Signal[bool], fn func(panel ui.Element)) {
	ui.Dialog(open, func(panel ui.Element) {
		trackModal()
		fn(panel)
	})
}

func DialogBase(open *ui.Signal[bool], fn func(backdrop, panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		trackModal()
		fn(backdrop, panel)
	})
}

func DialogFor[T comparable](item *ui.Signal[T], fn func(v T, panel ui.Element)) {
	ui.DialogFor(item, func(v T, panel ui.Element) {
		trackModal()
		fn(v, panel)
	})
}
