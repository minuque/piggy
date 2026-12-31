package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TextInput(value *ui.Signal[string]) *ui.TextInputElement {
	field := ui.TextInput(value)
	field.Style(theme.Field())
	return field
}

func TextArea(value *ui.Signal[string]) *ui.TextAreaElement {
	field := ui.TextArea(value)
	field.Style(theme.Field())
	return field
}

func Select(selected *ui.Signal[string], options []string) ui.Element {
	sel := ui.SelectBase(selected)
	sel.Popup(func(panel ui.Element) {
		panel.Style(OptionPanel(), s.Overflow(s.Scroll), s.MaxHeight(OptionListHeight))
		for _, option := range options {
			item := sel.Item(option).Label(option).Style(OptionRow(), s.Focused(s.Background(theme.SelectedBg)))
			item.Children(func() { OptionContent(option, func() bool { return selected.Get() == option }) })
		}
	})
	return sel.Trigger.Value(selected).Style(
		SelectLook(),
	).Children(func() {
		CutTip(ui.Text(selected).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
		SelectChevron()
	})
}

func SelectChevron() {
	theme.StaticIcon("chevron-down", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
}

func SelectLook() s.Attr {
	return s.Of(
		theme.Field(),
		s.BorderWidth(1),
		s.Radius(theme.RadiusMD),
		s.MinWidth(140),
		s.MinHeight(theme.ControlLG),
		s.Padding(theme.Space1, theme.Space3),
		s.Gap(theme.Space2),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.NoShrink(true),
	)
}

const OptionListHeight = 280

func OptionPanel() s.Attr {
	return s.Of(menuSurface(), s.Padding(theme.PopoverInset), s.Gap(theme.SpaceHalf))
}

func OptionRow() s.Attr {
	return s.Of(
		s.Width(s.Fill),
		s.MinHeight(theme.ControlMD),
		s.Padding(theme.Space1, theme.Space2),
		s.Radius(theme.RadiusSM),
		s.Gap(theme.Space2),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.NoShrink(true),
	)
}

func OptionContent(label string, chosen func() bool, look ...s.Attr) {
	CutTip(ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0)).Style(look...))
	ui.Show(chosen, func() {
		theme.StaticIcon("check", theme.IconMD, s.Palette.Text).Style(theme.TextIcon(theme.TextMD))
	})
}
