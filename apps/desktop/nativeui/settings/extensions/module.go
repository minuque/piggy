package extensions

import (
	"context"
	"net/http"
	"net/url"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	entryExtensions = iota
	entrySkills
	entryPrompts
)

func (s *State) resetForEntry(cur int, quiet bool) {
	if !quiet || cur != entryExtensions {
		s.ExtensionsUI.resetDetail()
	}
	if !quiet || cur != entrySkills {
		s.SkillsUI.resetDetail()
	}
	if !quiet || cur != entryPrompts {
		s.PromptsUI.resetDetail()
	}
}

func resetAllDetails(st *State) {
	st.ExtensionsUI.resetDetail()
	st.SkillsUI.resetDetail()
	st.PromptsUI.resetDetail()
}

func ExtensionsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	globalScope := func() string { return locales.SettingsScopeAllGlobal() }
	return shared.TabModule{
		Key:           "extensions",
		Icon:          "memory-card",
		Label:         locales.SettingsTabExtensions,
		Scoped:        true,
		ScopeAllLabel: globalScope,
		Layout:        shared.PaneFull,
		PaneKey:       "settings-extensions-pane",
		Entries:       func() []shared.SettingEntry { return extensionEntries() },
		HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) bool {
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
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				shared.ViewDetailTitle(ts, locales.ExtBackToList(), "ext-back", extDisplayTitle(item), func() {
					st.ExtensionsUI.backToList()
				})
				if item.Core {
					kit.Tag(locales.ExtCoreBadge(), s.Palette.TextMuted, s.Palette.SurfaceHover).Tooltip(locales.ExtCoreHint())
				}
				extStateChips(item)
			})
			return true
		},
		HeaderSuffix: shared.ScopeHeaderSuffix(host, globalScope),
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewExtensionsTopActions(st, hub, act)
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.ExtensionScopePayload
				q := url.Values{"scope": {scope}}
				if loc := i18n.Locale(); loc != "" {
					q.Set("locale", loc)
				}
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions?"+q.Encode(), nil, &resp); err != nil {
					return nil, err
				}
				return func() {
					st.Extensions = resp
					host.BumpData()
				}, nil
			})
		},
		OnEnter: func(hub *session.Hub, quiet bool) {
			st.ExtensionsUI.onPage = true
			st.resetForEntry(entryExtensions, quiet)
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.ExtensionsUI.onPage = false
		},
		OnClose: func(hub *session.Hub) {
			st.ExtensionsUI.onPage = false
		},
		OnReset: func(hub *session.Hub) {
			resetAllDetails(st)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewExtensions(ts, st, hub, act)
		},
	}
}

func SkillsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	globalScope := func() string { return locales.SettingsScopeAllGlobal() }
	return shared.TabModule{
		Key:           "skills",
		Icon:          "zap",
		Label:         locales.SettingsTabSkills,
		Scoped:        true,
		ScopeAllLabel: globalScope,
		Layout:        shared.PaneFull,
		PaneKey:       "settings-skills-pane",
		Keywords:      []string{"skill", "folder", "技能", "目录"},
		HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) bool {
			if st.SkillsUI == nil {
				return false
			}
			sel := st.SkillsUI.SelectedPath.Get()
			if sel == "" {
				return false
			}
			st.DataRev.Get()
			row, ok := findSkill(st.Skills, sel)
			if !ok {
				return false
			}
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				shared.ViewDetailTitle(ts, locales.SettingsTabSkills(), "skill-back", skillKind.namePrefix+row.Name, func() {
					st.SkillsUI.backToList()
				})
				if !row.Own {
					kit.Tag(locales.ExtInheritedBadge(), s.Palette.TextMuted, s.Palette.SurfaceHover)
					kit.Tag(enabledText(row.Enabled), s.Palette.TextMuted, s.Palette.SurfaceHover)
				}
				resourceTags(ts, row)
			})
			return true
		},
		HeaderSuffix: shared.ScopeHeaderSuffix(host, globalScope),
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewSkillsTopActions(st, hub)
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.SkillScopePayload
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/skill-settings?scope="+url.QueryEscape(scope), nil, &resp); err != nil {
					return nil, err
				}
				return func() {
					st.Skills = resp
					host.BumpData()
				}, nil
			})
		},
		OnEnter: func(hub *session.Hub, quiet bool) {
			st.resetForEntry(entrySkills, quiet)
		},
		OnReset: func(hub *session.Hub) {
			resetAllDetails(st)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewSkills(ts, st, hub, act)
		},
	}
}

