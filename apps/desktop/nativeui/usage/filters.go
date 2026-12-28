package usage

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const noProjectKey = "unknown"

func projectIconSpec(hub *session.Hub, cwd string) theme.ProjectIconSpec {
	if hub == nil {
		return theme.ProjectIconSpec{}
	}
	if cwd == noProjectKey {
		cwd = ""
	}
	ic, ok := session.ProjectIconFor(hub.Prefs, cwd)
	if !ok {
		return theme.ProjectIconSpec{}
	}
	return theme.ProjectIconSpec{
		Kind:    ic.Kind,
		Glyph:   ic.Glyph,
		Color:   ic.Color,
		Emoji:   ic.Emoji,
		DataURL: ic.DataURL,
	}
}

func viewProjectFilter(ts *theme.ThemeState, st *State, hub *session.Hub) {
	open := ui.NewSignal(false)
	query := ui.NewSignal("")
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if !isOpen {
			query.Set("")
		}
	})
	currentLabel := func() string {
		val := st.Project.Get()
		if val == "" {
			return locales.UsageFilterAllProjects()
		}
		want := session.CanonicalProjectKey(val)
		if d := st.Data.Get(); d != nil {
			for _, o := range d.Projects {
				if session.CanonicalProjectKey(o.Value) == want {
					return o.Label
				}
			}
		}
		return session.ProjectName(val)
	}
	trigger := viewFilterTrigger("usage-project-filter", currentLabel, func() {
		open.Set(!open.Peek())
	}, func() {
		ui.Dynamic(func() {
			val := st.Project.Get()
			if val == "" {
				theme.StaticIcon("folder", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				return
			}
			theme.ProjectIcon(projectIconSpec(hub, val), false, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
		})
	})
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Style(
			s.Width(264),
			s.MaxHeight(360),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			s.Overflow(s.Clip),
		)
		viewSearchableFilterMenu(query, locales.UsageSearchProjects(), "usage-project-search", func(q string) {
			allSelected := func() bool { return st.Project.Get() == "" }
			if q == "" {
				viewFilterMenuRow("usage-proj:all", locales.UsageFilterAllProjects(), "", allSelected, func() {
					theme.StaticIcon("folder", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				}, func() {
					st.Project.Set("")
					open.Set(false)
				})
			}
			var opts []gateway.UsageFilterOption
			if d := st.Data.Get(); d != nil {
				opts = d.Projects
			}
			matched := 0
			for _, opt := range opts {
				o := opt
				if q != "" && !strings.Contains(strings.ToLower(o.Label), q) && !strings.Contains(strings.ToLower(o.Value), q) {
					continue
				}
				matched++
				viewFilterMenuRow("usage-proj:"+o.Value, o.Label, o.Value, func() bool {
					return session.CanonicalProjectKey(st.Project.Get()) == session.CanonicalProjectKey(o.Value)
				}, func() {
					theme.ProjectIcon(projectIconSpec(hub, o.Value), false, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
				}, func() {
					st.Project.Set(o.Value)
					open.Set(false)
				})
			}
			if matched == 0 && q != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyMenu,
					Kind:  kit.EmptyNoResults,
					Title: locales.UsageFilterNoMatch(strings.TrimSpace(query.Get())),
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
}

func viewProviderFilter(ts *theme.ThemeState, st *State) {
	open := ui.NewSignal(false)
	query := ui.NewSignal("")
	ui.Watch(open.Get, func(isOpen, _ bool) {
		if !isOpen {
			query.Set("")
		}
	})
	displayName := func(val, fallback string) string {
		if name := theme.VendorDisplayName(val); name != "" {
			return name
		}
		if fallback != "" {
			return fallback
		}
		return val
	}
	currentLabel := func() string {
		val := st.Provider.Get()
		if val == "" {
			return locales.UsageFilterAllProviders()
		}
		if d := st.Data.Get(); d != nil {
			for _, o := range d.Providers {
				if o.Value == val {
					return displayName(o.Value, o.Label)
				}
			}
		}
		return displayName(val, val)
	}
	trigger := viewFilterTrigger("usage-provider-filter", currentLabel, func() {
		open.Set(!open.Peek())
	}, func() {
		ui.Dynamic(func() {
			val := st.Provider.Get()
			if val == "" {
				theme.StaticIcon("layers", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				return
			}
			theme.VendorLogo(val, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
		})
	})
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Style(
			s.Width(248),
			s.MaxHeight(360),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			s.Overflow(s.Clip),
		)
		viewSearchableFilterMenu(query, locales.UsageSearchProviders(), "usage-provider-search", func(q string) {
			allSelected := func() bool { return st.Provider.Get() == "" }
			if q == "" {
				viewFilterMenuRow("usage-prov:all", locales.UsageFilterAllProviders(), "", allSelected, func() {
					theme.StaticIcon("layers", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				}, func() {
					st.Provider.Set("")
					open.Set(false)
				})
			}
			var opts []gateway.UsageFilterOption
			if d := st.Data.Get(); d != nil {
				opts = d.Providers
			}
			matched := 0
			for _, opt := range opts {
				o := opt
				name := displayName(o.Value, o.Label)
				if q != "" && !strings.Contains(strings.ToLower(name), q) && !strings.Contains(strings.ToLower(o.Value), q) {
					continue
				}
				matched++
				viewFilterMenuRow("usage-prov:"+o.Value, name, "", func() bool { return st.Provider.Get() == o.Value }, func() {
					theme.VendorLogo(o.Value, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
				}, func() {
					st.Provider.Set(o.Value)
					open.Set(false)
				})
			}
			if matched == 0 && q != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyMenu,
					Kind:  kit.EmptyNoResults,
					Title: locales.UsageFilterNoMatch(strings.TrimSpace(query.Get())),
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
}

func viewFilterTrigger(key string, label func() string, onClick func(), icon func()) ui.Element {
	btn := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(theme.ControlLG),
		s.MinWidth(132),
		s.MaxWidth(188),
		s.Padding(0, theme.Space3),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Align(s.Center),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(onClick)
	btn.Children(func() {
		icon()
		ui.Text(label).Style(
			theme.Text(theme.TextMD),
			s.TextColor(s.Palette.Text),
			s.Grow(1),
			s.MinWidth(0),
			s.SingleLine(true),
		)
		theme.StaticIcon("chevron-down", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
	})
	return btn
}

func viewSearchableFilterMenu(query *ui.Signal[string], placeholder, searchKey string, renderItems func(q string)) {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		kit.PopoverSearch(query, placeholder, placeholder, searchKey)
		kit.PopoverList(300, func() {
			renderItems(strings.ToLower(strings.TrimSpace(query.Get())))
		})
	})
}

func viewFilterMenuRow(key, label, tip string, selected func() bool, icon func(), onClick func()) {
	row := ui.ButtonBase().Key(key).Label(label).Tooltip(tip).Style(
		kit.PopoverRow(),
		s.Height(theme.ControlLG),
		s.Direction(s.Horizontal),
		s.Padding(0, theme.Space2),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if selected() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnClick(onClick)
	row.Children(func() {
		icon()
		ui.Text(label).Style(
			theme.Text(theme.TextMD),
			s.TextColor(s.Palette.Text),
			s.Grow(1),
			s.MinWidth(0),
			s.SingleLine(true),
		)
		ui.Show(selected, func() {
			theme.StaticIcon("check", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
		})
	})
}
