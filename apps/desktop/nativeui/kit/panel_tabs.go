package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

type PanelTabsSpec[T any] struct {
	Key      string
	Label    string
	Items    func() []T
	ID       func(T) string
	Title    func(T) string
	Active   func() string
	OnSelect func(T)
	OnClose  func(T)
	OnMove   func(from, to int)
	Content  func(item T, active bool)
	Menu     func(item T, m *ui.Menu)
}

func closeTabs[T any](sp PanelTabsSpec[T], keep T, drop func(i, at int) bool) {
	items := sp.Items()
	at := slices.IndexFunc(items, func(t T) bool { return sp.ID(t) == sp.ID(keep) })
	activeID := sp.Active()
	var active []T
	for i, t := range items {
		if !drop(i, at) {
			continue
		}
		if sp.ID(t) == activeID {
			active = append(active, t)
			continue
		}
		sp.OnClose(t)
	}
	for _, t := range active {
		sp.OnClose(t)
	}
	if len(active) > 0 && !drop(at, at) {
		sp.OnSelect(keep)
	}
}

func panelTabMenu[T any](sp PanelTabsSpec[T], item T, m *ui.Menu) {
	StyleMenu(m)
	if sp.Menu != nil {
		sp.Menu(item, m)
		m.Separator()
	}
	count := len(sp.Items())
	MenuItem(m, locales.CommonClose(), "x", func() { sp.OnClose(item) })
	MenuItem(m, locales.TabCloseOthers(), "", func() {
		closeTabs(sp, item, func(i, at int) bool { return i != at })
	}).Disabled(count < 2)
	MenuItem(m, locales.TabCloseRight(), "", func() {
		closeTabs(sp, item, func(i, at int) bool { return i > at })
	}).Disabled(slices.IndexFunc(sp.Items(), func(t T) bool { return sp.ID(t) == sp.ID(item) }) >= count-1)
	MenuItem(m, locales.TabCloseAll(), "", func() {
		closeTabs(sp, item, func(int, int) bool { return true })
	})
}

func PanelTabs[T any](sp PanelTabsSpec[T]) {
	ui.Dynamic(func() {
		items := sp.Items()
		activeID := sp.Active()
		sel := ui.NewSignal(max(0, slices.IndexFunc(items, func(t T) bool { return sp.ID(t) == activeID })))
		tabs := ui.TabsBase(sel)
		pick := func(i int) {
			if list := sp.Items(); i >= 0 && i < len(list) {
				sp.OnSelect(list[i])
			}
		}
		tabs.List.Key(sp.Key).Label(sp.Label).
			Style(s.Direction(s.Horizontal), s.Gap(4), s.Align(s.Center), s.MinWidth(0)).
			OnChange(func() { pick(sel.Peek()) })
		if sp.OnMove != nil {
			tabs.Reorder(sp.OnMove)
		}
		tabs.OnClose(func(i int) {
			if i >= 0 && i < len(items) {
				sp.OnClose(items[i])
			}
		})
		tabs.List.Children(func() {
			for _, item := range items {
				id := sp.ID(item)
				active := id == activeID
				bg := s.Transparent
				if active {
					bg = theme.RaisedBg
				}
				tab := tabs.Tab().Key(sp.Key+":"+id).Label(sp.Title(item)).Tooltip(sp.Title(item)).Style(
					s.Height(24),
					s.Padding(0, 6, 0, 8),
					s.Radius(6),
					s.Gap(5),
					s.Align(s.Center),
					s.NoShrink(true),
					s.Cursor(s.CursorPointer),
					s.Background(bg),
					theme.RaisedHover(func() bool { return active }),
					theme.RaisedLift(func() bool { return active }),
				)
				tab.ContextMenu(func(m *ui.Menu) { panelTabMenu(sp, item, m) })
				tab.Children(func() {
					sp.Content(item, active)
					theme.AsCloseButton(tabs.CloseButton().Key(sp.Key+"-close:"+id).Style(s.Width(16), s.Height(16), s.Radius(4)), 12)
				})
			}
		})
	})
}

func PanelTabTitle(title string, active bool, maxWidth float32, attrs ...s.Attr) {
	weight, col := s.Regular, s.Palette.TextMuted
	if active {
		weight, col = s.Medium, s.Palette.Text
	}
	ui.Text(title).Style(append([]s.Attr{
		s.FontSize(12),
		s.FontWeight(weight),
		s.TextColor(col),
		s.MaxLines(1),
		s.MaxWidth(maxWidth),
	}, attrs...)...)
}
