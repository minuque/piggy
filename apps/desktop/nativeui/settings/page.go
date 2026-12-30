package settings

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/app"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/archive"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/mcp"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/providers"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	tabGeneral = iota
	tabAppearance
	tabNotifications
	tabKeybindings
	tabModels
	tabCore
	tabExtensions
	tabMcp
	tabSkills
	tabPrompts
	tabProjects
	tabArchive
)

const headerHeight = theme.ControlXL + theme.Space4

func navSectionTitle(tab int) func() string {
	switch tab {
	case tabGeneral:
		return locales.SettingsNavApp
	case tabModels:
		return locales.SettingsNavAgent
	case tabProjects:
		return locales.SettingsNavWorkspace
	}
	return nil
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	st.Host.ToastFn = act.Toast
	modules := st.modules
	ui.Watch(st.Open.Get, func(open, was bool) {
		if was && !open {
			closeModules(hub, modules)
		}
	})
	kit.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(theme.Scrim), kit.DialogBackdropMotion())
		panel.Style(
			theme.PageDialogSurface(),
			kit.DialogPanelMotion(),
			s.Background(theme.FrameBg),
		).Label(locales.SettingsTitle())
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			viewNav(ts, st, hub, act, modules)
			viewPane(ts, st, hub, act, modules)
		})
	})
	app.ViewProjectDeleteConfirm(st.State, hub, act)
	providers.ViewConfirms(st.providers, hub)
	mcp.ViewDeleteConfirm(st.mcp, hub)
	archive.ViewDeleteConfirm(st.archive, hub, act)
}

func closeModules(hub *session.Hub, modules []shared.TabModule) {
	for _, mod := range modules {
		if mod.OnClose != nil {
			mod.OnClose(hub)
		}
	}
}

func tabModuleAt(modules []shared.TabModule, tab int) *shared.TabModule {
	if tab < 0 || tab >= len(modules) {
		return nil
	}
	return &modules[tab]
}

type navHit struct {
	tab     int
	page    bool
	entries []shared.SettingEntry
}

func containsQuery(query string, values ...string) bool {
	return slices.ContainsFunc(values, func(v string) bool { return strings.Contains(strings.ToLower(v), query) })
}

func searchNav(modules []shared.TabModule, query string) []navHit {
	q := strings.ToLower(strings.TrimSpace(query))
	var hits []navHit
	for i, mod := range modules {
		hit := navHit{tab: i}
		if mod.Entries != nil {
			for _, e := range mod.Entries() {
				if containsQuery(q, e.Title()) || containsQuery(q, e.Keywords...) {
					hit.entries = append(hit.entries, e)
				}
			}
		}
		hit.page = containsQuery(q, mod.Label(), mod.Key) || len(hit.entries) == 0 && containsQuery(q, mod.Keywords...)
		if hit.page || len(hit.entries) > 0 {
			hits = append(hits, hit)
		}
	}
	return hits
}

func matchSpans(title, query string) []ui.Span {
	q := strings.ToLower(strings.TrimSpace(query))
	lower := strings.ToLower(title)
	at := strings.Index(lower, q)
	if q == "" || at < 0 || len(lower) != len(title) {
		return []ui.Span{{Text: title}}
	}
	end := at + len(q)
	return []ui.Span{{Text: title[:at]}, {Text: title[at:end], Style: s.TextColor(theme.AccentInk)}, {Text: title[end:]}}
}

func viewNav(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, modules []shared.TabModule) {
	material := theme.GlassMaterial(ts)
	ui.Column().Style(s.Width(232), s.Height(s.Fill), s.Padding(theme.Space4, 0, theme.Space3, 0), s.Gap(theme.Space1)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Padding(0, theme.Space3, theme.Space2, theme.Space3), s.NoShrink(true)).Children(func() {
			kit.SearchField(st.NavQuery, locales.SettingsSearch(), "settings-search").Style(s.Width(s.Fill))
		})
		searching := func() bool { return strings.TrimSpace(st.NavQuery.Get()) != "" }
		noMatch := func() bool { return searching() && len(searchNav(modules, st.NavQuery.Get())) == 0 }
		ui.Show(noMatch, func() {
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(0, theme.Space3)).Children(func() {
				ui.Dynamic(func() {
					kit.EmptyState(kit.EmptyStateSpec{
						Key:   "settings-nav-no-match",
						Size:  kit.EmptyRow,
						Kind:  kit.EmptyNoResults,
						Title: locales.EmptySettingsNavNoMatch(strings.TrimSpace(st.NavQuery.Get())),
					})
				})
			})
		}, func() {
			ui.ScrollView().Key("settings-nav-list").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Space3, theme.Space1, theme.Space3), s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Show(searching, func() {
						ui.Dynamic(func() {
							viewNavHits(ts, st, hub, act, modules, material)
						})
					}, func() {
						for i := range modules {
							if title := navSectionTitle(i); title != nil {
								navHeading(title())
							}
							navPageButton(ts, st, hub, act, modules, i, material)
						}
					})
				})
			})
		})
		if act.OpenPath != nil {
			label := locales.SettingsOpenConfigFile()
			openBtn := ui.ButtonBase().Key("settings-open-config").Label(label).Style(
				s.AlignSelf(s.Center),
				s.Padding(theme.Space2, theme.Space3),
				s.Radius(theme.RadiusMD),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
				s.NoShrink(true),
			).OnClick(func() { openPreferencesFile(hub, act.OpenPath) })
			openBtn.Children(func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					theme.GlyphFor(openBtn, "code", theme.IconLG, s.Palette.TextMuted).Style(theme.GlyphTextIcon(theme.TextMD))
					ui.Text(label).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
				})
			})
		}
	})
}

