package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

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

type DialogSize uint8

const (
	DialogLarge DialogSize = iota
	DialogMedium
	DialogSmall
)

const DialogHeaderHeight = theme.ControlXL + theme.Space3

func dialogFrame(size DialogSize) style.Attr {
	width, height, background := float32(440), style.Auto, theme.SurfaceCard
	switch size {
	case DialogLarge:
		width, height, background = 1200, style.Px(800), style.Palette.Background
	case DialogMedium:
		width, height, background = 760, style.Px(500), style.Palette.Background
	}
	return style.Of(
		style.Width(width),
		style.Height(height),
		style.MaxWidth(style.Percent(100)),
		style.MaxHeight(style.Percent(100)),
		style.Padding(0),
		style.Gap(0),
		theme.DialogSurface(),
		style.Background(background),
		DialogPanelMotion(),
	)
}

func Dialog(open *ui.Signal[bool], size DialogSize, fn func(panel ui.Element)) {
	ui.Dialog(open, func(panel ui.Element) {
		trackModal()
		panel.Style(dialogFrame(size))
		fn(panel)
	})
}

func DialogBase(open *ui.Signal[bool], fn func(backdrop, panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		trackModal()
		fn(backdrop, panel)
	})
}

func DialogFor[T comparable](item *ui.Signal[T], size DialogSize, fn func(v T, panel ui.Element)) {
	ui.DialogFor(item, func(v T, panel ui.Element) {
		trackModal()
		panel.Style(dialogFrame(size))
		fn(v, panel)
	})
}

func DialogHeaderFrame() style.Attr {
	return style.Of(
		style.Width(style.Fill),
		style.Height(DialogHeaderHeight),
		style.NoShrink(true),
		style.Padding(0, theme.Space3, 0, theme.Space4),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.BorderWidth(0, 0, 1, 0),
		style.BorderColor(style.Palette.Border),
	)
}

func DialogHeader(closeKey string, onClose func(), children func()) {
	ui.Row().Style(DialogHeaderFrame()).Children(func() {
		children()
		theme.CloseButton(locales.CommonClose()).Key(closeKey).OnClick(onClose)
	})
}

func DialogTitle[T ui.StringValue](title T) ui.Element {
	return ui.Text(title).Style(
		theme.Text(theme.TextLG),
		style.FontWeight(theme.WeightSemibold),
		style.TextColor(style.Palette.Text),
		style.MinWidth(0),
		style.SingleLine(true),
	)
}

func DialogFooterFrame() style.Attr {
	return style.Of(
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Gap(theme.Space2),
		style.Wrap(true),
		style.Align(style.Center),
		style.Justify(style.End),
		style.Padding(theme.Space3, theme.Space4),
		style.Background(theme.SubtleBg),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSubtle),
	)
}
