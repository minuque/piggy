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
	{theme.ButtonTertiary, "三级按钮"},
	{theme.ButtonGhost, "幽灵按钮"},
	{theme.ButtonText, "了解更多"},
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
				ui.Text("悬停看提亮（text 看箭头右移），按住看凹陷与下移，Tab 走焦点看焦点环。尺寸 md 与 lg，禁用行在最后。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string { return "最近点击：" + clicked.Get() }).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				demoSection("SM", theme.ButtonSizeSM, clicked)
				demoSection("MD", theme.ButtonSizeMD, clicked)
				demoSection("LG", theme.ButtonSizeLG, clicked)
				ui.Text("禁用").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
					for _, d := range demoButtons {
						theme.Button(d.variant, theme.ButtonSizeMD, d.label+"·禁用").
							Key("demo-disabled-" + d.label).
							Disabled(true)
					}
				})
			})
		})
	}
}

func demoSection(title string, size theme.ButtonSize, clicked *ui.Signal[string]) {
	ui.Text(title).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
		for _, d := range demoButtons {
			label := d.label
			theme.Button(d.variant, size, label).
				Key("demo-" + title + "-" + label).
				OnClick(func() { clicked.Set(label) })
		}
	})
}
