package settings

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Actions struct {
	Updater              UpdaterPort
	Update               *ui.Signal[AppUpdateInfo]
	Runtime              *ui.Signal[AboutRuntimeInfo]
	PiUpdater            PiUpdaterPort
	PiUpdate             *ui.Signal[PiUpdateInfo]
	ShowMetrics          *ui.Signal[bool]
	OpenExternal         func(string)
	OpenPath             func(string)
	Toast                func(ui.Toast)
	SendTestNotification func()
	OpenChangelog        func()
	OpenGuide            func()
	OnThemePref          func()
	OnSidebarPref        func()
	PickDirectory        func()
	PickImageFile        func() (string, error)
	ListProjects         func() []session.ProjectItem
	CopyText             func(string)
	DeleteProject        func(cwd string)
	Keybindings          *ui.Signal[string]
	ModelPicker          func(ModelPickerBinding)
}

const (
	tabGeneral = iota
	tabAppearance
	tabKeybindings
	tabCore
	tabModels
	tabExtensions
	tabMcp
	tabSkills
	tabPrompts
	tabProjects
	tabNotifications
	tabAbout
)

type tabSpec struct {
	key   string
	icon  string
	label func() string
}

var tabSpecs = []tabSpec{
	tabGeneral:       {"general", "settings", locales.SettingsTabGeneral},
	tabAppearance:    {"appearance", "appearance", locales.SettingsTabAppearance},
	tabKeybindings:   {"keybindings", "keyboard", locales.SettingsTabKeybindings},
	tabCore:          {"core", "cpu", locales.SettingsTabCore},
	tabModels:        {"models", "cube", locales.SettingsTabModels},
	tabExtensions:    {"extensions", "memory-card", locales.SettingsTabExtensions},
	tabMcp:           {"mcp", "wrench", locales.SettingsTabMcp},
	tabSkills:        {"skills", "zap", locales.SettingsTabSkills},
	tabPrompts:       {"prompts", "file-text", locales.SettingsTabPrompts},
	tabProjects:      {"projects", "folders", locales.SettingsTabProjects},
	tabNotifications: {"notifications", "bell", locales.SettingsTabNotifications},
	tabAbout:         {"about", "info", locales.SettingsTabAbout},
}

func isScopedTab(tab int) bool {
	switch tab {
	case tabCore, tabExtensions, tabMcp, tabSkills, tabPrompts, tabProjects:
		return true
	}
	return false
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	st.toastFn = act.Toast
	ui.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.5)))
		panel.Style(
			s.Width(1200),
			s.Height(800),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Radius(14),
			s.Background(theme.FrameBg),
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
		return act.Update.Get().Latest != ""
	}
	material := theme.GlassMaterial(ts)
	ui.Column().Style(s.Width(232), s.Height(s.Fill), s.Padding(18, 12, 14, 12), s.Gap(4)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Padding(0, 0, 10, 0)).Children(func() {
			railSearchField(st.NavQuery, locales.CommonSearch(), "settings-search")
		})
		for idx, spec := range tabSpecs {
			i := idx
			lblText := spec.label()
			matches := func() bool {
				q := strings.TrimSpace(st.NavQuery.Get())
				return q == "" || strings.Contains(strings.ToLower(lblText), strings.ToLower(q)) || strings.Contains(spec.key, strings.ToLower(q))
			}
			isActive := func() bool { return st.Tab.Get() == i }
			ui.Show(matches, func() {
				btn := ui.ButtonBase().Key("stab:"+spec.key).Label(lblText).Style(
					s.Width(s.Fill),
					s.Padding(9, 12),
					s.Radius(8),
					theme.SidebarHover(material),
					s.Background(func() s.Color {
						if isActive() {
							return theme.SidebarSelectedBg(material())
						}
						return s.Transparent
					}),
				)
				btn.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
						theme.GlyphForFunc(btn, func() string { return spec.icon }, 18, func() s.Color {
							if isActive() {
								return s.Palette.Text
							}
							return s.Palette.TextMuted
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
						if i == tabCore {
							ui.Show(func() bool {
								if act.PiUpdate == nil {
									return false
								}
								_, ok := PiNavDot(act.PiUpdate.Get())
								return ok
							}, func() {
								ui.Spacer()
								ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(func() s.Color {
									c, _ := PiNavDot(act.piUpdate())
									return c
								}))
							})
						}
						if i == tabAbout {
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
			})
		}
		ui.Spacer()
		if act.OpenPath != nil {
			label := locales.SettingsOpenConfigFile()
			openBtn := ui.ButtonBase().Key("settings-open-config").Label(label).Style(
				s.AlignSelf(s.Center),
				s.Padding(6, 12),
				s.Radius(8),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() { openPreferencesFile(hub, act.OpenPath) })
			openBtn.Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					theme.GlyphFor(openBtn, "code", 16, s.Palette.TextMuted)
					ui.Text(label).Style(s.FontSize(func() float32 { return ts.FontPx(13) }), s.TextColor(s.Palette.TextMuted))
				})
			})
		}
	})
}

