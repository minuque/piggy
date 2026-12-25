package genui

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type choiceOption struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

type choiceProps struct {
	Label    string         `json:"label"`
	Options  []choiceOption `json:"options"`
	Multiple bool           `json:"multiple"`
}

func viewChoice(c Context, p choiceProps) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		viewInputLabel(c, p.Label)
		ui.Dynamic(func() {
			value, _ := c.Value()
			if value.Kind != gateway.GenuiValueChoice {
				value.Selected = nil
			}
			if p.Multiple {
				ui.Column().Role(ui.RoleGroup).Label(p.Label).Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
					for _, option := range p.Options {
						on := slices.Contains(value.Selected, option.Label)
						viewOption(ui.Checkbox(ui.NewSignal(on), ""), option, on)
					}
				})
				return
			}
			picked := ""
			if len(value.Selected) > 0 {
				picked = value.Selected[0]
			}
			selected := ui.NewSignal(picked)
			ui.RadioGroup(func() {
				for _, option := range p.Options {
					viewOption(ui.Radio(selected, option.Label, ""), option, option.Label == picked)
				}
			}).Label(p.Label).Style(style.Width(style.Fill), style.Gap(theme.Space2))
		})
	})
}

func viewOption(control ui.Element, option choiceOption, picked bool) {
	color := style.Palette.TextMuted
	if picked {
		color = style.Palette.Text
	}
	control.Label(option.Label).Disabled(true).DimDisabled(false).
		Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(theme.Space2)).
		Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Text(option.Label).Style(theme.Text(theme.TextMD), style.TextColor(color))
				if option.Description != "" {
					ui.Text(option.Description).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
				}
			})
		})
}
