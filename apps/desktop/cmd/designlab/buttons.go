package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var demoButtons = []struct {
	variant theme.ButtonVariant
	label   string
}{
	{theme.ButtonPrimary, "主按钮"},
	{theme.ButtonSecondary, "次按钮"},
	{theme.ButtonDanger, "删除"},
}

func buttonsView(override int) func() {
	ts := theme.NewThemeState()
	ts.ThemeOverride.Set(override)
	clicked := ui.NewSignal("尚未点击任何按钮")
	return func() {
		ui.Effect(func() { ts.Apply(ui.Current()) })
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(28), s.Gap(20), s.Width(s.Fill)).Children(func() {
				ui.Text("按钮变体").Style(s.FontSize(20), s.FontWeight(600))
				ui.Text("参数对齐 kero：30px 高、13px 字、贴边投影。悬停换色，按下加深。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string { return "最近点击：" + clicked.Get() }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.Text("变体").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
					for _, d := range demoButtons {
						label := d.label
						theme.Button(d.variant, label).
							Key("demo-" + label).
							OnClick(func() { clicked.Set(label) })
					}
				})
				ui.Text("禁用").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
					for _, d := range demoButtons {
						theme.Button(d.variant, d.label+"·禁用").
							Key("demo-disabled-" + d.label).
							Disabled(true)
					}
				})
			})
		})
	}
}
