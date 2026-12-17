package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func headerSlash(ts *theme.ThemeState) {
	ui.Text("/").Style(s.FontSize(func() float32 { return ts.FontPx(15) }), s.TextColor(s.Palette.TextMuted), s.Padding(0, 2))
}

func scopeHeaderSuffix(st *State, allLabel func() string) func(*theme.ThemeState, *session.Hub, Actions) {
	return func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
		headerSlash(ts)
		label := locales.SettingsScopeAllGlobal()
		if allLabel != nil {
			label = allLabel()
		}
		viewScopePicker(ts, st, hub, act, label)
	}
}

func buildTabModules(st *State) []shared.TabModule {
	closeTab := func(hub *session.Hub) {
		resetProviderLogin(st, hub)
		resetMcpLogin(st, hub)
	}
	globalScope := func() string { return locales.SettingsScopeAllGlobal() }
	modules := []shared.TabModule{
		tabGeneral: {
			Key:    "general",
			Icon:   "settings",
			Label:  locales.SettingsTabGeneral,
			Layout: shared.PaneScroll,
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewGeneral(st, hub, act)
			},
		},
		tabAppearance: {
			Key:    "appearance",
			Icon:   "appearance",
			Label:  locales.SettingsTabAppearance,
			Layout: shared.PaneScroll,
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewAppearance(ts, st, hub, act)
			},
		},
		tabKeybindings: {
			Key:    "keybindings",
			Icon:   "keyboard",
			Label:  locales.SettingsTabKeybindings,
			Layout: shared.PaneScroll,
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewKeybindings(st, hub, act)
			},
		},
		tabCore: {
			Key:           "core",
			Icon:          "cpu",
			Label:         locales.SettingsTabCore,
			Scoped:        true,
			ScopeAllLabel: globalScope,
			Layout:        shared.PaneScroll,
			NavBadge: func(ts *theme.ThemeState, act Actions) (s.Color, bool) {
				if act.PiUpdate == nil {
					return s.Transparent, false
				}
				return PiNavDot(act.PiUpdate.Get())
			},
			HeaderSuffix: scopeHeaderSuffix(st, globalScope),
			HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				ui.Show(func() bool {
					st.DataRev.Get()
					return len(st.piTextPatch(hub)) > 0
				}, func() {
					kit.PrimaryButton(locales.CommonSave()).Key("pi-text-save").OnClick(func() {
						if patch := st.piTextPatch(hub); len(patch) > 0 {
							st.PatchPiSettings(hub, patch)
						}
					})
				})
			},
			OnRefresh: func(hub *session.Hub, act Actions) {
				if act.PiUpdater != nil {
					act.PiUpdater.Check()
				}
			},
			OnClose: closeTab,
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewPi(ts, st, hub, act)
			},
		},
		tabModels: {
			Key:     "models",
			Icon:    "cube",
			Label:   locales.SettingsTabModels,
			Layout:  shared.PaneSplit,
			PaneKey: "settings-providers-pane",
			HeaderSuffix: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				headerSlash(ts)
				viewDefaultModelPicker(st, hub, act)
			},
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewProviders(ts, st, hub, act)
			},
		},
		tabExtensions: {
			Key:           "extensions",
			Icon:          "memory-card",
			Label:         locales.SettingsTabExtensions,
			Scoped:        true,
			ScopeAllLabel: globalScope,
			Layout:        shared.PaneFull,
			PaneKey:       "settings-extensions-pane",
			HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act Actions) bool {
				if st.ExtensionsUI == nil {
					return false
				}
				selPath := st.ExtensionsUI.SelectedPath.Get()
				if selPath == "" {
					return false
				}
				st.DataRev.Get()
				item, ok := findExtensionItem(st.Extensions, selPath)
				if !ok {
					return false
				}
				shared.ViewDetailTitle(ts, locales.ExtBackToList(), "ext-back", extDisplayTitle(item), func() {
					st.ExtensionsUI.backToList()
				})
				return true
			},
			HeaderSuffix: scopeHeaderSuffix(st, globalScope),
			HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewExtensionsTopActions(st, hub, act)
			},
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewExtensions(ts, st, hub, act)
			},
		},
		tabMcp: {
			Key:           "mcp",
			Icon:          "wrench",
			Label:         locales.SettingsTabMcp,
			Scoped:        true,
			ScopeAllLabel: globalScope,
			Layout:        shared.PaneSplit,
			PaneKey:       "settings-mcp-pane",
			HeaderSuffix:  scopeHeaderSuffix(st, globalScope),
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewMcp(ts, st, hub, act)
			},
		},
		tabSkills: {
			Key:           "skills",
			Icon:          "zap",
			Label:         locales.SettingsTabSkills,
			Scoped:        true,
			ScopeAllLabel: globalScope,
			Layout:        shared.PaneFull,
			PaneKey:       "settings-skills-pane",
			HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act Actions) bool {
				if st.SkillsUI == nil {
					return false
				}
				sel := st.SkillsUI.SelectedPath.Get()
				if sel == "" {
					return false
				}
				st.DataRev.Get()
				item, _, ok := findSkillItem(st.Skills, sel)
				if !ok {
					return false
				}
				shared.ViewDetailTitle(ts, locales.SettingsTabSkills(), "skill-back", item.Name, func() {
					st.SkillsUI.backToList()
				})
				return true
			},
			HeaderSuffix: scopeHeaderSuffix(st, globalScope),
			HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewSkillsTopActions(ts, st, hub, act)
			},
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewSkills(ts, st, hub, act)
			},
		},
		tabPrompts: {
			Key:           "prompts",
			Icon:          "file-text",
			Label:         locales.SettingsTabPrompts,
			Scoped:        true,
			ScopeAllLabel: globalScope,
			Layout:        shared.PaneFull,
			PaneKey:       "settings-prompts-pane",
			HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act Actions) bool {
				if st.PromptsUI == nil {
					return false
				}
				sel := st.PromptsUI.SelectedPath.Get()
				if sel == "" {
					return false
				}
				st.DataRev.Get()
				item, _, ok := findPromptItem(st.Prompts, sel)
				if !ok {
					return false
				}
				shared.ViewDetailTitle(ts, locales.SettingsTabPrompts(), "prompt-back", "/"+item.Name, func() {
					st.PromptsUI.backToList()
				})
				return true
			},
			HeaderSuffix: scopeHeaderSuffix(st, globalScope),
			HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewPromptsTopActions(ts, st, hub, act)
			},
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewPrompts(ts, st, hub, act)
			},
		},
		tabProjects: {
			Key:           "projects",
			Icon:          "folders",
			Label:         locales.SettingsTabProjects,
			Scoped:        true,
			ScopeAllLabel: locales.SettingsScopeAllProjects,
			Layout:        shared.PaneScroll,
			HeaderSuffix:  scopeHeaderSuffix(st, locales.SettingsScopeAllProjects),
			HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewProjectsScopeActions(st, hub, act)
			},
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewProjects(st, hub, act)
			},
		},
		tabNotifications: {
			Key:    "notifications",
			Icon:   "bell",
			Label:  locales.SettingsTabNotifications,
			Layout: shared.PaneScroll,
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewNotifications(st, hub, act)
			},
		},
		tabAbout: {
			Key:         "about",
			Icon:        "info",
			Label:       locales.SettingsTabAbout,
			Layout:      shared.PaneScroll,
			HideRefresh: true,
			NavBadge: func(ts *theme.ThemeState, act Actions) (s.Color, bool) {
				if act.Updater == nil || act.Update == nil {
					return s.Transparent, false
				}
				if act.Update.Get().Latest == "" {
					return s.Transparent, false
				}
				return s.Palette.Accent, true
			},
			Render: func(ts *theme.ThemeState, hub *session.Hub, act Actions) {
				viewAbout(ts, act)
			},
		},
	}
	for i := range modules {
		if modules[i].OnClose == nil {
			modules[i].OnClose = closeTab
		}
	}
	return modules
}
