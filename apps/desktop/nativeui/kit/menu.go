package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	m.Style(menuSurface(), style.MinWidth(180), style.Gap(theme.SpaceHalf)).ItemStyle(style.Radius(theme.RadiusMD))
}

var menuSpacerPNG = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
	0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB6, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
	0x42, 0x60, 0x82,
}

var menuSpacerIcon = sync.OnceValue(func() ui.MenuIcon {
	ic, err := mygo.NewMenuIcon(menuSpacerPNG, true)
	if err != nil {
		return nil
	}
	return ic
})

func MenuItem(m *ui.Menu, label, icon string, onClick func()) *ui.MenuItem {
	return menuItem(m, label, icon, false, onClick)
}

func DangerItem(m *ui.Menu, label, icon string, onClick func()) *ui.MenuItem {
	return menuItem(m, label, icon, true, onClick)
}

func menuItem(m *ui.Menu, label, icon string, danger bool, onClick func()) *ui.MenuItem {
	it := m.Item(label).Icon(menuSpacerIcon()).OnClick(onClick)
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
			if x.Highlighted.Get() && !x.Disabled {
				bg = theme.SelectedBg
				if danger {
					bg = theme.SurfaceCard.Mix(theme.DangerSolid, 0.14)
				}
			}
			return style.Of(
				style.Background(bg),
				style.Radius(theme.RadiusSM),
				style.Margin(-theme.Space1, -theme.Space2, -theme.Space1, -theme.Space8),
				style.Padding(theme.Space1, theme.Space2),
				style.Gap(theme.Space2),
				style.Align(style.Center),
			)
		}))
		row.Children(func() {
			if icon == "" {
				ui.Box().Style(theme.TextIcon(theme.TextLG), style.NoShrink(true))
			} else {
				theme.GlyphForFunc(row, func() string { return icon }, theme.IconMD, iconCol).Style(theme.TextIcon(theme.TextLG))
			}
			ui.Text(label).Style(style.Dynamic(func() style.Attr {
				return style.TextColor(textCol())
			}))
		})
	})
	return it
}
