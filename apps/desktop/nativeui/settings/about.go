package settings

import (
	"context"

	"github.com/egoist/mygo/ui"
)

const repoURL = "https://github.com/minuque/pig"

func viewAbout(act Actions) {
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
		group("版本与更新", nil, []func(){
			func() {
				row("row-version", versionTitle, desc, func() {
					if !up.Supported {
						return
					}
					switch up.Phase {
					case "ready":
						ui.PrimaryButton("立即安装").Key("update-install").OnClick(func() {
							act.Updater.Install()
						})
					case "available":
						ui.PrimaryButton("下载更新").Key("update-download").OnClick(func() {
							go act.Updater.Download(context.Background())
						})
					default:
						ui.Button("检查更新").Key("update-check").OnClick(func() {
							go act.Updater.Check(context.Background())
						})
					}
				})
			},
			func() {
				row("row-update-auto", "自动更新", "后台检查并下载新版本", func() {
					auto := ui.NewSignal(up.Auto)
					ui.Switch(auto, "").Key("update-auto").Label("自动更新").OnChange(func() {
						act.Updater.SetAuto(auto.Peek())
					})
				})
			},
		}, "")
	}

	group("关于 pig", nil, []func(){
		func() {
			row("row-about-repo", "GitHub", "MIT License · 原生 Pi 桌面工作台", func() {
				if act.OpenExternal != nil {
					ui.Button("反馈问题").Key("about-issues").OnClick(func() {
						act.OpenExternal(repoURL + "/issues/new")
					})
					ui.Button("仓库主页").Key("about-repo").OnClick(func() {
						act.OpenExternal(repoURL)
					})
				}
			})
		},
	}, "")
}
