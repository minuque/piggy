package shared

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func ProjectIconSpec(host *Host, cwd string) theme.ProjectIconSpec {
	ic, ok := session.ProjectIconFor(host.PrefsSig.Peek(), cwd)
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

func ProjectsList(hub *session.Hub, act Actions) []session.ProjectItem {
	if act.ListProjects != nil {
		return act.ListProjects()
	}
	return session.KnownProjects(hub, nil)
}

func HeaderSlash() {
	ui.Text("/").Style(theme.Text(theme.TextLG), s.TextColor(s.Palette.TextMuted), s.Padding(0, theme.Space1, 0, theme.Space3))
}

func CrumbLink(text, label, key string, onClick func()) {
	link := ui.ButtonBase().Key(key).Label(label).Style(
		s.NoShrink(true),
		s.Cursor(s.CursorPointer),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.TextColor(s.Palette.Text)),
	).OnClick(onClick)
	link.Children(func() {
		ui.Text(text).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold))
	})
}

func CrumbCurrent(title string) {
	HeaderSlash()
	ui.Row().Style(s.Padding(0, 0, 0, theme.Space2), s.MinWidth(0)).Children(func() {
		kit.CutTip(kit.DialogTitle(title))
	})
}

func ScopeHeaderSuffix(host *Host) func(*theme.ThemeState, *session.Hub, Actions) {
	return func(_ *theme.ThemeState, hub *session.Hub, act Actions) {
		HeaderSlash()
		viewScopePicker(host, hub, act)
	}
}

func ProjectPinButton(key, name string, pinned bool, onClick func()) {
	lbl := locales.SidebarPinProject(name)
	col := s.Palette.TextMuted
	if pinned {
		lbl = locales.SidebarUnpinProject(name)
		col = theme.AccentInk
	}
	hovered := ui.NewSignal(false)
	btn := kit.SquareButton(lbl, theme.ControlMD).Key(key).Style(s.Hover(s.Background(s.Palette.Border))).OnClick(onClick)
	btn.OnHover(hovered.Set)
	btn.Children(func() {
		ui.Show(func() bool { return pinned && hovered.Get() }, func() {
			theme.StaticIcon("pin-off", theme.IconMD, s.Palette.Text)
		}, func() {
			theme.StaticIconFunc("pin", theme.IconMD, func() s.Color {
				if hovered.Get() {
					return s.Palette.Text
				}
				return col
			})
		})
	})
}

func TogglePinnedProject(host *Host, hub *session.Hub, act Actions, cwd string) {
	next := session.WithToggledPinnedProject(host.Prefs, cwd)
	host.Prefs.PinnedProjects = next
	host.PrefsSig.Set(host.Prefs)
	host.PrefsRev.Update(func(v uint64) uint64 { return v + 1 })
	hub.Prefs.PinnedProjects = next
	if act.OnSidebarPref != nil {
		act.OnSidebarPref()
	}
	if host.PatchPreferences != nil {
		host.PatchPreferences(hub, map[string]any{"pinnedProjects": next})
	}
}

