package nativeui

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type AppUpdateInfo struct {
	Supported bool
	Auto      bool
	Phase     string
	Failure   string
	Version   string
	Latest    string
	Progress  float64
}

type UpdaterPort interface {
	State() AppUpdateInfo
	SetAuto(auto bool)
	Check(ctx context.Context)
	Download(ctx context.Context)
	Install()
}

type PreferencesView struct {
	Theme       string `json:"theme"`
	ChatWidth   string `json:"chatWidth"`
	Notify      bool   `json:"notify"`
	NotifyInput bool   `json:"notifyInput"`
	NotifyError bool   `json:"notifyError"`
	UserName    string `json:"userName"`
	Locale      string `json:"locale"`
}

type ProviderModelItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Reasoning     bool   `json:"reasoning"`
	ContextWindow int    `json:"contextWindow"`
	Enabled       bool   `json:"enabled"`
}

type ProviderItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	BaseURL string `json:"baseUrl,omitempty"`
	API     string `json:"api,omitempty"`
	Status  struct {
		Configured bool    `json:"configured"`
		Source     *string `json:"source"`
		Hint       *string `json:"hint"`
	} `json:"status"`
	Models []ProviderModelItem `json:"models"`
}

type ProviderListPayload struct {
	Providers    []ProviderItem    `json:"providers"`
	DefaultModel *DefaultModelView `json:"defaultModel"`
}

type ProviderTestPayload struct {
	OK        bool   `json:"ok"`
	LatencyMs int    `json:"latencyMs,omitempty"`
	Message   string `json:"message,omitempty"`
}

type PiSettingsPayload struct {
	File              string `json:"file"`
	SteeringMode      string `json:"steeringMode"`
	Transport         string `json:"transport"`
	HTTPProxy         string `json:"httpProxy"`
	ShellPath         string `json:"shellPath"`
	HideThinkingBlock bool   `json:"hideThinkingBlock"`
	Compaction        struct {
		Enabled          bool `json:"enabled"`
		ReserveTokens    int  `json:"reserveTokens"`
		KeepRecentTokens int  `json:"keepRecentTokens"`
	} `json:"compaction"`
	Images struct {
		AutoResize  bool `json:"autoResize"`
		BlockImages bool `json:"blockImages"`
	} `json:"images"`
}

type McpServerItem struct {
	Name      string `json:"name"`
	Transport string `json:"transport"`
	Enabled   bool   `json:"enabled"`
	Exposure  string `json:"exposure"`
}

type McpScopePayload struct {
	File      string          `json:"file"`
	Servers   []McpServerItem `json:"servers"`
	Inherited []McpServerItem `json:"inherited"`
}

type McpProbeItem struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Tools  []struct {
		Name string `json:"name"`
	} `json:"tools"`
}

type McpProbePayload struct {
	Probes map[string]McpProbeItem `json:"probes"`
}

type ExtensionItem struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Source    string `json:"source"`
	Scope     string `json:"scope"`
	PiEnabled bool   `json:"piEnabled"`
	Enabled   bool   `json:"enabled"`
}

type ExtensionScopePayload struct {
	Builtin    []ExtensionItem `json:"builtin"`
	Extensions []ExtensionItem `json:"extensions"`
	Inherited  []ExtensionItem `json:"inherited"`
}

type SkillItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	FilePath    string `json:"filePath"`
	Enabled     bool   `json:"enabled"`
}

type SkillScopePayload struct {
	Skills              []SkillItem `json:"skills"`
	Inherited           []SkillItem `json:"inherited"`
	EnableSkillCommands bool        `json:"enableSkillCommands"`
}

type PromptTemplateItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	FilePath    string `json:"filePath"`
	Enabled     bool   `json:"enabled"`
}

type PromptScopePayload struct {
	Prompts   []PromptTemplateItem `json:"prompts"`
	Inherited []PromptTemplateItem `json:"inherited"`
}

type SettingsState struct {
	Open         bool
	Tab          int
	ScopeIdx     int
	Loading      bool
	StatusMsg    string
	StatusError  bool
	Prefs        PreferencesView
	Providers    []ProviderItem
	DefaultModel *DefaultModelView
	ProviderTest map[string]string
	Pi           PiSettingsPayload
	Mcp          McpScopePayload
	McpProbes    map[string]McpProbeItem
	Extensions   ExtensionScopePayload
	Skills       SkillScopePayload
	Prompts      PromptScopePayload
}

