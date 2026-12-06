package settings

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewGeneral(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Radius(10).
		Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
		ui.Text(c, "界面偏好").FontSize(14).FontWeight(600)

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "主题模式").FontSize(13.5).FontWeight(500)
				ui.Text(c, "控制界面浅色、深色或跟随系统").FontSize(12).TextColor(t.TextMuted)
			})
			themeVal := st.Prefs.Theme
			if themeVal == "" {
				themeVal = "auto"
			}
			c.Key("pref-theme")
			if ui.Select(c, &themeVal, []string{"auto", "light", "dark"}).Changed() {
				st.Prefs.Theme = themeVal
				st.PatchPreferences(hub, map[string]any{"theme": themeVal})
			}
		})

		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "完成通知").FontSize(13.5).FontWeight(500)
				ui.Text(c, "回合完成或需要确认时发送系统提醒").FontSize(12).TextColor(t.TextMuted)
			})
			notify := st.Prefs.Notify
			c.Key("pref-notify")
			if ui.Switch(c, &notify).Changed() {
				st.Prefs.Notify = notify
				st.PatchPreferences(hub, map[string]any{"notify": notify})
			}
		})

		if act.ShowMetrics != nil {
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, "性能指标栏").FontSize(13.5).FontWeight(500)
					ui.Text(c, "在顶栏显示 Go 堆内存与单帧耗时").FontSize(12).TextColor(t.TextMuted)
				})
				c.Key("pref-metrics")
				ui.Switch(c, act.ShowMetrics)
			})
		}
	})

	if act.Updater != nil {
		up := act.Updater.State()
		ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Radius(10).
			Background(pal.SurfaceCard).Border(1, t.Border).Children(func() {
			ui.Text(c, "桌面应用更新").FontSize(14).FontWeight(600)
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, "当前版本 v"+up.Version).FontSize(13.5).FontWeight(500)
					desc := "状态：" + up.Phase
					if up.Latest != "" {
						desc += " · 最新 v" + up.Latest
					}
					if up.Failure != "" {
						desc = up.Failure
					}
					ui.Text(c, desc).FontSize(12).TextColor(t.TextMuted)
				})
				auto := up.Auto
				c.Key("update-auto")
				if ui.Switch(c, &auto).Changed() {
					act.Updater.SetAuto(auto)
				}
				if up.Supported {
					if up.Phase == "ready" {
						if ui.PrimaryButton(c, "立即安装").Padding(5, 12).Clicked() {
							act.Updater.Install()
						}
					} else if up.Phase == "available" {
						if ui.PrimaryButton(c, "下载更新").Padding(5, 12).Clicked() {
							go act.Updater.Download(context.Background())
						}
					} else {
						if ui.Button(c, "检查更新").Padding(5, 12).Clicked() {
							go act.Updater.Check(context.Background())
						}
					}
				}
			})
		})
	}
}
