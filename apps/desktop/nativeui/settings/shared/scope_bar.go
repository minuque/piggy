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
	ui.Text("/").Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.TextColor(s.Palette.TextMuted), s.Padding(0, 2))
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
		s.Width(26),
		s.Height(26),
		s.Radius(6),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(s.Palette.Border)),
	).OnHover(hovered.Set).OnClick(onClick)
	btn.Children(func() {
		ui.Show(func() bool { return pinned && hovered.Get() }, func() {
			theme.StaticIcon("pin-off", 14, s.Palette.Text)
		}, func() {
			theme.StaticIconFor(btn, "pin", 14, col, s.Palette.Text)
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
		s.Padding(3, 8),
		s.Radius(7),
		s.Gap(6),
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
				theme.ProjectIcon(ProjectIconSpec(host, cwd), false, 15)
				label = session.ProjectName(cwd)
			}
			ui.Text(label).Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.FontWeight(600))
			theme.StaticIcon("chevron-down", 14, s.Palette.TextMuted)
		})
	})

	ui.PopoverBase(trigger, host.ScopeMenuOpen, func(panel ui.Element) {
		panel.Style(
			s.Width(300),
			s.MaxHeight(380),
			s.Radius(12),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 28, Spread: 0, Color: s.RGBA(0, 0, 0, 0.28)}),
			s.Overflow(s.Clip),
		)
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.SearchField(host.ScopeSearch).
				Placeholder(locales.SidebarSearchProjects()).
				Label(locales.SettingsScopeAppliesTo()).
				Key("settings-scope-search").
				Style(
					s.Width(s.Fill),
					s.MinHeight(38),
					s.Padding(9, 28, 9, 30),
					s.Radius(0),
					s.Background(s.Transparent),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(s.Palette.Border),
					s.Hover(s.BorderColor(s.Palette.Border)),
					s.Focused(s.BorderColor(s.Palette.Border)),
					s.FontSize(13),
				).AutoFocus()
			ui.ScrollView().Style(s.MaxHeight(320), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(4), s.Gap(2)).Children(func() {
					ui.Dynamic(func() {
						host.PrefsRev.Get()
						cur := host.ScopeCwd.Get()
						q := strings.ToLower(strings.TrimSpace(host.ScopeSearch.Get()))
						if q == "" {
							allOpt := ui.Row().Key("scope-opt:global").Style(
								s.Width(s.Fill),
								s.Padding(7, 8),
								s.Radius(8),
								s.Gap(8),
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
								ui.Text(allLabel).Style(s.FontSize(13), s.FontWeight(500), s.Grow(1))
								if cur == "" {
									theme.StaticIcon("check", 14, s.Palette.Accent)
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
								s.Padding(4, 4, 4, 8),
								s.Radius(8),
								s.Gap(6),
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
									s.Padding(2, 0),
									s.Gap(9),
									s.Align(s.Center),
									s.Cursor(s.CursorPointer),
								).OnClick(func() {
									host.SelectScope(hub, p.Cwd)
								})
								pick.Children(func() {
									theme.ProjectIcon(ProjectIconSpec(host, p.Cwd), false, 14)
									ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
										kit.CutTip(ui.Text(p.Name).Style(s.FontSize(13), s.FontWeight(500), s.MaxLines(1)))
										kit.CutTip(ui.Text(p.Cwd).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)))
									})
								})
								if selected {
									theme.StaticIcon("check", 14, s.Palette.Accent)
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