func (w *Workbench) settingsScope() string {
	if w.settings.ScopeIdx == 1 {
		if cwd := w.activeCwd(); cwd != "" {
			return cwd
		}
	}
	return "global"
}

func (w *Workbench) openSettings() {
	w.settings.Open = true
	if w.settings.ProviderTest == nil {
		w.settings.ProviderTest = make(map[string]string)
	}
	if w.settings.McpProbes == nil {
		w.settings.McpProbes = make(map[string]McpProbeItem)
	}
	w.loadSettingsTab(w.settings.Tab)
}

func (w *Workbench) loadSettingsTab(tab int) {
	if w.client == nil {
		return
	}
	w.settings.Tab = tab
	w.settings.Loading = true
	w.settings.StatusMsg = ""
	w.settings.StatusError = false
	scope := w.settingsScope()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		switch tab {
		case 0:
			var resp struct {
				Preferences PreferencesView `json:"preferences"`
			}
			err = w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/preferences", nil, &resp)
			w.runUI(func() {
				w.settings.Loading = false
				if err != nil {
					w.settings.StatusMsg = err.Error()
					w.settings.StatusError = true
					return
				}
				w.settings.Prefs = resp.Preferences
			})
		case 1:
			var resp ProviderListPayload
			err = w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/providers", nil, &resp)
			w.runUI(func() {
				w.settings.Loading = false
				if err != nil {
					w.settings.StatusMsg = err.Error()
					w.settings.StatusError = true
					return
				}
				w.settings.Providers = resp.Providers
				w.settings.DefaultModel = resp.DefaultModel
			})
		case 2:
			var resp PiSettingsPayload
			err = w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings", nil, &resp)
			w.runUI(func() {
				w.settings.Loading = false
				if err != nil {
					w.settings.StatusMsg = err.Error()
					w.settings.StatusError = true
					return
				}
				w.settings.Pi = resp
			})
		case 3:
			var resp McpScopePayload
			err = w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp?scope="+url.QueryEscape(scope), nil, &resp)
			var probes McpProbePayload
			_ = w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp/probes?scope="+url.QueryEscape(scope), nil, &probes)
			w.runUI(func() {
				w.settings.Loading = false
				if err != nil {
					w.settings.StatusMsg = err.Error()
					w.settings.StatusError = true
					return
				}
				w.settings.Mcp = resp
				if probes.Probes != nil {
					w.settings.McpProbes = probes.Probes
				}
			})
		case 4:
			var resp ExtensionScopePayload
			err = w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions?scope="+url.QueryEscape(scope), nil, &resp)
			w.runUI(func() {
				w.settings.Loading = false
				if err != nil {
					w.settings.StatusMsg = err.Error()
					w.settings.StatusError = true
					return
				}
				w.settings.Extensions = resp
			})
		case 5:
			var sk SkillScopePayload
			var pr PromptScopePayload
			err1 := w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/skill-settings?scope="+url.QueryEscape(scope), nil, &sk)
			err2 := w.client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings?scope="+url.QueryEscape(scope), nil, &pr)
			w.runUI(func() {
				w.settings.Loading = false
				if err1 != nil {
					w.settings.StatusMsg = err1.Error()
					w.settings.StatusError = true
					return
				}
				if err2 != nil {
					w.settings.StatusMsg = err2.Error()
					w.settings.StatusError = true
					return
				}
				w.settings.Skills = sk
				w.settings.Prompts = pr
			})
		}
	}()
}

func (w *Workbench) patchPreferences(patch map[string]any) {
	if w.client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp struct {
			Preferences PreferencesView `json:"preferences"`
		}
		if err := w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/preferences", patch, &resp); err != nil {
			w.runUI(func() {
				w.settings.StatusMsg = "保存偏好失败：" + err.Error()
				w.settings.StatusError = true
			})
			return
		}
		w.runUI(func() {
			w.settings.Prefs = resp.Preferences
			w.settings.StatusMsg = "已保存"
			w.settings.StatusError = false
			switch resp.Preferences.Theme {
			case "light":
				w.themeOverride = 1
			case "dark":
				w.themeOverride = 2
			default:
				w.themeOverride = 0
			}
		})
	}()
}

