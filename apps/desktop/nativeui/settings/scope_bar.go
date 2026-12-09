package settings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func projectIconSpec(st *State, cwd string) theme.ProjectIconSpec {
	ic, ok := session.ProjectIconFor(st.PrefsSig.Peek(), cwd)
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

func projectsList(hub *session.Hub, act Actions) []session.ProjectItem {
	if act.ListProjects != nil {
		return act.ListProjects()
	}
	return session.KnownProjects(hub, nil)
}

func viewScopeBar(st *State, hub *session.Hub, act Actions, tab int) {
	allLabel := locales.SettingsScopeAllGlobal()
	if tab == 7 {
		allLabel = locales.SettingsScopeAllProjects()
	}
	var trigger ui.Element
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(locales.SettingsScopeAppliesTo()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		trigger = ui.ButtonBase().Key("settings-scope").Label(locales.SettingsScopeAppliesTo()).Style(
			s.Padding(6, 10),
			s.Radius(8),
			s.Gap(7),
			s.Align(s.Center),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			st.ScopeMenuOpen.Set(!st.ScopeMenuOpen.Peek())
		})
		trigger.Children(func() {
			ui.Dynamic(func() {
				cwd := st.ScopeCwd.Get()
				st.PrefsRev.Get()
				if cwd == "" {
					ui.Text(allLabel).Style(s.FontSize(13), s.FontWeight(500))
				} else {
					theme.ProjectIcon(projectIconSpec(st, cwd), false, 14)
					ui.Text(session.ProjectName(cwd)).Style(s.FontSize(13), s.FontWeight(500))
				}
				theme.StaticIcon("chevron-down", 13, s.Palette.TextMuted)
			})
		})
		ui.Spacer()
		if tab == 7 {
			ui.Dynamic(func() {
				cwd := st.ScopeCwd.Get()
				if cwd == "" {
					if act.PickDirectory != nil {
						ui.Button(locales.SidebarAddProject()).Key("projects-add-dir").OnClick(act.PickDirectory)
					}
					return
				}
				ui.Button(locales.SettingsBackAllProjects()).Key("projects-back-all").OnClick(func() {
					st.SelectScope(hub, "")
				})
			})
		}
	})

	ui.Popover(trigger, st.ScopeMenuOpen, func(_ ui.Element) {
		ui.Column().Style(s.Width(286), s.MaxHeight(340), s.Padding(8), s.Gap(6)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(4, 6, 6, 6),
				s.Gap(6),
				s.Align(s.Center),
				s.BorderColor(s.Palette.Border),
				s.BorderWidth(0, 0, 1, 0),
			).Children(func() {
				theme.StaticIcon("search", 13, s.Palette.TextMuted)
				ui.TextInput(st.ScopeSearch).
					Placeholder(locales.SidebarSearchProjects()).
					Key("settings-scope-search").
					Style(s.Grow(1), s.MinWidth(0))
			})
			ui.ScrollView().Style(s.MaxHeight(268), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					ui.Dynamic(func() {
						st.PrefsRev.Get()
						cur := st.ScopeCwd.Get()
						q := strings.ToLower(strings.TrimSpace(st.ScopeSearch.Get()))
						if q == "" {
							allOpt := ui.Row().Key("scope-opt:global").Style(
								s.Width(s.Fill),
								s.Padding(7, 8),
								s.Radius(7),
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
								st.SelectScope(hub, "")
							})
							allOpt.Children(func() {
								ui.Text(allLabel).Style(s.FontSize(13), s.FontWeight(500), s.Grow(1))
								if cur == "" {
									theme.StaticIcon("check", 13, s.Palette.Accent)
								}
							})
						}
						for _, proj := range projectsList(hub, act) {
							p := proj
							if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Cwd), q) {
								continue
							}
							selected := session.CanonicalProjectKey(cur) == session.CanonicalProjectKey(p.Cwd)
							opt := ui.Row().Key("scope-opt:"+p.Cwd).Style(
								s.Width(s.Fill),
								s.Padding(6, 8),
								s.Radius(7),
								s.Gap(9),
								s.Align(s.Center),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(theme.HoverBg)),
								s.Background(func() s.Color {
									if selected {
										return theme.SelectedBg
									}
									return s.Transparent
								}),
							).OnClick(func() {
								st.SelectScope(hub, p.Cwd)
							})
							opt.Children(func() {
								theme.ProjectIcon(projectIconSpec(st, p.Cwd), false, 15)
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
									ui.Text(p.Name).Style(s.FontSize(13), s.FontWeight(500), s.MaxLines(1))
									ui.Text(p.Cwd).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
								})
								if selected {
									theme.StaticIcon("check", 13, s.Palette.Accent)
								}
							})
						}
					})
				})
			})
		})
	})
}
