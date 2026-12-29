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
	Tip      func(T) string
	Active   func() string
	OnSelect func(T)
	OnClose  func(T)
	OnMove   func(from, to int)
	Content  func(item T, active bool)
	Menu     func(item T, m *ui.Menu)
	Drags    *CiteDrags
	Cite     func(item T) *CiteDrag
	FadeBg   func() s.Color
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
	off := ui.NewSignal(float32(0))
	contentW := ui.NewSignal(float32(0))
	frame := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center))
	frameW := frame.Size()
	frame.Children(func() {
		overflow := func() bool { return contentW.Get() > frameW.Get().Width+0.5 }
		var view ui.Element
		var viewW ui.Reader[ui.Size]
		maxOff := func() float32 { return max(0, contentW.Get()-viewW.Get().Width) }
		scrollTo := func(x float32) bool {
			x = min(max(x, 0), maxOff())
			if x == off.Peek() {
				return false
			}
			off.Set(x)
			view.ScrollTo(x, 0)
			return true
		}
		page := func(dir float32) func() { return func() { scrollTo(off.Peek() + dir*viewW.Peek().Width*0.8) } }
		tabsArrow(overflow, "chevron-left", locales.TabsScrollBack(), func() bool { return off.Get() <= 0.5 }, page(-1))
		fadeBg := sp.FadeBg
		if fadeBg == nil {
			fadeBg = func() s.Color { return s.Palette.Background }
		}
		ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			view = ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Overflow(s.ScrollX)).Scrollbars(false)
			viewW = view.Size()
			ui.Watch(maxOff, func(m, _ float32) {
				if off.Peek() > m {
					scrollTo(m)
				}
			})
			view.OnScroll(func(ev ui.ScrollEvent) bool {
				if maxOff() <= 0 {
					return false
				}
				d := ev.DX
				if d == 0 {
					d = ev.DY
				}
				scrollTo(off.Peek() + d)
				return true
			})
			view.Children(func() { panelTabList(sp, view, off, contentW, scrollTo) })
			ui.Show(func() bool { return overflow() && off.Get() > 0.5 }, func() {
				ui.Box().PassThrough(true).Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Bottom(0),
					s.Left(0),
					s.Width(theme.Space6),
					s.Dynamic(func() s.Attr {
						bg := fadeBg()
						return ui.GradientFill(ui.LinearGradient{Angle: 90, From: bg, To: bg.Alpha(0)})
					}),
				)
			})
			ui.Show(func() bool { return overflow() && off.Get() < maxOff()-0.5 }, func() {
				ui.Box().PassThrough(true).Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Bottom(0),
					s.Right(0),
					s.Width(theme.Space6),
					s.Dynamic(func() s.Attr {
						bg := fadeBg()
						return ui.GradientFill(ui.LinearGradient{Angle: 90, From: bg.Alpha(0), To: bg})
					}),
				)
			})
		})
		tabsArrow(overflow, "chevron-right", locales.TabsScrollForward(), func() bool { return off.Get() >= maxOff()-0.5 }, page(1))
	})
}

func tabsArrow(show func() bool, icon, label string, atEnd func() bool, onClick func()) {
	ui.Show(show, func() {
		btn := ui.ButtonBase().Label(label).Disabled(atEnd).
			Style(s.Width(20), s.Height(theme.ControlSM), s.Padding(0), s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer)).
			OnClick(onClick)
		btn.Children(func() { theme.MutedGlyphFor(btn, icon, theme.IconMD) })
	})
}

func panelTabList[T any](sp PanelTabsSpec[T], view ui.Element, off, contentW *ui.Signal[float32], scrollTo func(float32) bool) {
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
			Style(s.Direction(s.Horizontal), s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).
			OnChange(func() { pick(sel.Peek()) })
		if sp.OnMove != nil {
			tabs.Reorder(sp.OnMove)
		}
		tabs.OnClose(func(i int) {
			if i >= 0 && i < len(items) {
				sp.OnClose(items[i])
			}
		})
		var activeTab *ui.Element
		tabs.List.Children(func() {
			for _, item := range items {
				id := sp.ID(item)
				active := id == activeID
				bg := s.Transparent
				if active {
					bg = theme.RaisedBg
				}
				tab := tabs.Tab().Key(sp.Key+":"+id).Label(sp.Title(item)).Style(
					s.Height(theme.ControlSM),
					s.Padding(0, theme.Space2, 0, theme.Space2),
					s.Radius(theme.RadiusSM),
					s.Gap(theme.Space1),
					s.Align(s.Center),
					s.NoShrink(true),
					s.Cursor(s.CursorPointer),
					s.Background(bg),
					theme.RaisedHover(func() bool { return active }),
					theme.RaisedLift(func() bool { return active }),
				)
				if sp.Tip != nil {
					if tip := sp.Tip(item); tip != "" {
						tab.Tooltip(tip)
					}
				}
				if sp.OnMove != nil {
					theme.DragLift(tab, theme.RadiusSM)
				}
				if sp.Cite != nil {
					sp.Drags.Follow(tab, func() *CiteDrag { return sp.Cite(item) })
				}
				if active {
					activeTab = &tab
				}
				tab.ContextMenu(func(m *ui.Menu) { panelTabMenu(sp, item, m) })
				tab.Children(func() {
					sp.Content(item, active)
					theme.AsCloseButton(tabs.CloseButton().Key(sp.Key+"-close:"+id).Style(s.Width(16), s.Height(16), s.Radius(theme.RadiusXS)), theme.IconMD)
				})
			}
		})
		listSize := tabs.List.Size()
		ui.Watch(listSize.Get, func(sz, _ ui.Size) {
			contentW.Set(sz.Width)
			if activeTab == nil {
				return
			}
			b, lb := activeTab.Bounds(), tabs.List.Bounds()
			x, vw, o := b.X-lb.X, view.Bounds().W, off.Peek()
			switch {
			case x < o:
				scrollTo(x)
			case x+b.W > o+vw:
				scrollTo(x + b.W - vw)
			}
		})
	})
}

func panelTabTitleAttrs(active bool) []s.Attr {
	weight, col := theme.WeightRegular, s.Palette.TextMuted
	if active {
		weight, col = theme.WeightMedium, s.Palette.Text
	}
	return []s.Attr{theme.Text(theme.TextSM), s.FontWeight(weight), s.TextColor(col)}
}

func PanelTabTitle(title string, active bool, maxWidth float32, attrs ...s.Attr) {
	CutTip(ui.Text(title).Style(append(append(panelTabTitleAttrs(active), s.MaxLines(1), s.MaxWidth(maxWidth)), attrs...)...))
}

func PanelTabFileTitle(name string, active bool, maxWidth float32, font func() s.Attr) {
	weight, col := theme.WeightRegular, s.Palette.TextMuted
	if active {
		weight, col = theme.WeightMedium, s.Palette.Text
	}
	MiddleText(name, FileTail(name), func() s.Attr { return s.Of(theme.TextNow(theme.TextSM), s.FontWeight(weight), font()) }, s.TextColor(col)).Style(s.Grow(0), s.MaxWidth(maxWidth))
}