func (w *Workbench) patchPiSettings(patch map[string]any) {
	if w.client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp PiSettingsPayload
		if err := w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/pi-settings", patch, &resp); err != nil {
			w.runUI(func() {
				w.settings.StatusMsg = "保存 Pi 设置失败：" + err.Error()
				w.settings.StatusError = true
			})
			return
		}
		w.runUI(func() {
			w.settings.Pi = resp
			w.settings.StatusMsg = "已写入 " + resp.File
			w.settings.StatusError = false
		})
	}()
}

func (w *Workbench) viewSettings(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Column(c).Fill().Background(t.Background).Children(func() {
		ui.Row(c).Height(h).Padding(0, bar.Right+16, 0, 14).Gap(10).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
			if ui.Button(c, "返回工作台").Key("settings-back").Padding(4, 10).Clicked() {
				w.settings.Open = false
			}
			ui.Text(c, "设置").FontSize(14).FontWeight(600)
			ui.Spacer(c)
			if w.settings.Tab >= 3 {
				c.Key("settings-scope")
				if ui.Segmented(c, &w.settings.ScopeIdx, "全局", "当前工作区").Changed() {
					w.loadSettingsTab(w.settings.Tab)
				}
			}
			if ui.Button(c, "刷新").Key("settings-refresh").Padding(4, 10).Clicked() {
				w.loadSettingsTab(w.settings.Tab)
			}
		})

		ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Children(func() {
			tabs := []string{"通用与更新", "供应商与模型", "Pi 引擎", "MCP 服务", "扩展", "技能与提示词"}
			ui.Column(c).Width(200).FillHeight().Background(pal.SidebarBg).
				BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Padding(12, 10).Gap(4).Children(func() {
				for idx, label := range tabs {
					bg := ui.Transparent
					fg := t.TextMuted
					if w.settings.Tab == idx {
						bg = pal.SelectedBg
						fg = t.Text
					}
					item := ui.Row(c).Key(fmt.Sprintf("stab:%d", idx)).FillWidth().
						Padding(8, 10).Radius(6).Background(bg).Cursor(ui.CursorPointer)
					item.Children(func() {
						txt := ui.Text(c, label).FontSize(13).TextColor(fg)
						if w.settings.Tab == idx {
							txt.FontWeight(600)
						}
					})
					if item.Clicked() && w.settings.Tab != idx {
						w.loadSettingsTab(idx)
					}
				}
			})

			ui.Scroll(c).Grow(1).FillHeight().Children(func() {
				ui.Column(c).MaxWidth(820).FillWidth().Padding(20, 28).Gap(14).Children(func() {
					if w.settings.StatusMsg != "" {
						fg := t.Success
						if w.settings.StatusError {
							fg = pal.DangerSolid
						}
						ui.Text(c, w.settings.StatusMsg).FontSize(12.5).TextColor(fg)
					}
					if w.settings.Loading {
						ui.Text(c, "正在加载配置…").FontSize(13).TextColor(t.TextMuted)
						return
					}
					switch w.settings.Tab {
					case 0:
						w.viewSettingsGeneral(c, pal)
					case 1:
						w.viewSettingsProviders(c, pal)
					case 2:
						w.viewSettingsPi(c, pal)
					case 3:
						w.viewSettingsMcp(c, pal)
					case 4:
						w.viewSettingsExtensions(c, pal)
					case 5:
						w.viewSettingsSkillsAndPrompts(c, pal)
					}
				})
			})
		})
	})
}

