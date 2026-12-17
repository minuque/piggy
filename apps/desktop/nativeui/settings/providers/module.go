package providers

import (
	"context"
	"net/http"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func Module(host *shared.Host, st *State) shared.TabModule {
	st.Host = host
	return shared.TabModule{
		Key:     "models",
		Icon:    "cube",
		Label:   locales.SettingsTabModels,
		Layout:  shared.PaneSplit,
		PaneKey: "settings-providers-pane",
		HeaderSuffix: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			shared.HeaderSlash(ts)
			viewDefaultModelPicker(st, hub, act)
		},
		Load: func(hub *session.Hub, scope string, quiet bool) {
			if hub.Client == nil {
				return
			}
			host.StartLoad(hub, quiet, func(ctx context.Context) (func(), error) {
				var resp gateway.ProviderListPayload
				if err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/providers", nil, &resp); err != nil {
					return nil, err
				}
				return func() {
					st.Providers = resp.Providers
					st.DefaultModel = resp.DefaultModel
					st.CompactionDefaults = resp.CompactionDefaults
					st.UI.SyncSelection(resp.Providers)
					host.BumpData()
				}, nil
			})
		},
		OnLeave: func(hub *session.Hub, quiet bool) {
			st.UI.DefaultMenuOpen.Set(false)
		},
		OnReset: func(hub *session.Hub) {
			st.UI.DefaultMenuOpen.Set(false)
			resetProviderLogin(st, hub)
		},
		OnClose: func(hub *session.Hub) {
			resetProviderLogin(st, hub)
		},
		Render: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			viewProviders(ts, st, hub, act)
		},
	}
}
