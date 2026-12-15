package settings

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
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const repoURL = "https://github.com/minuque/piggy"

var aboutBuildStamp = detectBuildStamp()

func viewAbout(ts *theme.ThemeState, act Actions) {
	viewAboutHero(ts, act)
	rows := []func(){
		func() { viewAboutGatewayRow(ts, act) },
		func() { viewAboutGuideRow(act) },
	}
	if act.Updater != nil {
		rows = append(rows, func() {
			ui.Dynamic(func() {
				viewAboutAutoUpdateRow(act, aboutUpdate(act))
			})
		})
	}
	group(locales.AboutRuntime(), nil, rows, "")
	group(locales.AboutProjectSupport(), nil, []func(){
		func() { viewAboutRepoRow(ts, act) },
		func() { viewAboutChangelogRow(ts, act) },
		func() { viewAboutCopyRow(ts, act) },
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

func viewAboutHero(ts *theme.ThemeState, act Actions) {
	ui.Dynamic(func() {
		up := aboutUpdate(act)
		version := strings.TrimSpace(up.Version)
		if version == "" {
			version = strings.TrimSpace(mygo.App.Version())
		}
		badge := versionLabel(version)
		if badge == "" {
			badge = locales.AboutVersionDev()
		}
		ui.Row().Key("about-hero").Label(locales.AboutTitle()).Style(
			s.Width(s.Fill),
			s.Padding(18, 20),
			s.Gap(16),
			s.Align(s.Center),
			s.Radius(12),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
		).Children(func() {
			theme.AppLogo(52)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text("Piggy").Style(s.FontSize(22), s.FontWeight(600), s.MaxLines(1), s.NoShrink(true))
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					aboutBadge(ts, badge, s.Palette.Accent, s.Palette.Accent.Alpha(0.14))
					aboutBadge(ts, platformLabel(), s.Palette.TextMuted, s.Palette.SurfaceHover)
				})
			})
			if act.Updater != nil && up.Supported {
				viewAboutUpdateButton(act, up)
			}
		})
	})
}

func viewAboutUpdateButton(act Actions, up AppUpdateInfo) {
	label := locales.AboutCheck()
	icon := "rotate-cw"
	if up.Latest != "" {
		label = locales.AboutViewUpdate()
		icon = "arrow-up"
	}
	btn := theme.PrimaryButton("").Key("update-check").Label(label).OnClick(act.Updater.Check)
	btn.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			theme.GlyphFor(btn, icon, 15, s.Palette.AccentText)
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(s.Palette.AccentText))
		})
	})
}

func aboutBadge(ts *theme.ThemeState, text string, fg, bg s.Color) {
	ui.Box().Style(
		s.Padding(3, 8),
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
			s.Gap(12),
			s.Align(s.Center),
		)
		rowEl.Children(func() {
			theme.StaticIcon("radio", 16, s.Palette.TextMuted)
			ui.Text(locales.AboutGatewayService()).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
			ui.Spacer()
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				aboutStatusDot(rt.Connected)
				ui.Text(gatewaySummary(rt)).Style(
					s.Font(ts.MonoFont()),
					s.FontSize(12.5),
					s.TextColor(s.Palette.Text),
					s.MaxLines(1),
				)
			})
		})
		if tip := runtimeTooltip(rt); tip != "" {
			rowEl.Tooltip(tip)
		}
	})
}

func viewAboutGuideRow(act Actions) {
	ui.Row().Key("row-guide").Style(
		s.Width(s.Fill),
		s.Padding(14, 18),
		s.Gap(12),
		s.Align(s.Center),
	).Children(func() {
		theme.StaticIcon("sparkles", 16, s.Palette.TextMuted)
		ui.Text(locales.AboutGuide()).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
		ui.Spacer()
		btn := theme.SecondaryButton(locales.AboutOpen()).Key("about-guide")
		if act.OpenGuide != nil {
			btn = btn.OnClick(act.OpenGuide)
		}
	})
}

func viewAboutAutoUpdateRow(act Actions, up AppUpdateInfo) {
	auto := ui.NewSignal(up.Auto)
	ui.Row().Key("row-update-auto").Style(
		s.Width(s.Fill),
		s.Padding(14, 18),
		s.Gap(12),
		s.Align(s.Center),
	).Children(func() {
		theme.StaticIcon("download", 16, s.Palette.TextMuted)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(locales.AboutAutoUpdate()).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1))
			ui.Text(locales.AboutAutoUpdateDesc()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Switch(auto, "").Key("update-auto").Label(locales.AboutAutoUpdate()).OnChange(func() {
				act.Updater.SetAuto(auto.Peek())
			})
		})
	})
}

func viewAboutRepoRow(ts *theme.ThemeState, act Actions) {
	var open func()
	if act.OpenExternal != nil {
		open = func() { act.OpenExternal(repoURL) }
	}
	aboutLinkRow(ts, "about-repo", "github", locales.AboutRepo(), "", "minuque/piggy", true, true, open)
}

func viewAboutChangelogRow(ts *theme.ThemeState, act Actions) {
	aboutLinkRow(ts, "about-changelog", "history", locales.AboutChangelog(), "", "", false, true, act.OpenChangelog)
}

func viewAboutCopyRow(ts *theme.ThemeState, act Actions) {
	aboutLinkRow(ts, "about-copy-diagnostics", "copy", locales.AboutCopyDiagnostics(), "", locales.AboutCopyDiagnosticsHint(), false, false, func() {
		if act.CopyText == nil {
			return
		}
		act.CopyText(aboutDiagnostics(act))
		if act.Toast != nil {
			act.Toast(ui.Toast{ID: "about-diagnostics", Type: "success", Title: locales.AboutDiagnosticsCopied()})
		}
	})
}

func viewAboutLicenseRow(ts *theme.ThemeState, act Actions) {
	var open func()
	if act.OpenExternal != nil {
		open = func() { act.OpenExternal(repoURL + "/blob/main/LICENSE") }
	}
	aboutLinkRow(ts, "about-license", "scale", locales.AboutLicense(), "", "MIT", true, false, open)
}

func aboutLinkRow(ts *theme.ThemeState, key, icon, title, desc, trailing string, trailingMono, external bool, onClick func()) {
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
			theme.StaticIconFor(btn, icon, 16, s.Palette.TextMuted, s.Palette.Text)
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
			if external {
				theme.StaticIconFor(btn, "external-link", 14, s.Palette.TextMuted, s.Palette.Text)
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
	version := strings.TrimSpace(up.Version)
	if version == "" {
		version = strings.TrimSpace(mygo.App.Version())
	}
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