func (w *Workbench) viewSettingsGeneral(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Radius(10).
		Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
		ui.Text(c, "界面偏好").FontSize(14).FontWeight(600)

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "主题模式").FontSize(13.5).FontWeight(500)
				ui.Text(c, "控制界面浅色、深色或跟随系统").FontSize(12).TextColor(t.TextMuted)
			})
			themeVal := w.settings.Prefs.Theme
			if themeVal == "" {
				themeVal = "auto"
			}
			c.Key("pref-theme")
			if ui.Select(c, &themeVal, []string{"auto", "light", "dark"}).Changed() {
				w.settings.Prefs.Theme = themeVal
				w.patchPreferences(map[string]any{"theme": themeVal})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "完成通知").FontSize(13.5).FontWeight(500)
				ui.Text(c, "回合完成或需要确认时发送系统提醒").FontSize(12).TextColor(t.TextMuted)
			})
			notify := w.settings.Prefs.Notify
			c.Key("pref-notify")
			if ui.Switch(c, &notify).Changed() {
				w.settings.Prefs.Notify = notify
				w.patchPreferences(map[string]any{"notify": notify})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "性能指标栏").FontSize(13.5).FontWeight(500)
				ui.Text(c, "在顶栏显示 Go 堆内存与单帧耗时").FontSize(12).TextColor(t.TextMuted)
			})
			c.Key("pref-metrics")
			ui.Switch(c, &w.showMetrics)
		})
	})

	if w.updater != nil {
		st := w.updater.State()
		ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Radius(10).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			ui.Text(c, "桌面应用更新").FontSize(14).FontWeight(600)
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, "当前版本 v"+st.Version).FontSize(13.5).FontWeight(500)
					desc := "状态：" + st.Phase
					if st.Latest != "" {
						desc += " · 最新 v" + st.Latest
					}
					if st.Failure != "" {
						desc = st.Failure
					}
					ui.Text(c, desc).FontSize(12).TextColor(t.TextMuted)
				})
				auto := st.Auto
				c.Key("update-auto")
				if ui.Switch(c, &auto).Changed() {
					w.updater.SetAuto(auto)
				}
				if st.Supported {
					if st.Phase == "ready" {
						if ui.PrimaryButton(c, "立即安装").Padding(5, 12).Clicked() {
							w.updater.Install()
						}
					} else if st.Phase == "available" {
						if ui.PrimaryButton(c, "下载更新").Padding(5, 12).Clicked() {
							go w.updater.Download(context.Background())
						}
					} else {
						if ui.Button(c, "检查更新").Padding(5, 12).Clicked() {
							go w.updater.Check(context.Background())
						}
					}
				}
			})
		})
	}
}

func (w *Workbench) viewSettingsProviders(c *ui.Context, pal Palette) {
	t := c.Theme()
	if len(w.settings.Providers) == 0 {
		ui.Text(c, "暂无供应商配置").FontSize(13).TextColor(t.TextMuted)
		return
	}
	for _, p := range w.settings.Providers {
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
				if res, ok := w.settings.ProviderTest[prov.ID]; ok && res != "" {
					ui.Text(c, res).FontSize(11.5).TextColor(pal.Cyan)
				}
				ui.Spacer(c)
				if prov.Status.Configured {
					if ui.Button(c, "测试连通性").Key("test:" + prov.ID).Padding(3, 10).Clicked() {
						id := prov.ID
						w.settings.ProviderTest[id] = "测试中…"
						go func() {
							ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
							defer cancel()
							var res ProviderTestPayload
							err := w.client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/providers/test", map[string]string{"providerId": id}, &res)
							w.runUI(func() {
								if err != nil {
									w.settings.ProviderTest[id] = "失败：" + err.Error()
								} else if res.OK {
									w.settings.ProviderTest[id] = fmt.Sprintf("正常 (%dms)", res.LatencyMs)
								} else {
									w.settings.ProviderTest[id] = "失败：" + res.Message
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
					isDefault := w.settings.DefaultModel != nil && w.settings.DefaultModel.Provider == prov.ID && w.settings.DefaultModel.ID == model.ID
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
										DefaultModel *DefaultModelView `json:"defaultModel"`
									}
									err := w.client.DoJSON(ctx, http.MethodPut, "/api/v1/platform/providers/default-model", map[string]string{
										"provider": pid,
										"modelId":  mid,
									}, &resp)
									w.runUI(func() {
										if err != nil {
											w.settings.StatusMsg = err.Error()
											w.settings.StatusError = true
											return
										}
										w.settings.DefaultModel = resp.DefaultModel
										w.settings.StatusMsg = "已更新默认模型：" + pid + "/" + mid
										w.settings.StatusError = false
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
								_ = w.client.DoJSON(ctx, http.MethodPut, path, map[string]bool{"enabled": nextEn}, nil)
								w.loadSettingsTab(1)
							}()
						}
					})
				}
			}
		})
	}
}