func viewScopePicker(host *Host, hub *session.Hub, act Actions) {
	allLabel := locales.SettingsScopeAllProjects()
	trigger := ui.ButtonBase().Key("settings-scope").Label(locales.SettingsScopeAppliesTo()).Style(
		s.Padding(theme.Space1, theme.Space2),
		s.Radius(theme.RadiusSM),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if host.ScopeMenuOpen.Get() {
				return theme.HoverBg
			}
			return s.Transparent
		}),
	).OnClick(func() {
		host.ScopeMenuOpen.Set(!host.ScopeMenuOpen.Peek())
	})
	trigger.Children(func() {
		ui.Dynamic(func() {
			cwd := host.ScopeCwd.Get()
			host.PrefsRev.Get()
			label := allLabel
			if cwd != "" {
				theme.ProjectIcon(ProjectIconSpec(host, cwd), false, theme.IconMD).Style(theme.TextIcon(theme.TextLG))
				label = session.ProjectName(cwd)
			}
			ui.Text(label).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold))
			theme.StaticIcon("chevron-down", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextLG))
		})
	})

	ui.PopoverBase(trigger, host.ScopeMenuOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(300),
			s.MaxHeight(380),
			theme.PopoverSurface(),
			kit.PopoverMotion(ui.SideBottom),
			s.Overflow(s.Clip),
		)
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			kit.PopoverSearch(host.ScopeSearch, locales.SidebarSearchProjects(), locales.SettingsScopeAppliesTo(), "settings-scope-search")
			kit.PopoverList(320, func() {
				host.PrefsRev.Get()
				cur := host.ScopeCwd.Get()
				q := strings.ToLower(strings.TrimSpace(host.ScopeSearch.Get()))
				if q == "" {
					allOpt := ui.Row().Key("scope-opt:global").Style(
						kit.PopoverRow(),
						s.Padding(theme.Space2, theme.Space2),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(theme.HoverBg)),
						s.Background(func() s.Color {
							if cur == "" {
								return theme.SelectedBg
							}
							return s.Transparent
						}),
					).OnClick(func() {
						host.SelectScope(hub, "")
					})
					allOpt.Children(func() {
						ui.Text(allLabel).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.Grow(1))
						if cur == "" {
							theme.StaticIcon("check", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
						}
					})
				}
				matched := 0
				for _, proj := range ProjectsList(hub, act) {
					p := proj
					if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Cwd), q) {
						continue
					}
					matched++
					selected := session.CanonicalProjectKey(cur) == session.CanonicalProjectKey(p.Cwd)
					isPinned := session.IsPinnedProject(host.PrefsSig.Peek(), p.Cwd)
					hovered := ui.NewSignal(false)
					opt := ui.Row().Key("scope-opt:"+p.Cwd).Style(
						kit.PopoverRow(),
						s.Padding(theme.Space1, theme.Space1, theme.Space1, theme.Space2),
						s.Hover(s.Background(theme.HoverBg)),
						s.Background(func() s.Color {
							if selected {
								return theme.SelectedBg
							}
							return s.Transparent
						}),
					).OnHover(hovered.Set)
					opt.Children(func() {
						pick := ui.Row().Style(
							s.Grow(1),
							s.MinWidth(0),
							s.Padding(theme.SpaceHalf, 0),
							s.Gap(theme.Space2),
							s.Align(s.Center),
							s.Cursor(s.CursorPointer),
						).OnClick(func() {
							host.SelectScope(hub, p.Cwd)
						})
						pick.Children(func() {
							theme.ProjectIcon(ProjectIconSpec(host, p.Cwd), false, theme.IconMD).Style(theme.ListIcon())
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
								kit.CutTip(ui.Text(p.Name).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.MaxLines(1)))
								kit.CutTip(ui.Text(p.Cwd).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)))
							})
						})
						if selected {
							theme.StaticIcon("check", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
						}
						ui.Show(func() bool { return isPinned || hovered.Get() }, func() {
							ProjectPinButton("scope-pin:"+p.Cwd, p.Name, isPinned, func() {
								TogglePinnedProject(host, hub, act, p.Cwd)
							})
						})
					})
				}
				if q != "" && matched == 0 {
					kit.EmptyState(kit.EmptyStateSpec{
						Size:  kit.EmptyMenu,
						Kind:  kit.EmptyNoResults,
						Title: locales.EmptyProjectNoMatchQuery(strings.TrimSpace(host.ScopeSearch.Get())),
					})
				}
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6})
}

func ViewProjectsBack(host *Host, hub *session.Hub) bool {
	cwd := host.ScopeCwd.Get()
	if cwd == "" {
		return false
	}
	ui.Row().Style(s.Align(s.Center), s.MinWidth(0)).Children(func() {
		CrumbLink(locales.SettingsTabProjects(), locales.SettingsBackAllProjects(), "projects-back-all", func() {
			host.SelectScope(hub, "")
		})
		CrumbCurrent(session.ProjectName(cwd))
	})
	return true
}

func ViewProjectsScopeActions(host *Host, act Actions) {
	ui.Dynamic(func() {
		if host.ScopeCwd.Get() == "" && act.PickDirectory != nil {
			IconLabelButton("plus", locales.SidebarAddProject()).Key("projects-add-dir").OnClick(act.PickDirectory)
		}
	})
}
