package sidebar

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type navEntry struct {
	key     string
	icon    string
	title   string
	label   func() string
	active  func() bool
	onClick func()
	counts  func()
}

func viewNavEntry(ts *theme.ThemeState, st *State, entry navEntry) ui.Element {
	hovered := ui.NewSignal(false)
	textColor := func() style.Color {
		if entry.active() || hovered.Get() {
			return style.Palette.Text
		}
		return style.Palette.TextMuted
	}
	row := ui.ButtonBase().Key(entry.key).Label(entry.label).Style(
		style.Width(style.Fill),
		style.Height(theme.ControlLG),
		style.Padding(0, theme.Space2),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.Radius(theme.RadiusMD),
		style.NoShrink(true),
		style.Cursor(style.CursorPointer),
		theme.SidebarHover(st.glass),
		style.Background(func() style.Color {
			if entry.active() {
				return theme.SidebarRaisedBg(st.glass())
			}
			return style.Transparent
		}),
		theme.RaisedLift(entry.active),
	).OnClick(entry.onClick)
	theme.OnHover(row, hovered.Set)
	icon := func() string { return entry.icon }
	return row.Children(func() {
		theme.GlyphForFunc(row, icon, theme.IconMD, textColor).Style(theme.InlineIcon(func() float32 { return bodyFontSize(ts) }))
		ui.Text(entry.title).Style(
			style.FontSize(func() float32 { return bodyFontSize(ts) }),
			style.FontWeight(theme.WeightMedium),
			style.TextColor(textColor),
			style.SingleLine(true),
			style.Grow(1),
		)
		entry.counts()
	})
}

func viewNavCount(ts *theme.ThemeState, icon string, color style.Color, count int) {
	ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		statusIconView(ts, icon, color)
		if count > 0 {
			ui.Text(strconv.Itoa(count)).Style(
				style.FontSize(func() float32 { return statusFontSize(ts) }),
				style.FontWeight(theme.WeightMedium),
				style.FontFeatures("tnum"),
				style.TextColor(color),
			)
		}
	})
}
