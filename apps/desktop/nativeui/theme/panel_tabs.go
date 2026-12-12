package theme

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
					bg = SelectedBg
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
					s.Hover(s.Background(HoverBg)),
				)
				tab.Children(func() {
					sp.Content(item, active)
					closeBtn := tabs.CloseButton().Key(sp.Key+"-close:"+id).Style(
						s.Width(16),
						s.Height(16),
						s.Radius(4),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(DangerSolid)),
						s.Pressed(s.Background(DangerSolid)),
					)
					closeBtn.Children(func() {
						StillGlyphFor(closeBtn, "x", 10, s.Palette.TextMuted, s.Palette.AccentText)
					})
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