func PromptsModule(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	globalScope := func() string { return locales.SettingsScopeAllGlobal() }
	return shared.TabModule{
		Key:           "prompts",
		Icon:          "file-text",
		Label:         locales.SettingsTabPrompts,
		Scoped:        true,
		ScopeAllLabel: globalScope,
		Layout:        shared.PaneFull,
		PaneKey:       "settings-prompts-pane",
		Keywords:      []string{"prompt", "command", "提示词", "新建提示词", "命令"},
		HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) bool {
			if st.PromptsUI == nil {
				return false
			}
			sel := st.PromptsUI.SelectedPath.Get()
			if sel == "" {
				return false
			}
			st.DataRev.Get()
			row, ok := findPrompt(st.Prompts, sel)
			if !ok {
				return false
			}
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				shared.ViewDetailTitle(ts, locales.SettingsTabPrompts(), "prompt-back", promptKind.namePrefix+row.Name, func() {
					st.PromptsUI.backToList()
				})
				if !row.Own {
					kit.Tag(locales.ExtInheritedBadge(), s.Palette.TextMuted, s.Palette.SurfaceHover)
					kit.Tag(enabledText(row.Enabled), s.Palette.TextMuted, s.Palette.SurfaceHover)
				}
				resourceTags(ts, row)
			})
			return true
		},
		HeaderSuffix: shared.ScopeHeaderSuffix(host, globalScope),
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewPromptsTopActions(st, hub)
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.PromptScopePayload
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings?scope="+url.QueryEscape(scope), nil, &resp); err != nil {
					return nil, err
				}
				return func() {
					st.Prompts = resp
					host.BumpData()
				}, nil
			})
		},
		OnEnter: func(hub *session.Hub, quiet bool) {
			st.resetForEntry(entryPrompts, quiet)
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			if !quiet {
				st.PromptsUI.closeNew()
			}
		},
		OnClose: func(hub *session.Hub) {
			st.PromptsUI.closeNew()
		},
		OnReset: func(hub *session.Hub) {
			resetAllDetails(st)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewPrompts(ts, st, hub, act)
		},
	}
}

func extensionEntries() []shared.SettingEntry {
	entry := func(name string, title func() string, keywords ...string) shared.SettingEntry {
		return shared.SettingEntry{RowKey: "ext:" + name, Title: title, Group: locales.ExtGroupBuiltin, Keywords: append(keywords, name)}
	}
	return []shared.SettingEntry{
		entry("auto-rename", locales.ExtBuiltinAutoRename, "session name", "会话命名"),
		entry("model-tools", locales.ExtBuiltinModelTools, "image", "classify", "生图"),
		entry("board", locales.ExtBuiltinBoard, "excalidraw", "画板"),
		entry("genui", locales.ExtBuiltinGenui, "genui", "card", "卡片", "表单"),
		entry("prompt-suggestion", locales.ExtBuiltinPromptSuggestion, "suggestion", "建议"),
		entry("turn-summary", locales.ExtBuiltinTurnSummary, "summary", "总结"),
		entry("terminal", locales.ExtBuiltinTerminal, "shell", "终端"),
		entry("subagent", locales.ExtBuiltinSubagent, "agent", "子代理"),
		entry("agent-to-agent", locales.ExtBuiltinAgentToAgent, "a2a", "跨会话"),
		entry("dispatcher", locales.ExtBuiltinDispatcher, "dispatch", "调度"),
		entry("daily-notes", locales.ExtBuiltinDailyNotes, "daily", "笔记"),
	}
}
