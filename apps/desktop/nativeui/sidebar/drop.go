package sidebar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var dropSlotOverBg = style.Palette.Accent.Alpha(0.12)

func dropSlotMotion() style.Attr {
	return style.Of(
		ui.Animate(shelfPanelTx),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	)
}

func viewDropTarget(key, icon, label string, h float32, over *ui.Signal[bool]) ui.Element {
	pick := func(on, off style.Color) func() style.Color {
		return func() style.Color {
			if over.Get() {
				return on
			}
			return off
		}
	}
	box := ui.Box().Key(key).Style(
		style.Width(style.Fill),
		style.Height(h),
		style.NoShrink(true),
		style.BorderWidth(1),
		style.BorderStyle(style.Dashed),
		style.BorderColor(pick(style.Palette.Accent, style.Palette.Border)),
	)
	return kit.DropHint(box, kit.DropHintSpec{
		Icon:     icon,
		Label:    label,
		TextSize: theme.TextSM,
		Radius:   theme.RadiusMD,
		Veil:     pick(dropSlotOverBg, style.Transparent),
		IconCol:  pick(style.Palette.Accent, style.Palette.TextMuted),
		TextCol:  pick(style.Palette.Text, style.Palette.TextMuted),
	})
}

func viewPinSlot(st *State, hub *session.Hub, mode string) {
	over := ui.NewSignal(false)
	tint := func() style.Color {
		if over.Get() {
			return style.Palette.Accent
		}
		return style.Palette.TextMuted
	}
	slotH := float32(rowHeight)
	if mode == "inbox" {
		slotH = 54
	}
	ui.Column().Key("pin-drop-slot").Label(locales.SidebarPinned()).Style(
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Padding(0, 0, listRowGap, 0),
		style.Gap(listRowGap),
		dropSlotMotion(),
	).OnDragOver(func(_ any, in bool) { over.Set(in) }).
		OnDrop(func(_ any, _ ui.Point) { st.dropOnPinSlot(hub) }).
		Children(func() {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Height(rowHeight),
				style.Padding(0, theme.Space2, 0, theme.Space2),
				style.Gap(theme.Space2),
				style.Align(style.Center),
			).Children(func() {
				theme.StaticIconFunc("pin", theme.IconMD, tint).Style(theme.TextIcon(theme.TextSM))
				ui.Text(locales.SidebarPinned()).Style(
					theme.Text(theme.TextSM),
					style.FontWeight(theme.WeightMedium),
					style.TextColor(tint),
					style.MaxLines(1),
				)
			})
			viewDropTarget("pin-drop-target", "pin", locales.SidebarDropToPin(), slotH, over)
		})
}

func viewArchiveSlot(st *State, hub *session.Hub) {
	over := ui.NewSignal(false)
	viewDropTarget("archive-drop-target", "archive", locales.SidebarDropToArchive(), rowHeight, over).
		Label(locales.SidebarSettle()).
		Style(dropSlotMotion()).
		OnDragOver(func(_ any, in bool) { over.Set(in) }).
		OnDrop(func(_ any, _ ui.Point) { st.dropOnArchiveSlot(hub) })
}
