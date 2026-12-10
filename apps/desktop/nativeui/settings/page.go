package settings

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Actions struct {
	Updater              UpdaterPort
	Update               *ui.Signal[AppUpdateInfo]
	ShowMetrics          *ui.Signal[bool]
	OpenExternal         func(string)
	OpenPath             func(string)
	Toast                func(ui.Toast)
	SendTestNotification func()
	OnThemePref          func()
	OnSidebarPref        func()
	PickDirectory        func()
	PickImageFile        func() (string, error)
	ListProjects         func() []session.ProjectItem
	CopyText             func(string)
	DeleteProject        func(cwd string)
}

func tabs() []string {
	return []string{
		locales.SettingsTabGeneral(),
		locales.SettingsTabAppearance(),
		locales.SettingsTabProviders(),
		locales.SettingsTabPi(),
		locales.SettingsTabMcp(),
		locales.SettingsTabExtensions(),
		locales.SettingsTabSkills(),
		locales.SettingsTabProjects(),
		locales.SettingsTabNotifications(),
		locales.SettingsTabAbout(),
	}
}

var tabIcons = []string{"settings", "palette", "cpu", "terminal", "plug", "puzzle", "sparkles", "folder", "bell", "info"}

func isScopedTab(tab int) bool {
	return tab >= 3 && tab <= 7
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	st.toastFn = act.Toast
	ui.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.5)))
		panel.Style(
			s.Width(1120),
			s.Height(760),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Radius(14),
			s.Background(theme.SidebarBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 48, Spread: 0, Color: s.RGBA(0, 0, 0, 0.32)}),
			s.Overflow(s.Clip),
		).Label(locales.SettingsTitle())
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			viewNav(ts, st, hub, act)
			viewPane(ts, st, hub, act)
		})
	})
	viewProjectDeleteConfirm(st, hub, act)
	viewProviderConfirms(st, hub)
	viewMcpDeleteConfirm(st, hub)
}

func viewNav(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	updatePending := func() bool {
		if act.Updater == nil {
			return false
		}
		phase := act.Update.Get().Phase
		return phase == "available" || phase == "ready"
	}
	ui.Column().Style(s.Width(232), s.Height(s.Fill), s.Padding(18, 12, 14, 12), s.Gap(4)).Children(func() {
		ui.Text(locales.SettingsTitle()).Style(s.FontSize(func() float32 { return ts.FontPx(16) }), s.FontWeight(600), s.Padding(0, 12, 12, 12))
		for idx, label := range tabs() {
			i := idx
			lblText := label
			isActive := func() bool { return st.Tab.Get() == i }
			btn := ui.ButtonBase().Key(fmt.Sprintf("stab:%d", i)).Label(lblText).Style(
				s.Width(s.Fill),
				s.Padding(9, 12),
				s.Radius(8),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if isActive() {
						return theme.SelectedBg
					}
					return s.Transparent
				}),
			)
			btn.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Dynamic(func() {
						col := s.Palette.TextMuted
						if isActive() {
							col = s.Palette.Text
						}
						theme.StaticIcon(tabIcons[i], 15, col)
					})
					ui.Text(lblText).Style(
						s.FontSize(func() float32 { return ts.FontPx(14) }),
						s.TextColor(func() s.Color {
							if isActive() {
								return s.Palette.Text
							}
							return s.Palette.TextMuted
						}),
						s.FontWeight(func() s.Weight {
							if isActive() {
								return s.Semibold
							}
							return s.Regular
						}),
					)
					if i == 9 {
						ui.Show(updatePending, func() {
							ui.Spacer()
							ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(s.Palette.Accent))
						})
					}
				})
			})
			btn.OnClick(func() {
				if st.Tab.Peek() != i {
					st.LoadTab(hub, i)
				}
			})
		}
	})
}

