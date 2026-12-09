package settings

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewProviders(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		if len(st.Providers) == 0 {
			group(locales.ProvidersTitle(), nil, nil, locales.ProvidersEmpty())
			return
		}
		viewDefaultModel(st, hub)
		for _, p := range st.Providers {
			prov := p
			trailing := func() {
				badge, badgeColor := locales.ProviderNotConfigured(), s.Palette.TextMuted
				if prov.Status.Configured {
					badge, badgeColor = locales.ProviderConfigured(), s.Palette.Success
				}
				if res, ok := st.ProviderTest[prov.ID]; ok && res != "" {
					ui.Text(res).Style(s.FontSize(12), s.TextColor(theme.Cyan), s.MaxLines(1))
				}
				ui.Text(badge).Style(s.FontSize(12), s.TextColor(badgeColor), s.FontWeight(600))
				if prov.Status.Configured {
					ui.Button(locales.ProviderTest()).Key("test:" + prov.ID).OnClick(func() {
						testProvider(st, hub, prov.ID)
					})
				}
			}
			models := prov.Models
			if len(models) > 8 {
				models = models[:8]
			}
			rows := make([]func(), 0, len(models))
			for _, m := range models {
				model := m
				rows = append(rows, func() {
					row("pm:"+prov.ID+":"+model.ID, model.ID, "", func() {
						isDefault := st.DefaultModel != nil && st.DefaultModel.Provider == prov.ID && st.DefaultModel.ID == model.ID
						if isDefault {
							ui.Text(locales.ProviderDefault()).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.FontWeight(600))
						}
						en := ui.NewSignal(model.Enabled)
						ui.Switch(en, "").Key("men:" + prov.ID + ":" + model.ID).Label(model.ID).OnChange(func() {
							setModelEnabled(st, hub, prov.ID, model.ID, en.Peek())
						})
					})
				})
			}
			ui.Box().Key("prov:" + prov.ID).Style(s.Width(s.Fill)).Children(func() {
				group(prov.Name, trailing, rows, locales.ProviderNoModels())
			})
		}
	})
}

func testProvider(st *State, hub *session.Hub, id string) {
	st.ProviderTest[id] = locales.ProviderTesting()
	st.bumpData()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var res gateway.ProviderTestPayload
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/test", map[string]string{"providerId": id}, &res)
		hub.RunUI(func() {
			if err != nil {
				st.ProviderTest[id] = locales.ProviderTestFailed(err.Error())
			} else if res.OK {
				st.ProviderTest[id] = locales.ProviderTestOK(res.LatencyMs)
			} else {
				st.ProviderTest[id] = locales.ProviderTestFailed(res.Message)
			}
			st.bumpData()
		})
	}()
}

func viewDefaultModel(st *State, hub *session.Hub) {
	models := hub.AvailableModels()
	options := make([]string, 0, len(models))
	for _, m := range models {
		options = append(options, m.Provider+"/"+m.ID)
	}
	var current gateway.DefaultModelView
	if st.DefaultModel != nil {
		current = *st.DefaultModel
	}
	levels := []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}
	for _, m := range models {
		if m.Provider == current.Provider && m.ID == current.ID && len(m.SupportedThinkingLevels) > 0 {
			levels = m.SupportedThinkingLevels
		}
	}
	group(locales.DefaultModelTitle(), nil, []func(){
		func() {
			row("row-default-model", locales.DefaultModelTitle(), locales.DefaultModelDesc(), func() {
				sel := ui.NewSignal("")
				if current.ID != "" {
					sel.Set(current.Provider + "/" + current.ID)
				}
				ui.Select(sel, options).Key("default-model").Label(locales.DefaultModelTitle()).Style(s.Width(260)).OnChange(func() {
					provider, id, ok := strings.Cut(sel.Peek(), "/")
					if ok {
						setDefaultModel(st, hub, map[string]string{"provider": provider, "modelId": id})
					}
				})
			})
		},
		func() {
			row("row-default-thinking", locales.DefaultThinking(), locales.DefaultThinkingDesc(), func() {
				sel := ui.NewSignal(current.ThinkingLevel)
				ui.Select(sel, levels).Key("default-thinking").Label(locales.DefaultThinking()).Style(s.Width(180)).OnChange(func() {
					setDefaultModel(st, hub, map[string]string{"thinkingLevel": sel.Peek()})
				})
			})
		},
	}, "")
}

func setDefaultModel(st *State, hub *session.Hub, patch map[string]string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp struct {
			DefaultModel *gateway.DefaultModelView `json:"defaultModel"`
		}
		err := hub.Client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/providers/default-model", patch, &resp)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-default-model", "error", err.Error(), "")
				st.bumpData()
				return
			}
			st.DefaultModel = resp.DefaultModel
			st.Toast("settings-default-model", "success", locales.SettingsSaved(), "")
			st.bumpData()
		})
	}()
}

func setModelEnabled(st *State, hub *session.Hub, pid, mid string, enabled bool) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		path := fmt.Sprintf("/api/v1/platform/providers/%s/models/%s/enabled", url.PathEscape(pid), url.PathEscape(mid))
		err := hub.Client.DoJSON(ctx, http.MethodPut, path, map[string]bool{"enabled": enabled}, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-model-en", "error", err.Error(), "")
			} else {
				st.Toast("settings-model-en", "success", locales.SettingsSaved(), "")
			}
			st.LoadTab(hub, 2)
		})
	}()
}
