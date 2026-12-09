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
