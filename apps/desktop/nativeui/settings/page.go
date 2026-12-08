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
	Updater       UpdaterPort
	Update        *ui.Signal[AppUpdateInfo]
	ShowMetrics   *ui.Signal[bool]
	OpenExternal  func(string)
	OnThemePref   func()
	OnSidebarPref func()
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
		locales.SettingsTabAbout(),
	}
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.5)))
		panel.Style(
			s.Width(1040),
			s.Height(720),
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
				s.Padding(10, 12),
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
					ui.Box().Style(
						s.Width(6),
						s.Height(6),
						s.Radius(3),
						s.Background(func() s.Color {
							if isActive() {
								return s.Palette.Accent
							}
							return s.Palette.TextMuted.Alpha(0.5)
						}),
					)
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
					if i == 7 {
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
				ui.Text(func() string {
					tab := st.Tab.Get()
					if tab >= 0 && tab < len(tabs()) {
						return tabs()[tab]
					}
					return ""
				}).Style(s.FontSize(func() float32 { return ts.FontPx(16) }), s.FontWeight(600))
				ui.Spacer()
				ui.Show(func() bool {
					tab := st.Tab.Get()
					return tab >= 4 && tab <= 6
				}, func() {
					ui.Segmented(st.ScopeIdx, locales.SettingsScopeGlobal(), locales.SettingsScopeWorkspace()).Key("settings-scope").OnChange(func() {
						st.LoadTab(hub, st.Tab.Peek())
					})
				})
				ui.Toolbar(func() {
					ui.Show(func() bool { return st.Tab.Get() != 7 }, func() {
						theme.IconButton("rotate-cw", locales.CommonRefresh()).Key("settings-refresh").OnClick(func() {
							st.LoadTab(hub, st.Tab.Peek())
						})
					})
					theme.IconButton("x", locales.CommonClose()).Key("settings-close").OnClick(func() {
						st.Open.Set(false)
					})
				}).Label(locales.SettingsActions()).Style(s.Padding(0), s.Gap(2), s.NoShrink(true))
			})
			ui.Divider()

			ui.DynamicOn(st.Tab.Get, func(tab int) {
				ui.ScrollView().Key(fmt.Sprintf("settings-scroll:%d", tab)).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(22, 28, 32, 28), s.Gap(24)).Children(func() {
						ui.Show(func() bool { return st.StatusMsg.Get() != "" }, func() {
							ui.Text(st.StatusMsg).Style(
								s.FontSize(func() float32 { return ts.FontPx(12.5) }),
								s.TextColor(func() s.Color {
									if st.StatusError.Get() {
										return theme.DangerSolid
									}
									return s.Palette.Success
								}),
							)
						})
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted))
						}, func() {
							switch tab {
							case 0:
								viewGeneral(st, hub, act)
							case 1:
								viewAppearance(ts, st, hub, act)
							case 2:
								viewProviders(st, hub)
							case 3:
								viewPi(st, hub)
							case 4:
								viewMcp(st, hub)
							case 5:
								viewExtensions(st, hub)
							case 6:
								viewSkillsAndPrompts(st, hub)
							case 7:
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
