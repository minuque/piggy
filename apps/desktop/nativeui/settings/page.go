package settings

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	Updater     UpdaterPort
	ShowMetrics *bool
	Window      *theme.WindowActions
}

func View(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	t := c.Theme()
	bar := c.TitleBar()
	h := max(bar.Height, float32(42))

	ui.Column(c).Fill().Background(t.Background).Children(func() {
		ui.Row(c).Height(h).Padding(0, bar.Right+16, 0, 14).Gap(10).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border).DragWindow().Children(func() {
			if ui.Button(c, "返回工作台").Key("settings-back").Padding(4, 10).Clicked() {
				st.Open = false
			}
			ui.Text(c, "设置").FontSize(14).FontWeight(600)
			ui.Spacer(c)
			if st.Tab >= 3 {
				c.Key("settings-scope")
				if ui.Segmented(c, &st.ScopeIdx, "全局", "当前工作区").Changed() {
					st.LoadTab(hub, st.Tab)
				}
			}
			if ui.Button(c, "刷新").Key("settings-refresh").Padding(4, 10).Clicked() {
				st.LoadTab(hub, st.Tab)
			}
			theme.WindowControls(c, act.Window)
		})

		ui.Row(c).Grow(1).FillWidth().AlignItems(ui.Stretch).Children(func() {
			tabs := []string{"通用与更新", "供应商与模型", "Pi 引擎", "MCP 服务", "扩展", "技能与提示词"}
			ui.Column(c).Width(200).FillHeight().Background(pal.SidebarBg).
				BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Padding(12, 10).Gap(4).Children(func() {
				for idx, label := range tabs {
					bg := ui.Transparent
					fg := t.TextMuted
					if st.Tab == idx {
						bg = pal.SelectedBg
						fg = t.Text
					}
					btn := ui.Button(c, label).Key(fmt.Sprintf("stab:%d", idx)).FillWidth().
						Padding(8, 10).Radius(6).Background(bg).Border(0, ui.Transparent).TextColor(fg)
					if st.Tab == idx {
						btn.FontWeight(600)
					}
					if btn.Clicked() && st.Tab != idx {
						st.LoadTab(hub, idx)
					}
				}
			})

			ui.Scroll(c).Grow(1).FillHeight().Children(func() {
				ui.Column(c).MaxWidth(820).FillWidth().Padding(20, 28).Gap(14).Children(func() {
					if st.StatusMsg != "" {
						fg := t.Success
						if st.StatusError {
							fg = pal.DangerSolid
						}
						ui.Text(c, st.StatusMsg).FontSize(12.5).TextColor(fg)
					}
					if st.Loading {
						ui.Text(c, "正在加载配置…").FontSize(13).TextColor(t.TextMuted)
						return
					}
					switch st.Tab {
					case 0:
						viewGeneral(c, pal, st, hub, act)
					case 1:
						viewProviders(c, pal, st, hub)
					case 2:
						viewPi(c, pal, st, hub)
					case 3:
						viewMcp(c, pal, st, hub)
					case 4:
						viewExtensions(c, pal, st, hub)
					case 5:
						viewSkillsAndPrompts(c, pal, st, hub)
					}
				})
			})
		})
	})
}
