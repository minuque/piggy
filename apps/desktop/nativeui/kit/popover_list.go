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

func PopoverFooterAction(key, icon, label string, onClick func()) {
	ui.Divider()
	PopoverSection(func() {
		ui.ButtonBase().Key(key).Label(label).Style(
			PopoverRow(),
			s.Height(theme.ControlLG),
			s.Padding(0, theme.Space2),
			s.Cursor(s.CursorPointer),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
		).OnClick(onClick).Children(func() {
			theme.StaticIcon(icon, theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
			ui.Text(label).Style(theme.Text(theme.TextMD))
		})
	})
}
