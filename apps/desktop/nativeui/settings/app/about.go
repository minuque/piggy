package app

import (
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const repoURL = "https://github.com/minuque/piggy"

var aboutBuildStamp = detectBuildStamp()

func viewAppUpdatesGroup(ts *theme.ThemeState, act Actions) {
	rows := []func(){
		func() { viewAppVersionRow(ts, act) },
	}
	if act.Updater != nil {
		rows = append(rows, func() {
			ui.Dynamic(func() {
				viewAboutAutoUpdateRow(act, aboutUpdate(act))
			})
		})
	}
	shared.Group(locales.AboutAppUpdates(), nil, rows, "")
}

func viewAboutSupportGroup(ts *theme.ThemeState, act Actions) {
	rows := []func(){
		func() { viewAboutGuideRow(ts, act) },
		func() { viewAboutChangelogRow(ts, act) },
		func() { viewAboutRepoRow(ts, act) },
		func() { viewAboutLicenseRow(ts, act) },
	}
	shared.Group(locales.AboutProjectSupport(), nil, rows, "")
}

func aboutUpdate(act Actions) AppUpdateInfo {
	if act.Update != nil {
		return act.Update.Get()
	}
	if act.Updater != nil {
		return act.Updater.State()
	}
	return AppUpdateInfo{}
}

func currentAppVersion(up AppUpdateInfo) string {
	version := strings.TrimSpace(up.Version)
	if version == "" {
		version = strings.TrimSpace(mygo.App.Version())
	}
	return version
}

func appUpdateStatusText(up AppUpdateInfo) string {
	if latest := strings.TrimLeft(strings.TrimSpace(up.Latest), "vV"); latest != "" {
		return locales.AboutUpdateAvailable(latest)
	}
	if up.Checked {
		return locales.AboutUpToDate()
	}
	if aboutBuildStamp != "" {
		return aboutBuildStamp
	}
	return ""
}

func viewAppVersionRow(ts *theme.ThemeState, act Actions) {
	ui.Dynamic(func() {
		up := aboutUpdate(act)
		version := currentAppVersion(up)
		badge := versionLabel(version)
		if badge == "" {
			badge = locales.AboutVersionDev()
		}
		displayBadge := badge
		badgeFg := s.Palette.TextMuted
		badgeBg := s.Palette.SurfaceHover
		if latest := versionLabel(up.Latest); latest != "" {
			displayBadge = badge + " → " + latest
			badgeFg = s.Palette.Accent
			badgeBg = s.Palette.Accent.Alpha(0.14)
		}
		statusText := appUpdateStatusText(up)

		ui.Row().Key("row-app-version").Label(locales.AboutTitle()).Style(
			s.Width(s.Fill),
			s.Padding(theme.Space3, theme.Space4),
			s.Gap(theme.Space3),
			s.Align(s.Center),
		).Children(func() {
			theme.AppLogo(32)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					kit.CutTip(ui.Text("Piggy").Style(theme.Text(theme.TextLG), s.FontWeight(600), s.MaxLines(1), s.NoShrink(true)))
					aboutVersionBadge(ts, displayBadge, badge, badgeFg, badgeBg, act)
					aboutBadge(ts, platformLabel(), s.Palette.TextMuted, s.Palette.SurfaceHover)
				})
				if statusText != "" {
					kit.CutTip(ui.Text(statusText).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)))
				}
			})
			if act.Updater != nil && up.Supported {
				viewAboutUpdateButton(act, up)
			}
		})
	})
}

func aboutVersionBadge(ts *theme.ThemeState, displayText, copyValue string, fg, bg s.Color, act Actions) {
	if act.CopyText == nil {
		aboutBadge(ts, displayText, fg, bg)
		return
	}
	btn := ui.ButtonBase().Key("about-version-copy").Label(locales.AboutCopyVersion()).Tooltip(locales.AboutCopyVersion()).Style(
		s.Padding(theme.SpaceHalf, theme.Space2),
		s.Radius(theme.RadiusSM),
		s.Background(bg),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.NoShrink(true),
	).OnClick(func() {
		act.CopyText(copyValue)
		if act.Toast != nil {
			act.Toast(ui.Toast{ID: "about-version", Type: "success", Title: locales.AboutVersionCopied()})
		}
	})
	btn.Children(func() {
		kit.CutTip(ui.Text(displayText).Style(
			s.Font(ts.MonoFont()),
			theme.Text(theme.TextSM),
			s.FontWeight(500),
			s.TextColor(fg),
			s.MaxLines(1),
		))
	})
}