func (w *Workbench) viewSettingsPi(c *ui.Context, pal Palette) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Radius(10).
		Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
		ui.Text(c, "Pi 核心运行设置").FontSize(14).FontWeight(600)
		if w.settings.Pi.File != "" {
			ui.Text(c, w.settings.Pi.File).FontSize(11.5).TextColor(t.TextMuted)
		}

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "自动上下文压缩").FontSize(13.5).FontWeight(500)
				ui.Text(c, "接近上下文窗口阈值时自动总结旧消息").FontSize(12).TextColor(t.TextMuted)
			})
			en := w.settings.Pi.Compaction.Enabled
			c.Key("pi-compact")
			if ui.Switch(c, &en).Changed() {
				w.settings.Pi.Compaction.Enabled = en
				w.patchPiSettings(map[string]any{"compaction": map[string]any{"enabled": en}})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "传输协议").FontSize(13.5).FontWeight(500)
				ui.Text(c, "与模型接口通信的传输通道").FontSize(12).TextColor(t.TextMuted)
			})
			tr := w.settings.Pi.Transport
			if tr == "" {
				tr = "auto"
			}
			c.Key("pi-transport")
			if ui.Select(c, &tr, []string{"auto", "sse", "websocket", "websocket-cached"}).Changed() {
				w.settings.Pi.Transport = tr
				w.patchPiSettings(map[string]any{"transport": tr})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "插队模式").FontSize(13.5).FontWeight(500)
				ui.Text(c, "回复进行中连续插队消息的投递方式").FontSize(12).TextColor(t.TextMuted)
			})
			sm := w.settings.Pi.SteeringMode
			if sm == "" {
				sm = "one-at-a-time"
			}
			c.Key("pi-steer")
			if ui.Select(c, &sm, []string{"one-at-a-time", "all"}).Changed() {
				w.settings.Pi.SteeringMode = sm
				w.patchPiSettings(map[string]any{"steeringMode": sm})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "隐藏思考块").FontSize(13.5).FontWeight(500)
				ui.Text(c, "默认不在会话里展开模型思考内容").FontSize(12).TextColor(t.TextMuted)
			})
			hide := w.settings.Pi.HideThinkingBlock
			c.Key("pi-hide-think")
			if ui.Switch(c, &hide).Changed() {
				w.settings.Pi.HideThinkingBlock = hide
				w.patchPiSettings(map[string]any{"hideThinkingBlock": hide})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "HTTP 代理").FontSize(13).FontWeight(500).Width(100)
			c.Key("pi-proxy")
			ui.TextInput(c, &w.settings.Pi.HTTPProxy).Placeholder("http://127.0.0.1:7890").Grow(1)
			if ui.Button(c, "保存").Key("pi-proxy-save").Padding(4, 10).Clicked() {
				val := strings.TrimSpace(w.settings.Pi.HTTPProxy)
				var patchVal any = val
				if val == "" {
					patchVal = nil
				}
				w.patchPiSettings(map[string]any{"httpProxy": patchVal})
			}
		})
	})
}

func (w *Workbench) viewSettingsMcp(c *ui.Context, pal Palette) {
	t := c.Theme()
	scope := w.settingsScope()
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "MCP 服务器").FontSize(14).FontWeight(600)
		ui.Spacer(c)
		if ui.Button(c, "探测全部连接").Key("mcp-probe-all").Padding(4, 10).Clicked() {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				var resp McpProbePayload
				if err := w.client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/mcp/probe", map[string]string{"scope": scope}, &resp); err == nil && resp.Probes != nil {
					w.runUI(func() {
						w.settings.McpProbes = resp.Probes
					})
				}
			}()
		}
	})

	all := append(append([]McpServerItem(nil), w.settings.Mcp.Servers...), w.settings.Mcp.Inherited...)
	if len(all) == 0 {
		ui.Text(c, "当前作用域没有配置 MCP 服务器").FontSize(13).TextColor(t.TextMuted)
		return
	}
	for _, srv := range all {
		s := srv
		probe := w.settings.McpProbes[s.Name]
		ui.Row(c).Key("mcp:" + s.Name).FillWidth().Padding(10, 14).Gap(10).Radius(8).
			Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, s.Name).FontSize(13.5).FontWeight(600)
				meta := s.Transport + " · " + s.Exposure
				if probe.Status != "" {
					meta += fmt.Sprintf(" · %s (%d 工具)", probe.Status, len(probe.Tools))
				}
				ui.Text(c, meta).FontSize(12).TextColor(t.TextMuted)
			})
			exp := s.Exposure
			c.Key("mcp-exp:" + s.Name)
			if ui.Select(c, &exp, []string{"codemode", "deferred", "direct", "hidden"}).Changed() {
				name, nextExp := s.Name, exp
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/mcp/server", map[string]any{
						"scope":    scope,
						"name":     name,
						"exposure": nextExp,
					}, nil)
					w.loadSettingsTab(3)
				}()
			}
			en := s.Enabled
			c.Key("mcp-en:" + s.Name)
			if ui.Switch(c, &en).Changed() {
				name, nextEn := s.Name, en
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/mcp/server", map[string]any{
						"scope":   scope,
						"name":    name,
						"enabled": nextEn,
					}, nil)
					w.loadSettingsTab(3)
				}()
			}
		})
	}
}

