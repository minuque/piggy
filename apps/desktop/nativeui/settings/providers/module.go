package providers

import (
	"context"
	"net/http"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
		HeaderTitle: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) bool {
			if !st.UI.Creating.Get() || st.UI.DefaultInHeader.Get() {
				return false
			}
			ui.Text(locales.ProviderAdd()).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold))
			return true
		},
		HeaderSuffix: func(ts *theme.ThemeState, hub *session.Hub, act shared.Actions) {
			ui.Text(locales.ProviderDefault()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.Padding(0, theme.Space2, 0, theme.Space4), s.NoShrink(true))
			picker := ui.Row().Style(s.Radius(theme.RadiusSM), s.NoShrink(true))
			picker.Children(func() { viewDefaultModelPicker(st, hub, act) })
			shared.Revealable(picker, rowDefaultModel)
		},
		Entries: providerEntries,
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

func providerEntries() []shared.SettingEntry {
	return []shared.SettingEntry{
		{RowKey: rowDefaultModel, Title: locales.DefaultModelTitle, Keywords: []string{"default model", "默认模型", "thinking", "思考强度"}},
		{RowKey: rowAPIKey, Title: locales.ProviderApiKey, Keywords: []string{"api key", "密钥", "token", "登录", "sign in", "Anthropic", "OpenAI", "Google", "OpenRouter", "DeepSeek", "Kimi", "MiniMax", "Groq", "Mistral"}},
		{RowKey: rowBaseURL, Title: locales.ProviderBaseUrl, Keywords: []string{"base url", "endpoint", "接口地址", "代理", "proxy", "中转"}},
	}
}