func navHeading(title string) {
	ui.Text(title).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Padding(theme.Space3, theme.Space3, theme.Space1, theme.Space3))
}

func navButton(key, label string, material func() bool, active func() bool) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3),
		s.Radius(theme.RadiusMD),
		theme.SidebarHover(material),
		s.Background(func() s.Color {
			if active() {
				return theme.SidebarRaisedBg(material())
			}
			return s.Transparent
		}),
		theme.RaisedLift(active),
	)
}

func viewNavHits(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, modules []shared.TabModule, material func() bool) {
	query := st.NavQuery.Get()
	for _, hit := range searchNav(modules, query) {
		i := hit.tab
		mod := modules[i]
		if hit.page {
			navPageButton(ts, st, hub, act, modules, i, material)
		} else {
			navHeading(mod.Label())
		}
		for _, entry := range hit.entries {
			title := entry.Title()
			pick := mod.Key + "/" + entry.RowKey
			active := func() bool { return st.Tab.Get() == i && st.navPick.Get() == pick }
			btn := navButton("sentry:"+pick, title, material, active)
			btn.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					kit.CutTip(ui.Spans(matchSpans(title, query)).Style(theme.Text(theme.TextMD), s.MaxLines(1), s.Grow(1), s.MinWidth(0)))
					if entry.Group != nil {
						ui.Text(entry.Group()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					}
				})
			})
			btn.OnClick(func() {
				if st.Tab.Peek() != i {
					st.LoadTab(hub, i)
				}
				st.navPick.Set(pick)
				shared.Reveal(entry.RowKey)
			})
		}
	}
}

func navPageButton(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, modules []shared.TabModule, i int, material func() bool) {
	mod := modules[i]
	label := mod.Label()
	isActive := func() bool { return st.Tab.Get() == i }
	btn := navButton("stab:"+mod.Key, label, material, isActive)
	btn.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.GlyphForFunc(btn, func() string { return mod.Icon }, theme.IconLG, func() s.Color {
				if isActive() {
					return s.Palette.Text
				}
				return s.Palette.TextMuted
			}).Style(theme.GlyphTextIcon(theme.TextLG))
			ui.Text(label).Style(
				theme.Text(theme.TextLG),
				s.TextColor(func() s.Color {
					if isActive() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
				s.FontWeight(func() s.Weight {
					if isActive() {
						return theme.WeightSemibold
					}
					return theme.WeightRegular
				}),
			)
			if mod.NavBadge != nil {
				ui.Show(func() bool {
					_, ok := mod.NavBadge(ts, act)
					return ok
				}, func() {
					ui.Spacer()
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(theme.RadiusXS), s.Background(func() s.Color {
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
	ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Padding(theme.Space2, theme.Space2, theme.Space2, 0)).Children(func() {
		theme.GlassPane(ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Overflow(s.Clip),
		), theme.RadiusLG, theme.GlassMaterial(ts)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(headerHeight), s.NoShrink(true), s.Padding(0, theme.Space4, 0, theme.Space7), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					mod := tabModuleAt(modules, st.Tab.Get())
					if mod == nil {
						return
					}
					if mod.HeaderTitle != nil && mod.HeaderTitle(ts, hub, act) {
						return
					}
					ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						ui.Text(mod.Label()).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.NoShrink(true))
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
						st.Open.Set(false)
					})
				}).Label(locales.SettingsActions()).Style(s.Padding(0), s.Gap(theme.SpaceHalf), s.NoShrink(true))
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
	showSkeleton := kit.DelayedLoading(st.Loading.Get)
	failed := func() bool { return !st.Loading.Get() && st.LoadError.Get() != "" }
	content := func() {
		ui.Dynamic(func() {
			if showSkeleton.Get() {
				kit.Skeleton(kit.SkeletonSettings)
				return
			}
			if st.Loading.Get() {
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
				var secondary *kit.EmptyAction
				if act.OpenPath != nil {
					secondary = &kit.EmptyAction{
						Label:   locales.SettingsOpenConfigFile(),
						Key:     "settings-load-open-config",
						OnClick: func() { openPreferencesFile(hub, act.OpenPath) },
					}
				}
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "settings-load-failed",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Figure:      hairline.Query,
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
					Secondary: secondary,
				})
			})
		})
	}, func() {
		switch mod.Layout {
		case shared.PaneSplit:
			ui.Column().Key(mod.PaneKey).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(0, 0, 0, theme.Space5), s.Gap(theme.Space3)).Children(content)
		case shared.PaneFull:
			ui.Column().Key(mod.PaneKey).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(content)
		default:
			shared.ScrollPane(fmt.Sprintf("settings-scroll:%d", tab), content)
		}
	})
}
