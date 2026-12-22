package changelog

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

type release struct {
	version string
	notes   string
}

func parse(src string) []release {
	var out []release
	for _, chunk := range strings.Split("\n"+strings.ReplaceAll(src, "\r\n", "\n"), "\n## ")[1:] {
		head, body, _ := strings.Cut(chunk, "\n")
		version, _, _ := strings.Cut(strings.Trim(strings.TrimSpace(head), "[]"), "]")
		version = strings.TrimPrefix(strings.TrimSpace(version), "v")
		if version == "" {
			continue
		}
		out = append(out, release{version: version, notes: strings.TrimSpace(body)})
	}
	return out
}

func local() []release {
	return parse(resources.Changelog(i18n.Locale()))
}

func hasRelease(releases []release, version string) bool {
	for _, r := range releases {
		if r.version == version && r.notes != "" {
			return true
		}
	}
	return false
}

type State struct {
	Open    *ui.Signal[bool]
	Version *ui.Signal[string]
}

func NewState() *State {
	return &State{Open: ui.NewSignal(false), Version: ui.NewSignal("")}
}

func (st *State) Show(version string) {
	st.Version.Set(version)
	st.Open.Set(true)
}

func (st *State) InstalledToast(version, updatedFrom string) (ui.Toast, bool) {
	if updatedFrom == "" || !hasRelease(local(), version) {
		return ui.Toast{}, false
	}
	return ui.Toast{
		ID:       updateInstalledToastID,
		Type:     "success",
		Timeout:  -1,
		Title:    locales.AboutUpdateInstalled(version),
		Action:   locales.AboutViewChanges(),
		OnAction: func() { st.Show(version) },
	}, true
}

func View(ts *theme.ThemeState, st *State, current func() string, openExternal func(string)) {
	ui.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		releases := local()
		if len(releases) > 0 && !hasRelease(releases, st.Version.Peek()) {
			st.Version.Set(releases[0].version)
		}
		selected := func() release {
			v := st.Version.Get()
			for _, r := range releases {
				if r.version == v {
					return r
				}
			}
			return release{}
		}
		opts := markdown.Options{
			CodeBlock: theme.MarkdownCodeBlock,
			OnLink: func(dest string) {
				if openExternal != nil {
					openExternal(dest)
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
				ui.Text(func() string { return locales.AboutChangelogTitle(st.Version.Get()) }).Style(
					s.FontSize(func() float32 { return ts.FontPx(16) }),
					s.FontWeight(600),
				)
				ui.Spacer()
				theme.CloseButton(locales.CommonClose()).Key("changelog-close").OnClick(func() {
					st.Open.Set(false)
				})
			})
			ui.Divider()
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.ScrollView().Style(s.Width(148), s.Height(s.Fill), s.Padding(10, 8), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for _, r := range releases {
							version := r.version
							active := func() bool { return st.Version.Get() == version }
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
								st.Version.Set(version)
							}).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
									ui.Text("v"+version).Style(
										s.FontSize(func() float32 { return ts.FontPx(13) }),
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
									if version == current() {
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
