package app

import (
	"fmt"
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
	rows = append(rows, func() { viewAboutGatewayRow(ts, act) })
	shared.Group(locales.AboutAppUpdates(), nil, rows, "")
}

func viewAboutSupportGroup(ts *theme.ThemeState, act Actions) {
	shared.Group(locales.AboutProjectSupport(), nil, []func(){
		func() { viewAboutGuideRow(ts, act) },
		func() { viewAboutChangelogRow(ts, act) },
		func() { viewAboutRepoRow(ts, act) },
		func() { viewAboutLicenseRow(ts, act) },
	}, "")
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

func aboutRuntime(act Actions) AboutRuntimeInfo {
	if act.Runtime != nil {
		return act.Runtime.Get()
	}
	return AboutRuntimeInfo{}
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
			s.Padding(14, 18),
			s.Gap(14),
			s.Align(s.Center),
		).Children(func() {
			theme.AppLogo(32)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text("Piggy").Style(s.FontSize(13.5), s.FontWeight(600), s.MaxLines(1), s.NoShrink(true))
					aboutVersionBadge(ts, displayBadge, badge, badgeFg, badgeBg, act)
					aboutBadge(ts, platformLabel(), s.Palette.TextMuted, s.Palette.SurfaceHover)
				})
				if statusText != "" {
					ui.Text(statusText).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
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
		s.Padding(2, 7),
		s.Radius(6),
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
		ui.Text(displayText).Style(
			s.Font(ts.MonoFont()),
			s.FontSize(11.5),
			s.FontWeight(500),
			s.TextColor(fg),
			s.MaxLines(1),
		)
	})
}

func viewAboutUpdateButton(act Actions, up AppUpdateInfo) {
	hasUpdate := strings.TrimSpace(up.Latest) != ""
	label := locales.AboutCheck()
	icon := "rotate-cw"
	fg := s.Palette.Text
	var btn ui.Element
	if hasUpdate {
		label = locales.AboutViewUpdate()
		icon = "arrow-up"
		fg = s.Palette.AccentText
		btn = kit.PrimaryButton("").Key("update-check").Label(label).OnClick(act.Updater.Check)
	} else {
		btn = kit.SecondaryButton("").Key("update-check").Label(label).OnClick(act.Updater.Check)
	}
	btn.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			theme.GlyphFor(btn, icon, 15, fg)
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(fg))
		})
	})
}

func aboutBadge(ts *theme.ThemeState, text string, fg, bg s.Color) {
	ui.Box().Style(
		s.Padding(2, 7),
		s.Radius(6),
		s.Background(bg),
		s.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(
			s.Font(ts.MonoFont()),
			s.FontSize(11.5),
			s.FontWeight(500),
			s.TextColor(fg),
			s.MaxLines(1),
		)
	})
}

func aboutStatusDot(connected bool) {
	col := s.Palette.Success
	if !connected {
		col = theme.DangerSolid
	}
	ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(col), s.NoShrink(true))
}

func viewAboutGatewayRow(ts *theme.ThemeState, act Actions) {
	ui.Dynamic(func() {
		rt := aboutRuntime(act)
		rowEl := ui.Row().Key("row-gateway").Style(
			s.Width(s.Fill),
			s.Padding(14, 18),
			s.Gap(16),
			s.Align(s.Center),
		)
		rowEl.Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(locales.AboutGatewayService()).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
				ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
					aboutStatusDot(rt.Connected)
					ui.Text(gatewaySummary(rt)).Style(
						s.Font(ts.MonoFont()),
						s.FontSize(12),
						s.TextColor(s.Palette.TextMuted),
						s.MaxLines(1),
					)
				})
			})
			if act.CopyText != nil {
				kit.SecondaryButton(locales.AboutCopyDiagnosticsShort()).Key("about-copy-diagnostics").OnClick(func() {
					act.CopyText(aboutDiagnostics(act))
					if act.Toast != nil {
						act.Toast(ui.Toast{ID: "about-diagnostics", Type: "success", Title: locales.AboutDiagnosticsCopied()})
					}
				})
			}
		})
		if tip := runtimeTooltip(rt); tip != "" {
			rowEl.Tooltip(tip)
		}
	})
}

func viewAboutGuideRow(ts *theme.ThemeState, act Actions) {
	aboutLinkRow(ts, "about-guide", locales.AboutGuide(), "", "", false, false, act.OpenGuide)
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
	aboutLinkRow(ts, "about-repo", locales.AboutRepo(), "", "minuque/piggy", true, true, open)
}

func viewAboutChangelogRow(ts *theme.ThemeState, act Actions) {
	aboutLinkRow(ts, "about-changelog", locales.AboutChangelog(), "", "", false, false, act.OpenChangelog)
}

func viewAboutLicenseRow(ts *theme.ThemeState, act Actions) {
	var open func()
	if act.OpenExternal != nil {
		open = func() { act.OpenExternal(repoURL + "/blob/main/LICENSE") }
	}
	aboutLinkRow(ts, "about-license", locales.AboutLicense(), "", "MIT", true, true, open)
}

func aboutLinkRow(ts *theme.ThemeState, key, title, desc, trailing string, trailingMono, external bool, onClick func()) {
	btn := ui.ButtonBase().Key(key).Label(title).Style(
		s.Width(s.Fill),
		s.Padding(14, 18),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	btn.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(title).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
				if desc != "" {
					ui.Text(desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				}
			})
			if trailing != "" {
				attrs := []s.Attr{s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)}
				if trailingMono {
					attrs = append(attrs, s.Font(ts.MonoFont()))
				}
				ui.Text(trailing).Style(attrs...)
			}
			icon := "chevron-right"
			if external {
				icon = "external-link"
			}
			theme.StaticIconFor(btn, icon, 14, s.Palette.TextMuted, s.Palette.Text)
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

func gatewaySummary(rt AboutRuntimeInfo) string {
	if !rt.Connected {
		return locales.AboutGatewayDisconnected()
	}
	parts := []string{"Node.js"}
	if addr := strings.TrimSpace(rt.GatewayAddress); addr != "" {
		parts = append(parts, addr)
	} else if v := strings.TrimSpace(rt.NodeVersion); v != "" {
		parts = append(parts, v)
	}
	return strings.Join(parts, " · ")
}

func runtimeTooltip(rt AboutRuntimeInfo) string {
	var parts []string
	if v := strings.TrimSpace(rt.NodeVersion); v != "" {
		parts = append(parts, "Node "+v)
	}
	if v := TrimPiVersion(rt.PiVersion); v != "" {
		parts = append(parts, "Pi "+v)
	}
	return strings.Join(parts, " · ")
}

func aboutDiagnostics(act Actions) string {
	up := aboutUpdate(act)
	rt := aboutRuntime(act)
	version := currentAppVersion(up)
	lines := []string{fmt.Sprintf("piggy %s", versionLabel(version))}
	lines = append(lines, "platform: "+platformLabel())
	if aboutBuildStamp != "" {
		lines = append(lines, "build: "+aboutBuildStamp)
	}
	if rt.Connected {
		lines = append(lines, "gateway: connected")
	} else {
		lines = append(lines, "gateway: disconnected")
	}
	if addr := strings.TrimSpace(rt.GatewayAddress); addr != "" {
		lines = append(lines, "gateway address: "+addr)
	}
	if v := strings.TrimSpace(rt.NodeVersion); v != "" {
		lines = append(lines, "node: "+v)
	}
	if v := TrimPiVersion(rt.PiVersion); v != "" {
		lines = append(lines, "pi: "+v)
	}
	return strings.Join(lines, "\n")
}
