package settings

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewProviders(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	if len(st.Providers) == 0 {
		group(c, pal, "供应商", nil, nil, "暂无供应商配置")
		return
	}
	for _, p := range st.Providers {
		prov := p
		trailing := func() {
			badge, badgeColor := "未配置", t.TextMuted
			if prov.Status.Configured {
				badge, badgeColor = "已配置", t.Success
			}
			if res, ok := st.ProviderTest[prov.ID]; ok && res != "" {
				ui.Text(c, res).FontSize(12).TextColor(pal.Cyan).MaxLines(1)
			}
			ui.Text(c, badge).FontSize(12).TextColor(badgeColor).FontWeight(600)
			if prov.Status.Configured && ui.Button(c, "测试连通性").Key("test:"+prov.ID).Clicked() {
				testProvider(st, hub, prov.ID)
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
				row(c, "pm:"+prov.ID+":"+model.ID, model.ID, "", func() {
					isDefault := st.DefaultModel != nil && st.DefaultModel.Provider == prov.ID && st.DefaultModel.ID == model.ID
					if isDefault {
						ui.Text(c, "默认").FontSize(12).TextColor(t.Accent).FontWeight(600)
					} else if prov.Status.Configured && ui.Button(c, "设为默认").Key("def:"+prov.ID+":"+model.ID).Clicked() {
						setDefaultModel(st, hub, prov.ID, model.ID)
					}
					en := model.Enabled
					c.Key("men:" + prov.ID + ":" + model.ID)
					if ui.Switch(c, &en).Changed() {
						setModelEnabled(st, hub, prov.ID, model.ID, en)
					}
				})
			})
		}
		ui.Box(c).Key("prov:" + prov.ID).FillWidth().Children(func() {
			group(c, pal, prov.Name, trailing, rows, "没有可用模型")
		})
	}
}

func testProvider(st *State, hub *session.Hub, id string) {
	st.ProviderTest[id] = "测试中…"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var res gateway.ProviderTestPayload
		err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/test", map[string]string{"providerId": id}, &res)
		hub.RunUI(func() {
			if err != nil {
				st.ProviderTest[id] = "失败：" + err.Error()
			} else if res.OK {
				st.ProviderTest[id] = fmt.Sprintf("正常 (%dms)", res.LatencyMs)
			} else {
				st.ProviderTest[id] = "失败：" + res.Message
			}
		})
	}()
}

func setDefaultModel(st *State, hub *session.Hub, pid, mid string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp struct {
			DefaultModel *gateway.DefaultModelView `json:"defaultModel"`
		}
		err := hub.Client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/providers/default-model", map[string]string{
			"provider": pid,
			"modelId":  mid,
		}, &resp)
		hub.RunUI(func() {
			if err != nil {
				st.StatusMsg = err.Error()
				st.StatusError = true
				return
			}
			st.DefaultModel = resp.DefaultModel
			st.StatusMsg = "已更新默认模型：" + pid + "/" + mid
			st.StatusError = false
		})
	}()
}

func setModelEnabled(st *State, hub *session.Hub, pid, mid string, enabled bool) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		path := fmt.Sprintf("/api/v1/platform/providers/%s/models/%s/enabled", url.PathEscape(pid), url.PathEscape(mid))
		_ = hub.Client.DoJSON(ctx, http.MethodPut, path, map[string]bool{"enabled": enabled}, nil)
		hub.RunUI(func() {
			st.LoadTab(hub, 1)
		})
	}()
}
