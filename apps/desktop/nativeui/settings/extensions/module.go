package extensions

import (
	"context"
	"net/http"
	"net/url"

	"github.com/egoist/mygo/i18n"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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
			shared.ViewDetailTitle(ts, locales.ExtBackToList(), "ext-back", extDisplayTitle(item), func() {
				st.ExtensionsUI.backToList()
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
					refreshExtensionDrawers(st, hub)
					host.BumpData()
				}, nil
			})
		},
		OnEnter: func(hub *session.Hub, quiet bool) {
			st.resetForEntry(entryExtensions, quiet)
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
		HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) bool {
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
		HeaderSuffix: shared.ScopeHeaderSuffix(host, globalScope),
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewSkillsTopActions(ts, st, hub, act)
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
		HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) bool {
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
		HeaderSuffix: shared.ScopeHeaderSuffix(host, globalScope),
		HeaderActions: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewPromptsTopActions(ts, st, hub, act)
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
		OnReset: func(hub *session.Hub) {
			resetAllDetails(st)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewPrompts(ts, st, hub, act)
		},
	}
}
