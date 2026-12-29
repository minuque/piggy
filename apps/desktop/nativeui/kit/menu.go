package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func menuSurface() style.Attr {
	return style.Of(
		style.Radius(theme.RadiusLG),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Shadow(theme.ShadowPopover),
	)
}

func StyleMenu(m *ui.Menu) {
	m.Style(menuSurface(), style.MinWidth(0), style.Gap(theme.SpaceHalf)).ItemStyle(style.Radius(theme.RadiusSM))
}

func MenuItem(m *ui.Menu, label, icon string, onClick func()) *ui.MenuItem {
	return menuItem(m, label, icon, false, onClick)
}

func DangerItem(m *ui.Menu, label, icon string, onClick func()) *ui.MenuItem {
	return menuItem(m, label, icon, true, onClick)
}

func menuItem(m *ui.Menu, label, icon string, danger bool, onClick func()) *ui.MenuItem {
	it := m.Item(label).OnClick(onClick)
	if danger {
		it.Danger()
	}
	it.Content(func(x ui.MenuItemContent) {
		iconCol := func() style.Color {
			switch {
			case x.Disabled:
				return style.Palette.TextMuted
			case danger:
				return style.Palette.Danger
			case x.Highlighted.Get():
				return style.Palette.Text
			default:
				return style.Palette.TextMuted
			}
		}
		textCol := func() style.Color {
			switch {
			case x.Disabled:
				return style.Palette.TextMuted
			case danger:
				return style.Palette.Danger
			default:
				return style.Palette.Text
			}
		}
		row := ui.Row().Style(style.Dynamic(func() style.Attr {
			bg := style.Transparent
			if danger && x.Highlighted.Get() && !x.Disabled {
				bg = theme.MenuDangerBg()
			}
			return style.Of(
				style.Background(bg),
				style.Radius(theme.RadiusSM),
				style.Margin(-theme.Space1, -theme.Space2),
				style.Padding(theme.Space1, theme.Space2),
				style.Gap(theme.Space2),
				style.Align(style.Center),
			)
		}))
		row.Children(func() {
			if icon == "" {
				ui.Box().Style(theme.GlyphTextIcon(theme.TextLG), style.NoShrink(true))
			} else {
				theme.GlyphForFunc(row, func() string { return icon }, theme.IconLG, iconCol).Style(theme.GlyphTextIcon(theme.TextLG))
			}
			ui.Text(label).Style(style.Dynamic(func() style.Attr {
				return style.TextColor(textCol())
			}))
		})
	})
	return it
}