func openPreferencesFile(hub *session.Hub, open func(string)) {
	if hub.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.PreferencesResponse
		if hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/preferences", nil, &resp) != nil || resp.File == "" {
			return
		}
		if resp.Exists {
			open(resp.File)
			return
		}
		open(filepath.Dir(resp.File))
	}()
}

func viewPane(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Padding(8, 8, 8, 0)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Radius(11),
			s.Background(s.Palette.Background),
			theme.GlassPane(theme.GlassMaterial(ts)),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 14, 12, 28), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					tab := st.Tab.Get()
					title := ""
					if tab >= 0 && tab < len(tabSpecs) {
						title = tabSpecs[tab].label()
					}
					if tab == tabExtensions && st.ExtensionsUI != nil {
						if selPath := st.ExtensionsUI.SelectedPath.Get(); selPath != "" {
							st.DataRev.Get()
							if item, ok := findExtensionItem(st.Extensions, selPath); ok {
								ui.Row().Style(s.Gap(6), s.Align(s.Center), s.MinWidth(0)).Children(func() {
									back := ui.ButtonBase().Key("ext-back").Label(locales.ExtBackToList()).Style(
										s.Padding(4, 8),
										s.Radius(7),
										s.Cursor(s.CursorPointer),
										s.Hover(s.Background(theme.HoverBg)),
										s.NoShrink(true),
									).OnClick(func() {
										st.ExtensionsUI.backToList()
									})
									back.Children(func() {
										ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
											theme.StaticIconFor(back, "arrow-left", 14, s.Palette.TextMuted, s.Palette.Text)
											ui.Text(locales.ExtBackToList()).Style(s.FontSize(func() float32 { return ts.FontPx(14) }), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
										})
									})
									ui.Text("/").Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.TextColor(s.Palette.TextMuted))
									ui.Text(extDisplayTitle(item)).Style(s.FontSize(func() float32 { return ts.FontPx(15.5) }), s.FontWeight(600), s.MaxLines(1), s.MinWidth(0))
								})
								return
							}
						}
					}
					if tab == tabSkills && st.SkillsUI != nil {
						if sel := st.SkillsUI.SelectedPath.Get(); sel != "" {
							st.DataRev.Get()
							if item, _, ok := findSkillItem(st.Skills, sel); ok {
								viewDetailTitle(ts, locales.SettingsTabSkills(), "skill-back", item.Name, func() {
									st.SkillsUI.backToList()
								})
								return
							}
						}
					}
					if tab == tabPrompts && st.PromptsUI != nil {
						if sel := st.PromptsUI.SelectedPath.Get(); sel != "" {
							st.DataRev.Get()
							if item, _, ok := findPromptItem(st.Prompts, sel); ok {
								viewDetailTitle(ts, locales.SettingsTabPrompts(), "prompt-back", "/"+item.Name, func() {
									st.PromptsUI.backToList()
								})
								return
							}
						}
					}
					ui.Row().Style(s.Gap(4), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						ui.Text(title).Style(s.FontSize(func() float32 { return ts.FontPx(16) }), s.FontWeight(600), s.NoShrink(true))
						if tab == tabModels {
							ui.Text("/").Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.TextColor(s.Palette.TextMuted), s.Padding(0, 2))
							viewDefaultModelPicker(st, hub, act)
						}
						if isScopedTab(tab) {
							ui.Text("/").Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.TextColor(s.Palette.TextMuted), s.Padding(0, 2))
							viewScopePicker(ts, st, hub, act, tab)
						}
					})
				})
				ui.Spacer()
				ui.Show(func() bool { return st.Tab.Get() == tabProjects }, func() {
					viewProjectsScopeActions(st, hub, act)
				})
				ui.Show(func() bool { return st.Tab.Get() == tabExtensions }, func() {
					viewExtensionsTopActions(st, hub, act)
				})
				ui.Show(func() bool { return st.Tab.Get() == tabSkills }, func() {
					viewSkillsTopActions(ts, st, hub, act)
				})
				ui.Show(func() bool { return st.Tab.Get() == tabPrompts }, func() {
					viewPromptsTopActions(ts, st, hub, act)
				})
				ui.Show(func() bool {
					if st.Tab.Get() != tabCore {
						return false
					}
					st.DataRev.Get()
					return len(st.piTextPatch(hub)) > 0
				}, func() {
					kit.PrimaryButton(locales.CommonSave()).Key("pi-text-save").OnClick(func() {
						if patch := st.piTextPatch(hub); len(patch) > 0 {
							st.PatchPiSettings(hub, patch)
						}
					})
				})
				ui.Toolbar(func() {
					ui.Show(func() bool { return st.Tab.Get() != tabAbout }, func() {
						theme.IconButton("rotate-cw", locales.CommonRefresh()).Key("settings-refresh").OnClick(func() {
							tab := st.Tab.Peek()
							st.LoadTab(hub, tab)
							if tab == tabCore && act.PiUpdater != nil {
								act.PiUpdater.Check()
							}
						})
					})
					theme.CloseButton(locales.CommonClose()).Key("settings-close").OnClick(func() {
						resetProviderLogin(st, hub)
						resetMcpLogin(st, hub)
						st.Open.Set(false)
					})
				}).Label(locales.SettingsActions()).Style(s.Padding(0), s.Gap(2), s.NoShrink(true))
			})
			ui.Divider()

			ui.DynamicOn(st.Tab.Get, func(tab int) {
				if tab == tabModels {
					ui.Column().Key("settings-providers-pane").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(0, 0, 0, 20), s.Gap(12)).Children(func() {
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted), s.Padding(16, 0, 0, 0))
						}, func() {
							viewProviders(ts, st, hub, act)
						})
					})
					return
				}
				if tab == tabMcp {
					ui.Column().Key("settings-mcp-pane").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(0, 0, 0, 20), s.Gap(12)).Children(func() {
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted), s.Padding(16, 0, 0, 0))
						}, func() {
							viewMcp(ts, st, hub, act)
						})
					})
					return
				}
				if tab == tabExtensions {
					ui.Column().Key("settings-extensions-pane").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted), s.Padding(20, 28))
						}, func() {
							viewExtensions(ts, st, hub, act)
						})
					})
					return
				}
				if tab == tabSkills {
					ui.Column().Key("settings-skills-pane").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted), s.Padding(20, 28))
						}, func() {
							viewSkills(ts, st, hub, act)
						})
					})
					return
				}
				if tab == tabPrompts {
					ui.Column().Key("settings-prompts-pane").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted), s.Padding(20, 28))
						}, func() {
							viewPrompts(ts, st, hub, act)
						})
					})
					return
				}
				ui.ScrollView().Key(fmt.Sprintf("settings-scroll:%d", tab)).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(20, 28, 32, 28), s.Gap(20)).Children(func() {
						ui.Show(st.Loading, func() {
							ui.Text(locales.SettingsLoading()).Style(s.FontSize(func() float32 { return ts.FontPx(13.5) }), s.TextColor(s.Palette.TextMuted))
						}, func() {
							switch tab {
							case tabGeneral:
								viewGeneral(st, hub, act)
							case tabAppearance:
								viewAppearance(ts, st, hub, act)
							case tabKeybindings:
								viewKeybindings(st, hub, act)
							case tabCore:
								viewPi(ts, st, hub, act)
							case tabProjects:
								viewProjects(st, hub, act)
							case tabNotifications:
								viewNotifications(st, hub, act)
							case tabAbout:
								viewAbout(ts, act)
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
		s.Padding(16, 12, 16, 0),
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
		kit.StyleMenu(m)
		build(m)
	})
}
