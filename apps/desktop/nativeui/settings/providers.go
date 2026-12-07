package settings

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewProviders(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		if len(st.Providers) == 0 {
			group("供应商", nil, nil, "暂无供应商配置")
			return
		}
		for _, p := range st.Providers {
			prov := p
			trailing := func() {
				badge, badgeColor := "未配置", s.Palette.TextMuted
				if prov.Status.Configured {
					badge, badgeColor = "已配置", s.Palette.Success
				}
				if res, ok := st.ProviderTest[prov.ID]; ok && res != "" {
					ui.Text(res).Style(s.FontSize(12), s.TextColor(theme.Cyan), s.MaxLines(1))
				}
				ui.Text(badge).Style(s.FontSize(12), s.TextColor(badgeColor), s.FontWeight(600))
				if prov.Status.Configured {
					ui.Button("测试连通性").Key("test:"+prov.ID).OnClick(func() {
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
							ui.Text("默认").Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.FontWeight(600))
						} else if prov.Status.Configured {
							ui.Button("设为默认").Key("def:"+prov.ID+":"+model.ID).OnClick(func() {
								setDefaultModel(st, hub, prov.ID, model.ID)
							})
						}
						en := ui.NewSignal(model.Enabled)
						ui.Switch(en, "").Key("men:"+prov.ID+":"+model.ID).Label(model.ID).OnChange(func() {
							setModelEnabled(st, hub, prov.ID, model.ID, en.Peek())
						})
					})
				})
			}
			ui.Box().Key("prov:" + prov.ID).Style(s.Width(s.Fill)).Children(func() {
				group(prov.Name, trailing, rows, "没有可用模型")
			})
		}
	})
}

func testProvider(st *State, hub *session.Hub, id string) {
	st.ProviderTest[id] = "测试中…"
	st.bumpData()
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
			st.bumpData()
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
				st.StatusMsg.Set(err.Error())
				st.StatusError.Set(true)
				return
			}
			st.DefaultModel = resp.DefaultModel
			st.StatusMsg.Set("已更新默认模型：" + pid + "/" + mid)
			st.StatusError.Set(false)
			st.bumpData()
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
			st.LoadTab(hub, 2)
		})
	}()
}
