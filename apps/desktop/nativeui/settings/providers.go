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
		ui.Text(c, "暂无供应商配置").FontSize(13).TextColor(t.TextMuted)
		return
	}
	for _, p := range st.Providers {
		prov := p
		ui.Column(c).Key("prov:" + prov.ID).FillWidth().Padding(14, 16).Gap(10).Radius(10).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, prov.Name).FontSize(14).FontWeight(600)
				badge := "未配置"
				badgeColor := t.TextMuted
				if prov.Status.Configured {
					badge = "已配置"
					badgeColor = t.Success
				}
				ui.Text(c, badge).FontSize(11.5).TextColor(badgeColor).FontWeight(600)
				if res, ok := st.ProviderTest[prov.ID]; ok && res != "" {
					ui.Text(c, res).FontSize(11.5).TextColor(pal.Cyan)
				}
				ui.Spacer(c)
				if prov.Status.Configured {
					if ui.Button(c, "测试连通性").Key("test:" + prov.ID).Padding(3, 10).Clicked() {
						id := prov.ID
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
				}
			})

			if len(prov.Models) > 0 {
				limit := len(prov.Models)
				if limit > 8 {
					limit = 8
				}
				for _, m := range prov.Models[:limit] {
					model := m
					isDefault := st.DefaultModel != nil && st.DefaultModel.Provider == prov.ID && st.DefaultModel.ID == model.ID
					ui.Row(c).Key("pm:" + prov.ID + ":" + model.ID).FillWidth().Padding(5, 8).Radius(6).
						Background(t.Surface).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Text(c, model.ID).FontSize(12.5).MaxLines(1).Grow(1)
						if isDefault {
							ui.Text(c, "默认").FontSize(11).TextColor(t.Accent).FontWeight(600)
						} else if prov.Status.Configured {
							if ui.Button(c, "设为默认").Key("def:" + prov.ID + ":" + model.ID).Padding(2, 8).Clicked() {
								pid, mid := prov.ID, model.ID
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
						}
						en := model.Enabled
						c.Key("men:" + prov.ID + ":" + model.ID)
						if ui.Switch(c, &en).Changed() {
							pid, mid, nextEn := prov.ID, model.ID, en
							go func() {
								ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
								defer cancel()
								path := fmt.Sprintf("/api/v1/platform/providers/%s/models/%s/enabled", url.PathEscape(pid), url.PathEscape(mid))
								_ = hub.Client.DoJSON(ctx, http.MethodPut, path, map[string]bool{"enabled": nextEn}, nil)
								hub.RunUI(func() {
									st.LoadTab(hub, 1)
								})
							}()
						}
					})
				}
			}
		})
	}
}
