package app

import (
	"context"
	"net/http"
	"net/url"

	s "github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func loadPreferencesTab(host *shared.Host, hub *session.Hub, quiet bool) {
	if hub.Client == nil {
		return
	}
	host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
		var resp struct {
			Preferences gateway.UserPreferences `json:"preferences"`
		}
		if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/preferences", nil, &resp); err != nil {
			return nil, err
		}
		return func() {
			hub.ApplyPreferences(resp.Preferences)
		}, nil
	})
}

func GeneralModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:      "general",
		Icon:     "settings",
		Label:    locales.SettingsTabGeneral,
		Keywords: []string{"about", "关于", "update", "更新", "version", "版本", "diagnostics", "诊断"},
		Layout:   shared.PaneScroll,
		NavBadge: func(ts *theme.ThemeState, act shared.Actions) (s.Color, bool) {
			if act.Updater == nil || act.Update == nil {
				return s.Transparent, false
			}
			if act.Update.Get().Latest == "" {
				return s.Transparent, false
			}
			return theme.AccentInk, true
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			loadPreferencesTab(host, hub, quiet)
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		OnReset: func(hub *session.Hub) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		ResetDefaults: func(hub *session.Hub) {
			resetGeneral(st, hub)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewGeneral(ts, st, hub, act)
		},
	}
}

func AppearanceModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:      "appearance",
		Icon:     "appearance",
		Label:    locales.SettingsTabAppearance,
		Keywords: []string{"chat", "对话", "sidebar", "侧栏", "composer", "输入框"},
		Layout:   shared.PaneScroll,
		Load: func(hub *session.Hub, scope string, quiet bool) {
			loadPreferencesTab(host, hub, quiet)
		},
		OnEnter: func(hub *session.Hub, quiet bool) {
			theme.EnsureSystemFontsLoaded(func() {
				hub.RunUI(func() {
					st.FontsRev.Update(func(v uint64) uint64 { return v + 1 })
				})
			})
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		OnReset: func(hub *session.Hub) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		ResetDefaults: func(hub *session.Hub) {
			resetAppearance(st, hub)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewAppearance(ts, st, hub, act)
		},
	}
}

func KeybindingsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:     "keybindings",
		Icon:    "keyboard",
		Label:   locales.SettingsTabKeybindings,
		Entries: keybindingEntries,
		Layout:  shared.PaneFull,
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.KeybindingsView
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/keybindings", nil, &resp); err != nil {
					return nil, err
				}
				return func() {
					hub.ApplyKeybindings(resp)
				}, nil
			})
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		OnReset: func(hub *session.Hub) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		ResetDefaults: func(hub *session.Hub) {
			hub.ResetKeybindings()
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewKeybindings(st, hub, act)
		},
	}
}

func CoreModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:     "core",
		Icon:    "cpu",
		Label:   locales.SettingsTabCore,
		Entries: func() []shared.SettingEntry { return coreEntries(st) },
		Layout:  shared.PaneScroll,
		NavBadge: func(ts *theme.ThemeState, act shared.Actions) (s.Color, bool) {
			if act.PiUpdate == nil {
				return s.Transparent, false
			}
			return PiNavDot(act.PiUpdate.Get())
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			apply := st.globalPi.beginLoad()
			freshSkills := st.skillWrites.mark()
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.PiSettingsPayload
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings?scope="+globalScope, nil, &resp); err != nil {
					return nil, err
				}
				var skills gateway.SkillScopePayload
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/skill-settings?scope="+globalScope, nil, &skills); err != nil {
					return nil, err
				}
				return func() {
					apply(resp)
					if freshSkills() {
						st.SkillCommands = skills.EnableSkillCommands
					}
					hub.SetHideThinkingBlock(st.globalPi.Data.HideThinkingBlock)
					host.BumpData()
				}, nil
			})
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		OnReset: func(hub *session.Hub) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		ResetDefaults: func(hub *session.Hub) {
			resetCore(st, hub)
		},
		OnClose: func(hub *session.Hub) {
			st.flushPiDrafts(hub, st.globalPi)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewPi(ts, st, hub, act)
		},
	}
}

func ProjectsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:     "projects",
		Icon:    "folders",
		Label:   locales.SettingsTabProjects,
		Entries: projectEntries,
		Scoped:  true,
		Layout:  shared.PaneFull,
		HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) bool {
			return shared.ViewProjectsBack(host, hub)
		},
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			shared.ViewProjectsScopeActions(host, act)
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			if scope == globalScope {
				host.Loading.Set(false)
				host.BumpData()
				return
			}
			if scope != st.projectPi.scope {
				st.ProjectTab.Set(projectTabGeneral)
				st.ProjectFilter.Set(0)
				st.ProjectFile.Set(0)
			}
			project := st.projectStore(scope)
			applyGlobal, applyOwn := st.globalPi.beginLoad(), project.beginLoad()
			applyInstructions := st.beginInstructionLoad()
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var global, own gateway.PiSettingsPayload
				var instructions gateway.ProjectInstructionsPayload
				for path, out := range map[string]any{
					"/api/v1/platform/pi-settings?scope=" + globalScope:                     &global,
					"/api/v1/platform/pi-settings?scope=" + url.QueryEscape(scope):          &own,
					"/api/v1/platform/project-instructions?scope=" + url.QueryEscape(scope): &instructions,
				} {
					if err := hub.Client.DoJSON(ctx, http.MethodGet, path, nil, out); err != nil {
						return nil, err
					}
				}
				return func() {
					applyGlobal(global)
					applyOwn(own)
					st.projectPi = project
					applyInstructions(scope, instructions.Files)
					host.BumpData()
				}, nil
			})
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		OnReset: func(hub *session.Hub) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		OnClose: func(hub *session.Hub) {
			st.flushPiDrafts(hub, st.projectPi)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewProjects(ts, st, hub, act)
		},
	}
}

func NotificationsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:      "notifications",
		Icon:     "bell",
		Label:    locales.SettingsTabNotifications,
		Keywords: []string{"sound", "提示音", "volume", "音量", "position", "位置", "toast", "提醒"},
		Layout:   shared.PaneScroll,
		Load: func(hub *session.Hub, scope string, quiet bool) {
			loadPreferencesTab(host, hub, quiet)
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		OnReset: func(hub *session.Hub) {
			st.IconPopOpen.Set(false)
			st.PiPopOpen.Set(false)
		},
		ResetDefaults: func(hub *session.Hub) {
			resetNotifications(st, hub)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewNotifications(st, hub, act)
		},
	}
}