func (w *Workbench) viewSettingsExtensions(c *ui.Context, pal Palette) {
	t := c.Theme()
	scope := w.settingsScope()
	renderGroup := func(title string, list []ExtensionItem, readonly bool) {
		if len(list) == 0 {
			return
		}
		ui.Text(c, title).FontSize(13.5).FontWeight(600)
		for _, ext := range list {
			e := ext
			ui.Row(c).Key("ext:" + e.Path).FillWidth().Padding(10, 14).Gap(10).Radius(8).
				Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, e.Name).FontSize(13.5).FontWeight(500)
					ui.Text(c, e.Path).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
				})
				if readonly {
					ui.Text(c, "内置").FontSize(11.5).TextColor(pal.Cyan)
				} else {
					en := e.Enabled
					c.Key("ext-en:" + e.Path)
					if ui.Switch(c, &en).Changed() {
						p, nextEn := e.Path, en
						go func() {
							ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
							defer cancel()
							_ = w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/extensions/enabled", map[string]any{
								"scope":   scope,
								"path":    p,
								"enabled": nextEn,
							}, nil)
							w.loadSettingsTab(4)
						}()
					}
				}
			})
		}
	}
	renderGroup("内置扩展", w.settings.Extensions.Builtin, true)
	renderGroup("本机与工作区扩展", w.settings.Extensions.Extensions, false)
	renderGroup("继承的扩展", w.settings.Extensions.Inherited, false)
}

func (w *Workbench) viewSettingsSkillsAndPrompts(c *ui.Context, pal Palette) {
	t := c.Theme()
	scope := w.settingsScope()
	ui.Row(c).FillWidth().Padding(10, 14).Radius(8).Background(pal.SurfaceCard).Border(1, t.Border).
		AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, "启用技能斜杠命令").FontSize(13.5).FontWeight(500)
			ui.Text(c, "允许在输入卡用 /skill:<name> 触发技能").FontSize(12).TextColor(t.TextMuted)
		})
		en := w.settings.Skills.EnableSkillCommands
		c.Key("skill-cmds")
		if ui.Switch(c, &en).Changed() {
			nextEn := en
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				_ = w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/skill-settings/config", map[string]any{
					"scope":               scope,
					"enableSkillCommands": nextEn,
				}, nil)
				w.loadSettingsTab(5)
			}()
		}
	})

	ui.Text(c, fmt.Sprintf("技能 (%d)", len(w.settings.Skills.Skills))).FontSize(13.5).FontWeight(600)
	for _, sk := range w.settings.Skills.Skills {
		s := sk
		ui.Row(c).Key("sk:" + s.FilePath).FillWidth().Padding(8, 12).Radius(8).
			Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, s.Name).FontSize(13).FontWeight(500)
				if s.Description != "" {
					ui.Text(c, s.Description).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
				}
			})
			en := s.Enabled
			c.Key("sk-en:" + s.FilePath)
			if ui.Switch(c, &en).Changed() {
				fp, nextEn := s.FilePath, en
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/skill-settings/enabled", map[string]any{
						"scope":    scope,
						"filePath": fp,
						"enabled":  nextEn,
					}, nil)
					w.loadSettingsTab(5)
				}()
			}
		})
	}

	ui.Text(c, fmt.Sprintf("提示词模板 (%d)", len(w.settings.Prompts.Prompts))).FontSize(13.5).FontWeight(600)
	for _, pr := range w.settings.Prompts.Prompts {
		p := pr
		ui.Row(c).Key("pr:" + p.FilePath).FillWidth().Padding(8, 12).Radius(8).
			Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "/"+p.Name).FontSize(13).FontWeight(500)
				if p.Description != "" {
					ui.Text(c, p.Description).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
				}
			})
			en := p.Enabled
			c.Key("pr-en:" + p.FilePath)
			if ui.Switch(c, &en).Changed() {
				fp, nextEn := p.FilePath, en
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = w.client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/prompt-settings/enabled", map[string]any{
						"scope":    scope,
						"filePath": fp,
						"enabled":  nextEn,
					}, nil)
					w.loadSettingsTab(5)
				}()
			}
		})
	}
}
