package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

const repoURL = "https://github.com/minuque/piggy"

func viewAbout(act Actions) {
	if act.Updater != nil {
		ui.DynamicOn(act.Update.Get, func(up AppUpdateInfo) {
			versionTitle := locales.AboutVersion()
			if up.Version != "" {
				versionTitle = locales.AboutVersionValue(up.Version)
			}
			group(locales.AboutUpdates(), nil, []func(){
				func() {
					row("row-version", versionTitle, updateStatus(up), func() {
						if !up.Supported {
							return
						}
						if up.Latest != "" {
							ui.PrimaryButton(locales.AboutViewUpdate()).Key("update-check").OnClick(act.Updater.Check)
							return
						}
						ui.Button(locales.AboutCheck()).Key("update-check").OnClick(act.Updater.Check)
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
			row("row-about-changelog", locales.AboutChangelog(), locales.AboutChangelogDesc(), func() {
				if act.OpenChangelog != nil {
					ui.Button(locales.AboutOpen()).Key("about-changelog").OnClick(act.OpenChangelog)
				}
			})
		},
		func() {
			row("row-about-setup", locales.AboutSetup(), locales.AboutSetupDesc(), func() {
				if act.OpenSetup != nil {
					ui.Button(locales.AboutOpen()).Key("about-setup").OnClick(act.OpenSetup)
				}
			})
		},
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

func updateStatus(up AppUpdateInfo) string {
	switch {
	case !up.Supported:
		return locales.AboutUpdateUnsupported()
	case up.Latest != "":
		return locales.AboutUpdateAvailable(up.Latest)
	case up.Checked:
		return locales.AboutUpdateLatest()
	}
	return locales.AboutUpdateIdle()
}
