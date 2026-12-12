package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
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
					ui.Row().Key("row-version").Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(14), s.Align(s.Center)).Children(func() {
						theme.AppLogo(36)
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
							ui.Text(versionTitle).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
							ui.Text(updateStatus(up)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
						})
						if up.Supported {
							ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
								if up.Latest != "" {
									theme.PrimaryButton(locales.AboutViewUpdate()).Key("update-check").OnClick(act.Updater.Check)
									return
								}
								theme.SecondaryButton(locales.AboutCheck()).Key("update-check").OnClick(act.Updater.Check)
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
			row("row-about-changelog", locales.AboutChangelog(), locales.AboutChangelogDesc(), func() {
				if act.OpenChangelog != nil {
					theme.SecondaryButton(locales.AboutOpen()).Key("about-changelog").OnClick(act.OpenChangelog)
				}
			})
		},
		func() {
			row("row-about-setup", locales.AboutSetup(), locales.AboutSetupDesc(), func() {
				if act.OpenSetup != nil {
					theme.SecondaryButton(locales.AboutOpen()).Key("about-setup").OnClick(act.OpenSetup)
				}
			})
		},
		func() {
			row("row-about-repo", "GitHub", locales.AboutRepoDesc(), func() {
				if act.OpenExternal != nil {
					theme.SecondaryButton(locales.AboutIssues()).Key("about-issues").OnClick(func() {
						act.OpenExternal(repoURL + "/issues/new")
					})
					theme.SecondaryButton(locales.AboutRepo()).Key("about-repo").OnClick(func() {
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