func viewAboutUpdateButton(act Actions, up AppUpdateInfo) {
	hasUpdate := strings.TrimSpace(up.Latest) != ""
	label := locales.AboutCheck()
	icon := "rotate-cw"
	fg := s.Palette.AccentText
	if hasUpdate {
		label = locales.AboutViewUpdate()
		icon = "arrow-up"
	}
	btn := kit.PrimaryButton("").Key("update-check").Label(label).OnClick(act.Updater.Check)
	btn.Children(func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.GlyphFor(btn, icon, theme.IconMD, fg).Style(theme.TextIcon(theme.TextMD))
			ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(fg))
		})
	})
}

func aboutBadge(ts *theme.ThemeState, text string, fg, bg s.Color) {
	ui.Box().Style(
		s.Padding(theme.SpaceHalf, theme.Space2),
		s.Radius(theme.RadiusSM),
		s.Background(bg),
		s.NoShrink(true),
	).Children(func() {
		kit.CutTip(ui.Text(text).Style(
			s.Font(ts.MonoFont()),
			theme.Text(theme.TextSM),
			s.FontWeight(500),
			s.TextColor(fg),
			s.MaxLines(1),
		))
	})
}

func viewAboutGuideRow(ts *theme.ThemeState, act Actions) {
	aboutLinkRow(ts, "about-guide", locales.AboutGuide(), "", "", false, "external-link", act.OpenGuide)
}

func viewAboutAutoUpdateRow(act Actions, up AppUpdateInfo) {
	auto := ui.NewSignal(up.Auto)
	shared.Row("row-update-auto", locales.AboutAutoUpdate(), locales.AboutAutoUpdateDesc(), func() {
		ui.Switch(auto, "").Key("update-auto").Label(locales.AboutAutoUpdate()).OnChange(func() {
			act.Updater.SetAuto(auto.Peek())
		})
	})
}

func viewAboutRepoRow(ts *theme.ThemeState, act Actions) {
	var open func()
	if act.OpenExternal != nil {
		open = func() { act.OpenExternal(repoURL) }
	}
	aboutLinkRow(ts, "about-repo", locales.AboutRepo(), "", "minuque/piggy", true, "external-link", open)
}

func viewAboutChangelogRow(ts *theme.ThemeState, act Actions) {
	aboutLinkRow(ts, "about-changelog", locales.AboutChangelog(), "", "", false, "external-link", act.OpenChangelog)
}

func viewAboutLicenseRow(ts *theme.ThemeState, act Actions) {
	var open func()
	if act.OpenExternal != nil {
		open = func() { act.OpenExternal(repoURL + "/blob/main/LICENSE") }
	}
	aboutLinkRow(ts, "about-license", locales.AboutLicense(), "", "MIT", true, "external-link", open)
}

func aboutLinkRow(ts *theme.ThemeState, key, title, desc, trailing string, trailingMono bool, trailingIcon string, onClick func()) {
	btn := ui.ButtonBase().Key(key).Label(title).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	btn.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.MaxLines(1)))
				if desc != "" {
					ui.Text(desc).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				}
			})
			if trailing != "" {
				attrs := []s.Attr{theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)}
				if trailingMono {
					attrs = append(attrs, s.Font(ts.MonoFont()))
				}
				ui.Text(trailing).Style(attrs...)
			}
			if trailingIcon != "" {
				theme.StaticIconFor(btn, trailingIcon, theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextSM))
			}
		})
	})
}

func versionLabel(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	return "v" + strings.TrimLeft(v, "vV")
}

func platformLabel() string {
	osName := runtime.GOOS
	switch runtime.GOOS {
	case "darwin":
		osName = "macOS"
	case "windows":
		osName = "Windows"
	case "linux":
		osName = "Linux"
	}
	if runtime.GOARCH == "" {
		return osName
	}
	return osName + " " + runtime.GOARCH
}

func detectBuildStamp() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key != "vcs.time" {
			continue
		}
		if t, err := time.Parse(time.RFC3339, setting.Value); err == nil {
			return t.Format("2006.01.02")
		}
		return strings.TrimSpace(setting.Value)
	}
	return ""
}
