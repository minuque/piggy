package settings

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

const repoURL = "https://github.com/minuque/pig"

func viewAbout(c *ui.Context, pal theme.Palette, act Actions) {
	if act.Updater != nil {
		up := act.Updater.State()
		desc := "状态：" + up.Phase
		if up.Latest != "" {
			desc += " · 最新 v" + up.Latest
		}
		if up.Failure != "" {
			desc = up.Failure
		}
		versionTitle := "当前版本"
		if up.Version != "" {
			versionTitle = "当前版本 v" + up.Version
		}
		group(c, pal, "版本与更新", nil, []func(){
			func() {
				row(c, "row-version", versionTitle, desc, func() {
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

	group(c, pal, "关于 pig", nil, []func(){
		func() {
			row(c, "row-about-repo", "GitHub", "MIT License · 原生 Pi 桌面工作台", func() {
				if act.OpenExternal != nil {
					if ui.Button(c, "反馈问题").Key("about-issues").Clicked() {
						act.OpenExternal(repoURL + "/issues/new")
					}
					if ui.Button(c, "仓库主页").Key("about-repo").Clicked() {
						act.OpenExternal(repoURL)
					}
				}
			})
		},
	}, "")
}
