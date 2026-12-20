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
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/app"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/mcp"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/providers"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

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
)

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	st.Host.ToastFn = act.Toast
	modules := st.modules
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
			viewNav(ts, st, hub, act, modules)
			viewPane(ts, st, hub, act, modules)
		})
	})
	app.ViewProjectDeleteConfirm(st.State, hub, act)
	providers.ViewConfirms(st.providers, hub)
	mcp.ViewDeleteConfirm(st.mcp, hub)
}

func tabModuleAt(modules []shared.TabModule, tab int) *shared.TabModule {
	if tab < 0 || tab >= len(modules) {
		return nil
	}
	return &modules[tab]
}

func viewNav(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, modules []shared.TabModule) {
	material := theme.GlassMaterial(ts)
	ui.Column().Style(s.Width(232), s.Height(s.Fill), s.Padding(18, 12, 14, 12), s.Gap(4)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Padding(0, 0, 10, 0)).Children(func() {
			shared.RailSearchField(st.NavQuery, locales.CommonSearch(), "settings-search")
		})
		for idx := range modules {
			i := idx
			mod := modules[i]
			lblText := mod.Label()
			matches := func() bool {
				return tabMatchesQuery(mod, lblText, st.NavQuery.Get())
			}
			isActive := func() bool { return st.Tab.Get() == i }
			ui.Show(matches, func() {
				btn := ui.ButtonBase().Key("stab:"+mod.Key).Label(lblText).Style(
					s.Width(s.Fill),
					s.Padding(9, 12),
					s.Radius(8),
					theme.SidebarHover(material),
					s.Background(func() s.Color {
						if isActive() {
							return theme.SidebarRaisedBg(material())
						}
						return s.Transparent
					}),
					theme.RaisedLift(isActive),
				)
				btn.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
						theme.GlyphForFunc(btn, func() string { return mod.Icon }, 18, func() s.Color {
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
						if mod.NavBadge != nil {
							ui.Show(func() bool {
								_, ok := mod.NavBadge(ts, act)
								return ok
							}, func() {
								ui.Spacer()
								ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(func() s.Color {
									c, _ := mod.NavBadge(ts, act)
									return c
								}))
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
		ui.Show(func() bool {
			q := st.NavQuery.Get()
			for i := range modules {
				if tabMatchesQuery(modules[i], modules[i].Label(), q) {
					return false
				}
			}
			return true
		}, func() {
			ui.Dynamic(func() {
				q := strings.TrimSpace(st.NavQuery.Get())
				kit.EmptyState(kit.EmptyStateSpec{
					Key:          "settings-nav-no-match",
					Size:         kit.EmptyRow,
					Kind:         kit.EmptyNoResults,
					Title:        locales.EmptySettingsNavNoMatch(q),
					LiveAnnounce: true,
					Primary: &kit.EmptyAction{
						Label:   locales.CommonClear(),
						Key:     "settings-nav-clear",
						OnClick: func() { st.NavQuery.Set("") },
					},
				})
			})
		})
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

func tabMatchesQuery(mod shared.TabModule, label, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(label), q) || strings.Contains(strings.ToLower(mod.Key), q) {
		return true
	}
	for _, kw := range mod.Keywords {
		if strings.Contains(strings.ToLower(kw), q) {
			return true
		}
	}
	return false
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

func viewPane(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, modules []shared.TabModule) {
	resetOpen := ui.NewSignal(false)
	kit.DangerConfirm(
		resetOpen,
		func() string {
			if mod := tabModuleAt(modules, st.Tab.Get()); mod != nil {
				return locales.SettingsResetPageTitle(mod.Label())
			}
			return ""
		},
		locales.SettingsResetPageBody(),
		locales.CommonCancel(), nil,
		locales.CommonResetDefault(),
		func() {
			if mod := tabModuleAt(modules, st.Tab.Peek()); mod != nil && mod.ResetDefaults != nil {
				mod.ResetDefaults(hub)
			}
		},
	)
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
					mod := tabModuleAt(modules, st.Tab.Get())
					if mod == nil {
						return
					}
					if mod.HeaderTitle != nil && mod.HeaderTitle(ts, hub, act) {
						return
					}
					ui.Row().Style(s.Gap(4), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						ui.Text(mod.Label()).Style(s.FontSize(func() float32 { return ts.FontPx(16) }), s.FontWeight(600), s.NoShrink(true))
						if mod.HeaderSuffix != nil {
							mod.HeaderSuffix(ts, hub, act)
						}
					})
				})
				ui.Spacer()
				ui.Dynamic(func() {
					mod := tabModuleAt(modules, st.Tab.Get())
					if mod != nil && mod.HeaderActions != nil {
						mod.HeaderActions(ts, hub, act)
					}
				})
				ui.Toolbar(func() {
					ui.Show(func() bool {
						mod := tabModuleAt(modules, st.Tab.Get())
						return mod != nil && mod.ResetDefaults != nil
					}, func() {
						theme.IconButton("rotate-ccw", locales.SettingsResetPage()).Key("settings-reset").OnClick(func() {
							resetOpen.Set(true)
						})
					})
					theme.CloseButton(locales.CommonClose()).Key("settings-close").OnClick(func() {
						for _, mod := range modules {
							if mod.OnClose != nil {
								mod.OnClose(hub)
							}
						}
						st.Open.Set(false)
					})
				}).Label(locales.SettingsActions()).Style(s.Padding(0), s.Gap(2), s.NoShrink(true))
			})
			ui.Divider()

			ui.DynamicOn(st.Tab.Get, func(tab int) {
				mod := tabModuleAt(modules, tab)
				if mod == nil {
					return
				}
				renderPane(ts, st, hub, act, tab, mod)
			})
		})
	})
}

func renderPane(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, tab int, mod *shared.TabModule) {
	failed := func() bool { return !st.Loading.Get() && st.LoadError.Get() != "" }
	content := func() {
		ui.Dynamic(func() {
			if st.Loading.Get() {
				kit.Skeleton(kit.SkeletonSettings)
				return
			}
			if mod.Render != nil {
				mod.Render(ts, hub, act)
			}
		})
	}
	ui.Show(failed, func() {
		ui.Column().Key(mod.PaneKey+":failed").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				errText := st.LoadError.Get()
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "settings-load-failed",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Icon:        "circle-alert",
					Title:       locales.EmptySettingsLoadFailedTitle(mod.Label()),
					Description: kit.FriendlyErrorDesc(errText, locales.EmptySettingsLoadFailedDesc()),
					Detail:      errText,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Key:     "settings-load-retry",
						Retry:   true,
						Busy:    st.Loading.Get,
						OnClick: func() { st.ReloadTab(hub, false) },
					},
				})
			})
		})
	}, func() {
		switch mod.Layout {
		case shared.PaneSplit:
			ui.Column().Key(mod.PaneKey).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(0, 0, 0, 20), s.Gap(12)).Children(content)
		case shared.PaneFull:
			ui.Column().Key(mod.PaneKey).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(content)
		default:
			shared.ScrollPane(fmt.Sprintf("settings-scroll:%d", tab), content)
		}
	})
}
