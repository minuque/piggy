package app

import (
	"context"
	"net/http"
	"net/url"
	"slices"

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

func generalEntries(autoUpdate, metrics bool) []shared.SettingEntry {
	entries := []shared.SettingEntry{
		{RowKey: "row-app-version", Title: locales.AboutTitle, Group: locales.AboutAppUpdates, Keywords: []string{"version", "版本", "update", "更新", "check", "检查更新"}},
		{RowKey: "row-update-auto", Title: locales.AboutAutoUpdate, Group: locales.AboutAppUpdates, Keywords: []string{"auto update", "自动更新", "upgrade", "升级"}},
		{RowKey: "row-language", Title: locales.GeneralLanguage, Group: locales.GeneralPrefs, Keywords: []string{"language", "语言", "locale", "中文", "english"}},
		{RowKey: "about-guide", Title: locales.AboutGuide, Group: locales.AboutProjectSupport, Keywords: []string{"guide", "onboarding", "指引", "引导", "教程"}},
		{RowKey: "about-changelog", Title: locales.AboutChangelog, Group: locales.AboutProjectSupport, Keywords: []string{"changelog", "release notes", "更新日志"}},
		{RowKey: "about-repo", Title: locales.AboutRepo, Group: locales.AboutProjectSupport, Keywords: []string{"github", "repository", "仓库", "源码"}},
		{RowKey: "about-license", Title: locales.AboutLicense, Group: locales.AboutProjectSupport, Keywords: []string{"license", "mit", "许可"}},
		{RowKey: "row-metrics", Title: locales.GeneralMetrics, Group: locales.GeneralDiagnostics, Keywords: []string{"performance", "metrics", "性能", "内存", "memory", "fps", "帧"}},
	}
	return slices.DeleteFunc(entries, func(e shared.SettingEntry) bool {
		return e.RowKey == "row-update-auto" && !autoUpdate || e.RowKey == "row-metrics" && !metrics
	})
}

func GeneralModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	var autoUpdate, metrics bool
	return shared.TabModule{
		Key:      "general",
		Icon:     "settings",
		Label:    locales.SettingsTabGeneral,
		Keywords: []string{"about", "关于", "update", "更新", "version", "版本", "diagnostics", "诊断"},
		Entries:  func() []shared.SettingEntry { return generalEntries(autoUpdate, metrics) },
		Layout:   shared.PaneScroll,
		NavBadge: func(ts *theme.ThemeState, act shared.Actions) (s.Color, bool) {
			autoUpdate, metrics = act.Updater != nil, act.ShowMetrics != nil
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

func appearanceEntries() []shared.SettingEntry {
	return []shared.SettingEntry{
		{RowKey: "row-theme", Title: locales.AppearanceMode, Group: locales.AppearanceThemeLayout, Keywords: []string{"theme", "主题", "dark", "light", "深色", "浅色", "模式"}},
		{RowKey: "pref-light-theme", Title: locales.AppearanceLightTheme, Group: locales.AppearanceThemeLayout, Keywords: []string{"light theme", "浅色主题", "配色"}},
		{RowKey: "pref-dark-theme", Title: locales.AppearanceDarkTheme, Group: locales.AppearanceThemeLayout, Keywords: []string{"dark theme", "深色主题", "配色"}},
		{RowKey: "row-glass", Title: locales.AppearanceGlass, Group: locales.AppearanceThemeLayout, Keywords: []string{"glass", "blur", "玻璃", "透明", "毛玻璃"}},
		{RowKey: "row-sidebar-mode", Title: locales.AppearanceSidebarMode, Group: locales.WorkspaceChat, Keywords: []string{"sidebar", "侧栏", "folders", "inbox"}},
		{RowKey: "row-sidebar-working", Title: locales.AppearanceSidebarWorking, Group: locales.WorkspaceChat, Keywords: []string{"sidebar", "侧栏", "working", "进行中"}},
		{RowKey: "row-composer-rich-text", Title: locales.GeneralComposerRichText, Group: locales.WorkspaceChat, Keywords: []string{"composer", "markdown", "输入框", "富文本"}},
		{RowKey: "row-chat-width", Title: locales.AppearanceChatWidth, Group: locales.WorkspaceChat, Keywords: []string{"width", "宽度", "对话", "chat"}},
		{RowKey: "row-ui-font", Title: locales.AppearanceUIFont, Group: locales.AppearanceFonts, Keywords: []string{"font", "字体", "interface", "界面"}},
		{RowKey: "row-ui-size", Title: locales.AppearanceUISize, Group: locales.AppearanceFonts, Keywords: []string{"font size", "字号", "界面"}},
		{RowKey: "row-md-font", Title: locales.AppearanceMdFont, Group: locales.AppearanceFonts, Keywords: []string{"font", "字体", "markdown", "正文"}},
		{RowKey: "row-md-size", Title: locales.AppearanceMdSize, Group: locales.AppearanceFonts, Keywords: []string{"font size", "字号", "markdown", "正文"}},
		{RowKey: "row-code-font", Title: locales.AppearanceCodeFont, Group: locales.AppearanceFonts, Keywords: []string{"font", "字体", "code", "代码", "monospace", "等宽"}},
		{RowKey: "row-code-size", Title: locales.AppearanceCodeSize, Group: locales.AppearanceFonts, Keywords: []string{"font size", "字号", "code", "代码"}},
	}
}

func AppearanceModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:      "appearance",
		Icon:     "appearance",
		Label:    locales.SettingsTabAppearance,
		Keywords: []string{"chat", "对话", "sidebar", "侧栏", "composer", "输入框"},
		Entries:  appearanceEntries,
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

func notificationEntries() []shared.SettingEntry {
	return []shared.SettingEntry{
		{RowKey: "row-session-notify", Title: locales.NotifySession, Group: locales.SettingsTabNotifications, Keywords: []string{"notification", "通知", "mute", "静音", "总开关", "勿扰"}},
		{RowKey: "row-notify", Title: locales.NotifySystem, Group: locales.SettingsTabNotifications, Keywords: []string{"native", "desktop", "系统通知", "原生", "桌面通知"}},
		{RowKey: "row-notify-complete", Title: locales.NotifyComplete, Group: locales.NotifySectionEvents, Keywords: []string{"done", "finished", "完成", "sound", "提示音"}},
		{RowKey: "row-notify-input", Title: locales.NotifyInput, Group: locales.NotifySectionEvents, Keywords: []string{"input", "waiting", "输入", "确认", "sound", "提示音"}},
		{RowKey: "row-notify-error", Title: locales.NotifyError, Group: locales.NotifySectionEvents, Keywords: []string{"error", "disconnect", "出错", "断线", "sound", "提示音"}},
		{RowKey: "row-notify-session-pos", Title: locales.NotifySessionPos, Group: locales.NotifySectionInApp, Keywords: []string{"position", "card", "位置", "卡片"}},
		{RowKey: "row-notify-toast-pos", Title: locales.NotifyToastPos, Group: locales.NotifySectionInApp, Keywords: []string{"position", "toast", "位置", "提醒"}},
		{RowKey: "row-notify-sound", Title: locales.NotifySoundEnable, Group: locales.NotifySectionInApp, Keywords: []string{"sound", "volume", "声音", "提示音", "音量"}},
	}
}

func NotificationsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:      "notifications",
		Icon:     "bell",
		Label:    locales.SettingsTabNotifications,
		Keywords: []string{"sound", "提示音", "volume", "音量", "position", "位置", "toast", "提醒"},
		Entries:  notificationEntries,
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
