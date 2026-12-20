package nativeui

import (
	"strings"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/resources"
)

const updateInstalledToastID = "app-updated"

type changelogRelease struct {
	version string
	notes   string
}

func parseChangelog(src string) []changelogRelease {
	var out []changelogRelease
	for _, chunk := range strings.Split("\n"+strings.ReplaceAll(src, "\r\n", "\n"), "\n## ")[1:] {
		head, body, _ := strings.Cut(chunk, "\n")
		version, _, _ := strings.Cut(strings.Trim(strings.TrimSpace(head), "[]"), "]")
		version = strings.TrimPrefix(strings.TrimSpace(version), "v")
		if version == "" {
			continue
		}
		out = append(out, changelogRelease{version: version, notes: strings.TrimSpace(body)})
	}
	return out
}

func localChangelog() []changelogRelease {
	return parseChangelog(resources.Changelog(i18n.Locale()))
}

func hasRelease(releases []changelogRelease, version string) bool {
	for _, r := range releases {
		if r.version == version && r.notes != "" {
			return true
		}
	}
	return false
}

func (w *Workbench) openChangelog(version string) {
	w.changelogVersion.Set(version)
	w.changelogOpen.Set(true)
}

func (w *Workbench) showUpdateInstalledToast(info AppUpdateInfo) {
	if info.UpdatedFrom == "" || !hasRelease(localChangelog(), info.Version) {
		return
	}
	w.showToast(ui.Toast{
		ID:      updateInstalledToastID,
		Type:    "success",
		Timeout: -1,
		Title:   locales.AboutUpdateInstalled(info.Version),
		Action:  locales.AboutViewChanges(),
		OnAction: func() {
			w.openChangelog(info.Version)
		},
	})
}

func (w *Workbench) viewChangelog() {
	ui.DialogBase(w.changelogOpen, func(backdrop, panel ui.Element) {
		releases := localChangelog()
		if len(releases) > 0 && !hasRelease(releases, w.changelogVersion.Peek()) {
			w.changelogVersion.Set(releases[0].version)
		}
		selected := func() changelogRelease {
			v := w.changelogVersion.Get()
			for _, r := range releases {
				if r.version == v {
					return r
				}
			}
			return changelogRelease{}
		}
		opts := markdown.Options{
			CodeBlock: theme.MarkdownCodeBlock,
			OnLink: func(dest string) {
				if w.openExternal != nil {
					w.openExternal(dest)
				}
			},
		}

		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.5)))
		panel.Style(
			s.Width(1200),
			s.Height(800),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Radius(14),
			s.Background(theme.SidebarBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.32)}),
			s.Overflow(s.Clip),
		).Label(locales.AboutChangelog())

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(14, 14, 10, 24), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return locales.AboutChangelogTitle(w.changelogVersion.Get()) }).Style(
					s.FontSize(func() float32 { return w.themeState.FontPx(16) }),
					s.FontWeight(600),
				)
				ui.Spacer()
				theme.CloseButton(locales.CommonClose()).Key("changelog-close").OnClick(func() {
					w.changelogOpen.Set(false)
				})
			})
			ui.Divider()
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.ScrollView().Style(s.Width(148), s.Height(s.Fill), s.Padding(10, 8), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for _, r := range releases {
							version := r.version
							active := func() bool { return w.changelogVersion.Get() == version }
							ui.ButtonBase().Key("cl:"+version).Label("v"+version).Style(
								s.Width(s.Fill),
								s.Padding(7, 12),
								s.Radius(8),
								s.Hover(s.Background(theme.HoverBg)),
								s.Background(func() s.Color {
									if active() {
										return theme.SelectedBg
									}
									return s.Transparent
								}),
							).OnClick(func() {
								w.changelogVersion.Set(version)
							}).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
									ui.Text("v"+version).Style(
										s.FontSize(func() float32 { return w.themeState.FontPx(13) }),
										s.TextColor(func() s.Color {
											if active() {
												return s.Palette.Text
											}
											return s.Palette.TextMuted
										}),
										s.FontWeight(func() s.Weight {
											if active() {
												return s.Semibold
											}
											return s.Regular
										}),
									)
									if version == w.updateInfo.Peek().Version {
										ui.Spacer()
										ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.Accent))
									}
								})
							})
						}
					})
				})
				ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(8, 32, 32, 24)).Children(func() {
						ui.DynamicOn(func() string { return selected().notes }, func(notes string) {
							markdown.View(notes, &opts)
						})
					})
				})
			})
		})
	})
}
