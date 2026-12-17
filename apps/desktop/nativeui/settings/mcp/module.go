package mcp

import (
	"context"
	"net/http"
	"net/url"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func Module(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	globalScope := func() string { return locales.SettingsScopeAllGlobal() }
	return shared.TabModule{
		Key:           "mcp",
		Icon:          "wrench",
		Label:         locales.SettingsTabMcp,
		Scoped:        true,
		ScopeAllLabel: globalScope,
		Layout:        shared.PaneSplit,
		PaneKey:       "settings-mcp-pane",
		HeaderSuffix:  shared.ScopeHeaderSuffix(host, globalScope),
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.McpScopePayload
				err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp?scope="+url.QueryEscape(scope), nil, &resp)
				var probes gateway.McpProbePayload
				_ = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp/probes?scope="+url.QueryEscape(scope), nil, &probes)
				if err != nil {
					return nil, err
				}
				return func() {
					st.Scope = resp
					if probes.Probes != nil {
						st.Probes = probes.Probes
					} else {
						st.Probes = make(map[string]gateway.McpProbeItem)
					}
					syncMcpSelection(st)
					host.BumpData()
					if mcpNeedsProbe(st) {
						probeMcpScope(st, hub, false)
					}
				}, nil
			})
		},
		OnReset: func(hub *session.Hub) {
			resetMcpLogin(st, hub)
		},
		OnClose: func(hub *session.Hub) {
			resetMcpLogin(st, hub)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewMcp(ts, st, hub, act)
		},
	}
}
