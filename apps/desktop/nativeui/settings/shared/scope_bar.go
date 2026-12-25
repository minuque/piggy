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

func HeaderSlash(ts *theme.ThemeState) {
	ui.Text("/").Style(theme.Text(theme.TextXL), s.TextColor(s.Palette.TextMuted), s.Padding(0, theme.SpaceHalf))
}

func ScopeHeaderSuffix(host *Host, allLabel func() string) func(*theme.ThemeState, *session.Hub, Actions) {
	return func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
		HeaderSlash(ts)
		label := locales.SettingsScopeAllGlobal()
		if allLabel != nil {
			label = allLabel()
		}
		ViewScopePicker(ts, host, hub, act, label)
	}
}

func ProjectPinButton(key, name string, pinned bool, onClick func()) {
	lbl := locales.SidebarPinProject(name)
	col := s.Palette.TextMuted
	if pinned {
		lbl = locales.SidebarUnpinProject(name)
		col = s.Palette.Accent
	}
	hovered := ui.NewSignal(false)
	btn := ui.ButtonBase().Key(key).Label(lbl).Tooltip(lbl).Style(
		s.Width(theme.ControlMD),
		s.Height(theme.ControlMD),
		s.Radius(theme.RadiusSM),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(s.Palette.Border)),
	).OnHover(hovered.Set).OnClick(onClick)
	btn.Children(func() {
		ui.Show(func() bool { return pinned && hovered.Get() }, func() {
			theme.StaticIcon("pin-off", theme.IconMD, s.Palette.Text)
		}, func() {
			theme.StaticIconFor(btn, "pin", theme.IconMD, col, s.Palette.Text)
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

func ViewScopePicker(ts *theme.ThemeState, host *Host, hub *session.Hub, act Actions, allLabel string) {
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
				theme.ProjectIcon(ProjectIconSpec(host, cwd), false, theme.IconMD).Style(theme.TextIcon(theme.TextXL))
				label = session.ProjectName(cwd)
			}
			ui.Text(label).Style(theme.Text(theme.TextXL), s.FontWeight(600))
			theme.StaticIcon("chevron-down", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextXL))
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
			ui.SearchField(host.ScopeSearch).
				Placeholder(locales.SidebarSearchProjects()).
				Label(locales.SettingsScopeAppliesTo()).
				Key("settings-scope-search").
				Style(
					s.Width(s.Fill),
					s.MinHeight(theme.ControlXL),
					s.Padding(theme.Space2, theme.Space7, theme.Space2, theme.Space8),
					s.Radius(0),
					s.Background(s.Transparent),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(s.Palette.Border),
					s.Hover(s.BorderColor(s.Palette.Border)),
					s.Focused(s.BorderColor(s.Palette.Border)),
					theme.Text(theme.TextMD),
				).AutoFocus()
			ui.ScrollView().Style(s.MaxHeight(320), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space1), s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Dynamic(func() {
						host.PrefsRev.Get()
						cur := host.ScopeCwd.Get()
						q := strings.ToLower(strings.TrimSpace(host.ScopeSearch.Get()))
						if q == "" {
							allOpt := ui.Row().Key("scope-opt:global").Style(
								s.Width(s.Fill),
								s.Padding(theme.Space2, theme.Space2),
								s.Radius(theme.RadiusMD),
								s.Gap(theme.Space2),
								s.Align(s.Center),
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
								ui.Text(allLabel).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.Grow(1))
								if cur == "" {
									theme.StaticIcon("check", theme.IconMD, s.Palette.Accent).Style(theme.TextIcon(theme.TextMD))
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
								s.Width(s.Fill),
								s.Padding(theme.Space1, theme.Space1, theme.Space1, theme.Space2),
								s.Radius(theme.RadiusMD),
								s.Gap(theme.Space2),
								s.Align(s.Center),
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
									theme.ProjectIcon(ProjectIconSpec(host, p.Cwd), false, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
									ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
										kit.CutTip(ui.Text(p.Name).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.MaxLines(1)))
										kit.CutTip(ui.Text(p.Cwd).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)))
									})
								})
								if selected {
									theme.StaticIcon("check", theme.IconMD, s.Palette.Accent).Style(theme.TextIcon(theme.TextMD))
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
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6})
}

func ViewProjectsScopeActions(host *Host, hub *session.Hub, act Actions) {
	ui.Dynamic(func() {
		if host.ScopeCwd.Get() == "" {
			if act.PickDirectory != nil {
				kit.SecondaryButton(locales.SidebarAddProject()).Key("projects-add-dir").OnClick(act.PickDirectory)
			}
			return
		}
		kit.SecondaryButton(locales.SettingsBackAllProjects()).Key("projects-back-all").OnClick(func() {
			host.SelectScope(hub, "")
		})
	})
}
