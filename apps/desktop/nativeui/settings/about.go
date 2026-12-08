package settings

import (
	"context"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

const repoURL = "https://github.com/minuque/piggy"

func viewAbout(act Actions) {
	if act.Updater != nil {
		ui.DynamicOn(act.Update.Get, func(up AppUpdateInfo) {
			desc := locales.AboutStatus(up.Phase)
			if up.Latest != "" {
				desc += locales.AboutLatest(up.Latest)
			}
			if up.Failure != "" {
				desc = up.Failure
			}
			versionTitle := locales.AboutVersion()
			if up.Version != "" {
				versionTitle = locales.AboutVersionValue(up.Version)
			}
			group(locales.AboutUpdates(), nil, []func(){
				func() {
					row("row-version", versionTitle, desc, func() {
						if !up.Supported {
							return
						}
						switch up.Phase {
						case "ready":
							ui.PrimaryButton(locales.AboutInstallNow()).Key("update-install").OnClick(func() {
								act.Updater.Install()
							})
						case "available":
							ui.PrimaryButton(locales.AboutDownload()).Key("update-download").OnClick(func() {
								go act.Updater.Download(context.Background())
							})
						default:
							ui.Button(locales.AboutCheck()).Key("update-check").OnClick(func() {
								go act.Updater.Check(context.Background())
							})
						}
					})
				},
				func() {
					row("row-update-auto", locales.AboutAutoUpdate(), locales.AboutAutoUpdateDesc(), func() {
						auto := ui.NewSignal(up.Auto)
						ui.Switch(auto, "").Key("update-auto").Label(locales.AboutAutoUpdate()).OnChange(func() {
							act.Updater.SetAuto(auto.Peek())
						})
					})
				},
			}, "")
		})
	}

	group(locales.AboutTitle(), nil, []func(){
		func() {
			row("row-about-repo", "GitHub", locales.AboutRepoDesc(), func() {
				if act.OpenExternal != nil {
					ui.Button(locales.AboutIssues()).Key("about-issues").OnClick(func() {
						act.OpenExternal(repoURL + "/issues/new")
					})
					ui.Button(locales.AboutRepo()).Key("about-repo").OnClick(func() {
						act.OpenExternal(repoURL)
					})
				}
			})
		},
	}, "")
}