func viewPane(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Padding(8, 8, 8, 0)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Radius(11),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 14, 12, 28), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					tab := st.Tab.Get()
					cwd := st.ScopeCwd.Get()
					st.PrefsRev.Get()
					title := ""
					if tab >= 0 && tab < len(tabs()) {
						title = tabs()[tab]
					}
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(title).Style(
							s.FontSize(func() float32 { return ts.FontPx(16) }),
							s.FontWeight(600),
							s.TextColor(func() s.Color {
								if isScopedTab(tab) && cwd != "" {
									return s.Palette.TextMuted
								}
								return s.Palette.Text
							}),
						)
						if isScopedTab(tab) && cwd != "" {
							ui.Text("/").Style(s.FontSize(func() float32 { return ts.FontPx(14) }), s.TextColor(s.Palette.TextMuted))
							theme.ProjectIcon(projectIconSpec(st, cwd), false, 16)
							ui.Text(session.ProjectName(cwd)).Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.FontWeight(600))
						}
					})
				})
				ui.Spacer()
				ui.Toolbar(func() {
					ui.Show(func() bool { return st.Tab.Get() != 9 }, func() {
						theme.IconButton("rotate-cw", locales.CommonRefresh()).Key("settings-refresh").OnClick(func() {
							st.LoadTab(hub, st.Tab.Peek())
						})
					})
					theme.IconButton("x", locales.CommonClose()).Key("settings-close").OnClick(func() {
						resetProviderLogin(st, hub)
						resetMcpLogin(st, hub)
						st.Open.Set(false)
					})
				}).Label(locales.SettingsActions()).Style(s.Padding(0), s.Gap(2), s.NoShrink(true))
			})
			ui.Divider()

			ui.DynamicOn(st.Tab.Get, func(tab int) {
				if tab == 2 {
					ui.Column().Key("settings-providers-pane").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(16, 20, 16, 20), s.Gap(12)).Children(func() {
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted))
						}, func() {
							viewProviders(ts, st, hub, act)
						})
					})
					return
				}
				if tab == 4 {
					ui.Column().Key("settings-mcp-pane").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(16, 20, 16, 20), s.Gap(12)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 0, 12, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.BorderSubtle)).Children(func() {
							viewScopeBar(st, hub, act, 4)
						})
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted))
						}, func() {
							viewMcp(ts, st, hub, act)
						})
					})
					return
				}
				ui.ScrollView().Key(fmt.Sprintf("settings-scroll:%d", tab)).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(20, 28, 32, 28), s.Gap(20)).Children(func() {
						if isScopedTab(tab) {
							viewScopeBar(st, hub, act, tab)
						}
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted))
						}, func() {
							switch tab {
							case 0:
								viewGeneral(st, hub, act)
							case 1:
								viewAppearance(ts, st, hub, act)
							case 3:
								viewPi(st, hub, act)
							case 5:
								viewExtensions(st, hub)
							case 6:
								viewSkillsAndPrompts(st, hub)
							case 7:
								viewProjects(st, hub, act)
							case 8:
								viewNotifications(st, hub, act)
							case 9:
								viewAbout(act)
							}
						})
					})
				})
			})
		})
	})
}

func group(title string, trailing func(), rows []func(), empty string) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(26), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			if trailing != nil {
				trailing()
			}
		})
		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(10),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			if len(rows) == 0 {
				ui.Text(empty).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(18))
				return
			}
			for i, r := range rows {
				if i > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Padding(0, 18)).Children(func() { ui.Divider() })
				}
				r()
			}
		})
	})
}

func row(key, title, desc string, control func()) {
	rowWithReset(key, title, desc, nil, nil, control)
}

func rowWithReset(key, title, desc string, showReset func() bool, onReset func(), control func()) {
	ui.Row().Key(key).Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
				if showReset != nil && onReset != nil {
					ui.Show(showReset, func() {
						reset := ui.ButtonBase().Key(key+"-reset").Label(locales.CommonResetDefault()).Tooltip(locales.CommonResetDefault()).
							Style(
								s.Width(22),
								s.Height(22),
								s.Radius(6),
								s.Justify(s.Center),
								s.Align(s.Center),
								s.NoShrink(true),
								s.Hover(s.Background(theme.HoverBg)),
							)
						reset.Children(func() {
							theme.MutedGlyphFor(reset, "undo-2", 14)
						})
						reset.OnClick(onReset)
					})
				}
			})
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
		})
		if control != nil {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(control)
		}
	})
}

func railColumn(key, label string) ui.Element {
	return ui.Column().Key(key).Label(label).Style(
		s.Width(220),
		s.Height(s.Fill),
		s.Padding(0, 12, 0, 0),
		s.Gap(6),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(theme.BorderSubtle),
		s.NoShrink(true),
	)
}

func railSearchField(sig *ui.Signal[string], placeholder, key string) {
	ui.SearchField(sig).
		Placeholder(placeholder).
		Key(key).
		Label(placeholder).
		Style(
			s.Width(s.Fill),
			s.MinHeight(30),
			s.Padding(4, 26, 4, 28),
			s.Radius(8),
			s.Background(theme.SurfaceCard),
			s.FontSize(12.5),
		)
}

func railFooter(children func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(6, 0),
		s.Gap(6),
		s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(theme.BorderSubtle),
		s.NoShrink(true),
	).Children(children)
}

func moreMenuButton(key string, build func(m *ui.Menu)) {
	btn := ui.ButtonBase().Key(key).Label(locales.WorkspaceMore()).Tooltip(locales.WorkspaceMore()).Style(
		s.Width(28),
		s.Height(28),
		s.Radius(7),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg)),
	)
	btn.Children(func() {
		theme.StaticIconFor(btn, "ellipsis", 16, s.Palette.TextMuted, s.Palette.Text)
	})
	btn.Menu(func(m *ui.Menu) {
		theme.StyleMenu(m)
		build(m)
	})
}
