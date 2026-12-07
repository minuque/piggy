package settings

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewGeneral(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	prefs := []func(){
		func() {
			row(c, "row-theme", "主题模式", "控制界面浅色、深色或跟随系统", func() {
				themeVal := st.Prefs.Theme
				if themeVal == "" {
					themeVal = "auto"
				}
				c.Key("pref-theme")
				if ui.Select(c, &themeVal, []string{"auto", "light", "dark"}).Width(160).Changed() {
					st.Prefs.Theme = themeVal
					st.PatchPreferences(hub, map[string]any{"theme": themeVal})
				}
			})
		},
		func() {
			row(c, "row-notify", "完成通知", "回合完成或需要确认时发送系统提醒", func() {
				notify := st.Prefs.Notify
				c.Key("pref-notify")
				if ui.Switch(c, &notify).Changed() {
					st.Prefs.Notify = notify
					st.PatchPreferences(hub, map[string]any{"notify": notify})
				}
			})
		},
	}
	if act.ShowMetrics != nil {
		prefs = append(prefs, func() {
			row(c, "row-metrics", "性能指标栏", "在顶栏显示 Go 堆内存与单帧耗时", func() {
				c.Key("pref-metrics")
				ui.Switch(c, act.ShowMetrics)
			})
		})
	}
	group(c, pal, "界面偏好", nil, prefs, "")

	if act.Updater == nil {
		return
	}
	up := act.Updater.State()
	desc := "状态：" + up.Phase
	if up.Latest != "" {
		desc += " · 最新 v" + up.Latest
	}
	if up.Failure != "" {
		desc = up.Failure
	}
	group(c, pal, "桌面应用更新", nil, []func(){
		func() {
			row(c, "row-version", "当前版本 v"+up.Version, desc, func() {
				if !up.Supported {
					return
				}
				switch up.Phase {
				case "ready":
					if ui.PrimaryButton(c, "立即安装").Key("update-install").Clicked() {
						act.Updater.Install()
					}
				case "available":
					if ui.PrimaryButton(c, "下载更新").Key("update-download").Clicked() {
						go act.Updater.Download(context.Background())
					}
				default:
					if ui.Button(c, "检查更新").Key("update-check").Clicked() {
						go act.Updater.Check(context.Background())
					}
				}
			})
		},
		func() {
			row(c, "row-update-auto", "自动更新", "后台检查并下载新版本", func() {
				auto := up.Auto
				c.Key("update-auto")
				if ui.Switch(c, &auto).Changed() {
					act.Updater.SetAuto(auto)
				}
			})
		},
	}, "")
}
