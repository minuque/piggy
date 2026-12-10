package nativeui

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const updateInstalledToastID = "app-updated"

type changelogEntry struct {
	anchor  string
	text    string
	heading bool
}

func changelogOutline(src string) []changelogEntry {
	d := parser.Parse(src)
	var out []changelogEntry
	for i := range d.Len() {
		b := d.Block(i)
		if b.Kind != parser.Heading && b.Kind != parser.Item {
			continue
		}
		if b.Kind == parser.Item && nestedItem(d, b) {
			continue
		}
		text := changelogLine(d.Source()[b.Start:b.End])
		if text == "" {
			continue
		}
		out = append(out, changelogEntry{anchor: "b" + strconv.Itoa(i), text: text, heading: b.Kind == parser.Heading})
	}
	return out
}

func nestedItem(d *parser.Document, b *parser.Block) bool {
	for p := b.Parent; p >= 0; p = d.Block(p).Parent {
		if d.Block(p).Kind == parser.Item {
			return true
		}
	}
	return false
}

func changelogLine(raw string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(raw), "\n")
	line = strings.TrimLeft(line, "#")
	line = strings.TrimSpace(line)
	for _, marker := range []string{"- ", "* ", "+ "} {
		line = strings.TrimPrefix(line, marker)
	}
	if n := strings.IndexAny(line, ".)"); n > 0 && n <= 3 {
		if _, err := strconv.Atoi(line[:n]); err == nil {
			line = line[n+1:]
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(line, "`", ""))
}

func changelogAnchorBlock(_ *parser.Document, name string) int {
	if !strings.HasPrefix(name, "b") {
		return -1
	}
	i, err := strconv.Atoi(name[1:])
	if err != nil {
		return -1
	}
	return i
}

func (w *Workbench) showUpdateInstalledToast(info AppUpdateInfo) {
	if info.UpdatedFrom == "" || strings.TrimSpace(info.Notes) == "" {
		return
	}
	w.showToast(ui.Toast{
		ID:      updateInstalledToastID,
		Type:    "success",
		Timeout: -1,
		Title:   locales.AboutUpdateInstalled(info.Version),
		Action:  locales.AboutViewChanges(),
		OnAction: func() {
			w.changelogOpen.Set(true)
		},
	})
}

func (w *Workbench) viewChangelog() {
	ui.DialogBase(w.changelogOpen, func(backdrop, panel ui.Element) {
		info := w.updateInfo.Peek()
		title := locales.AboutChangelogTitle(info.Version)
		entries := changelogOutline(info.Notes)
		active := ui.NewSignal("")
		var doc *markdown.ViewElement
		opts := markdown.Options{
			AnchorBlock: changelogAnchorBlock,
			OnLink: func(dest string) {
				if w.openExternal != nil {
					w.openExternal(dest)
				}
			},
		}

		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.5)))
		panel.Style(
			s.Width(880),
			s.Height(640),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Radius(14),
			s.Background(theme.SidebarBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.32)}),
			s.Overflow(s.Clip),
		).Label(title)

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(14, 14, 10, 24), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(func() float32 { return w.themeState.FontPx(16) }), s.FontWeight(600))
				ui.Spacer()
				theme.IconButton("x", locales.CommonClose()).Key("changelog-close").OnClick(func() {
					w.changelogOpen.Set(false)
				})
			})
			ui.Divider()
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.ScrollView().Scrollbars(false).Style(s.Width(40), s.Padding(16, 0, 16, 12)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						for _, e := range entries {
							entry := e
							width := float32(10)
							if entry.heading {
								width = 16
							}
							ui.ButtonBase().Key("cl:"+entry.anchor).Label(entry.text).Tooltip(entry.text).Style(
								s.Width(s.Fill),
								s.Padding(3, 0),
								s.Align(s.Start),
							).OnClick(func() {
								active.Set(entry.anchor)
								if doc != nil {
									doc.ScrollToAnchor(entry.anchor)
								}
							}).Children(func() {
								ui.Box().Style(s.Width(width), s.Height(2), s.Radius(1), s.Background(func() s.Color {
									if active.Get() == entry.anchor {
										return s.Palette.Accent
									}
									return s.Palette.BorderStrong
								}))
							})
						}
					})
				})
				ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(8, 32, 32, 12)).Children(func() {
						doc = markdown.View(info.Notes, &opts)
					})
				})
			})
		})
	})
}
