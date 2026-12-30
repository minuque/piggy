package app

import (
	"context"
	"net/http"
	"net/url"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func GlobalScope() string {
	return locales.SettingsScopeAllGlobal()
}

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
		Key:           "core",
		Icon:          "cpu",
		Label:         locales.SettingsTabCore,
		Scoped:        true,
		ScopeAllLabel: GlobalScope,
		Layout:        shared.PaneScroll,
		NavBadge: func(ts *theme.ThemeState, act shared.Actions) (s.Color, bool) {
			if act.PiUpdate == nil {
				return s.Transparent, false
			}
			return PiNavDot(act.PiUpdate.Get())
		},
		HeaderSuffix: shared.ScopeHeaderSuffix(host, GlobalScope),
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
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
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.PiSettingsPayload
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings?scope="+url.QueryEscape(scope), nil, &resp); err != nil {
					return nil, err
				}
				return func() {
					st.syncPiSignals(resp)
					if scope == "global" {
						hub.SetHideThinkingBlock(resp.HideThinkingBlock)
					}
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
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewPi(ts, st, hub, act)
		},
	}
}

func ProjectsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	allProjects := func() string { return locales.SettingsScopeAllProjects() }
	return shared.TabModule{
		Key:           "projects",
		Icon:          "folders",
		Label:         locales.SettingsTabProjects,
		Scoped:        true,
		ScopeAllLabel: allProjects,
		Layout:        shared.PaneFull,
		HeaderSuffix:  shared.ScopeHeaderSuffix(host, allProjects),
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			shared.ViewProjectsScopeActions(host, hub, act)
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			if scope == "global" {
				host.Loading.Set(false)
				host.BumpData()
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var piResp gateway.PiSettingsPayload
				var instrResp gateway.ProjectInstructionsPayload
				err1 := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings?scope="+url.QueryEscape(scope), nil, &piResp)
				err2 := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/project-instructions?scope="+url.QueryEscape(scope), nil, &instrResp)
				if err1 != nil {
					return nil, err1
				}
				if err2 != nil {
					return nil, err2
				}
				return func() {
					st.syncPiSignals(piResp)
					st.syncInstructionDrafts(instrResp.Files)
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
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewProjects(st, hub, act)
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
