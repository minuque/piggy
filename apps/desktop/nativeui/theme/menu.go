package theme

import (
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var menuIcons sync.Map

func MenuIcon(name string) ui.MenuIcon {
	if v, ok := menuIcons.Load(name); ok {
		return v.(ui.MenuIcon)
	}
	ic, err := mygo.NewMenuIconSVG(lookupStaticIcon(name), true)
	if err != nil {
		return nil
	}
	menuIcons.Store(name, ic)
	return ic
}

func StyleMenu(m *ui.Menu) {
	m.Style(style.Radius(9), style.Background(SurfaceCard), style.MinWidth(180))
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

func DangerItem(m *ui.Menu, label, icon string, onClick func()) *ui.MenuItem {
	it := m.Item(label).Icon(menuSpacerIcon()).Danger().OnClick(onClick)
	it.Content(func(x ui.MenuItemContent) {
		hi := x.Highlighted
		col := func() style.Color {
			switch {
			case x.Disabled:
				return style.Palette.TextMuted
			case hi.Get():
				return style.Palette.AccentText
			default:
				return DangerSolid
			}
		}
		row := ui.Row().Style(style.Dynamic(func() style.Attr {
			bg := style.Transparent
			if hi.Get() && !x.Disabled {
				bg = DangerSolid
			}
			return style.Of(
				style.Background(bg),
				style.Radius(5),
				style.Margin(-4, -8, -4, -32),
				style.Padding(4, 8),
				style.Gap(8),
				style.Align(style.Center),
			)
		}))
		row.Children(func() {
			GlyphForFunc(row, func() string { return icon }, 16, col)
			ui.Text(label).Style(style.Dynamic(func() style.Attr {
				return style.TextColor(col())
			}))
		})
	})
	return it
}
