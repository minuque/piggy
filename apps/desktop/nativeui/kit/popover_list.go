package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func PopoverSearch(query *ui.Signal[string], placeholder, label, key string) ui.Element {
	return ui.SearchField(query).
		Placeholder(placeholder).
		Label(label).
		Key(key).
		Style(
			s.Width(s.Fill),
			s.MinHeight(theme.ControlXL),
			s.Padding(theme.Space2, theme.Space7, theme.Space2, theme.Space8),
			s.Radius(0),
			s.Background(s.Transparent),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.Border)),
			s.Focused(s.BorderColor(s.Palette.Border)),
			theme.Text(theme.TextMD),
		).AutoFocus()
}

func PopoverList(maxHeight float32, rows func()) {
	ScrollFadeY(maxHeight, theme.SurfaceCard, func() {
		PopoverSection(func() { ui.Dynamic(rows) })
	})
}

func PopoverSection(rows func()) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(theme.PopoverInset), s.Gap(theme.SpaceHalf)).Children(rows)
}

func PopoverRow() s.Attr {
	return s.Of(
		s.Width(s.Fill),
		s.Radius(theme.RadiusPopoverRow),
		s.Gap(theme.Space2),
		s.Align(s.Center),
	)
}

func PopoverActionRow(key, icon, label string, onClick func()) {
	row := ui.ButtonBase().Key(key).Label(label).Style(
		PopoverRow(),
		s.Height(theme.ControlLG),
		s.Padding(0, theme.Space2),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick)
	row.Children(func() {
		theme.StaticIcon(icon, theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		ui.Text(label).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	})
}

const checkBadge = 12

func CheckedIcon(checked func() bool, icon func()) {
	ui.Box().Style(s.Position(s.Relative), s.NoShrink(true)).Children(func() {
		icon()
		ui.Show(checked, func() {
			ui.Row().Style(
				s.Position(s.Absolute),
				s.Right(-5),
				s.Bottom(-4),
				s.Width(checkBadge),
				s.Height(checkBadge),
				s.Radius(theme.RadiusFull),
				s.Background(s.Palette.Accent),
				s.Justify(s.Center),
				s.Align(s.Center),
			).Children(func() {
				theme.StaticIcon("check", theme.IconSM, s.Palette.AccentText)
			})
		})
	})
}
