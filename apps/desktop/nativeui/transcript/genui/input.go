package genui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type inputProps struct {
	Label       string `json:"label"`
	Placeholder string `json:"placeholder"`
}

func viewInput(c Context, p inputProps) {
	ui.Column().Role(ui.RoleGroup).Label(p.Label).Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
		viewInputLabel(c, p.Label)
		ui.Dynamic(func() {
			value, ok := c.Value()
			switch {
			case ok && value.Kind == gateway.GenuiValueText && value.Text != "":
				ui.Text(value.Text).Selectable().Style(style.Width(style.Fill), theme.Text(theme.TextMD))
			case c.State() != session.GenuiSubmitted && p.Placeholder != "":
				ui.Text(p.Placeholder).Style(style.Width(style.Fill), theme.Text(theme.TextMD), style.TextColor(style.Palette.TextMuted))
			}
		})
	})
}

func viewInputLabel(c Context, label string) {
	unanswered := func() bool {
		if c.State() != session.GenuiSubmitted {
			return false
		}
		value, ok := c.Value()
		return !ok || value.Text == "" && len(value.Selected) == 0
	}
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Baseline)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextMD), style.FontWeight(theme.WeightMedium), style.MinWidth(0))
		ui.Show(unanswered, func() {
			ui.Text(locales.GenuiNotAnswered()).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
		})
	})
}
