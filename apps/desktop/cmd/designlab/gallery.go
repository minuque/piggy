package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func openGallery(key, title string, tabs []string, view func(tab int)) {
	mygo.NewWindow(mygo.WindowOptions{
		Title:     "Design Lab · " + title,
		Width:     1160,
		Height:    780,
		MinWidth:  820,
		MinHeight: 560,
		StateKey:  "designlab-" + key,
		Content:   ui.View(galleryView(title, tabs, view)),
	})
}

func galleryView(title string, tabs []string, view func(tab int)) func() {
	ts := theme.NewThemeState()
	tab := ui.NewSignal(0)
	mode := ui.NewSignal(0)
	return func() {
		c := ui.Current()
		ui.Effect(func() {
			ts.ThemeOverride.Set(mode.Get())
			ts.Apply(c)
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(theme.Space3, theme.Space5),
				s.Gap(theme.Space3),
				s.Align(s.Center),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Text(title).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold))
				ui.Spacer()
				ui.Segmented(tab, tabs...).Key("gallery-tab")
				ui.Segmented(mode, "跟随系统", "浅色", "深色").Key("gallery-theme")
			})
			ui.DynamicOn(tab.Get, func(idx int) {
				ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space5, theme.Space6, theme.Space8, theme.Space6), s.Gap(theme.Space5)).Children(func() {
						view(idx)
					})
				})
			})
		})
	}
}
