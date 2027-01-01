package genui

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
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
	Required *bool          `json:"required"`
}

func (p choiceProps) field() Field {
	return Field{Label: p.Label, Required: p.Required == nil || *p.Required}
}

func viewChoice(c Context, p choiceProps) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		viewInputLabel(c, p.field())
		ui.DynamicOn(c.Waiting, func(bool) {
			if p.Multiple {
				viewChecks(c, p)
			} else {
				viewRadios(c, p)
			}
		})
	})
}

func (c Context) picked() []string {
	if value, ok := c.Value(); ok && value.Kind == gateway.GenuiValueChoice {
		return value.Selected
	}
	return nil
}

func (c Context) pick(selected []string) {
	if slices.Equal(selected, ui.Untrack(c.picked)) {
		return
	}
	if len(selected) == 0 {
		c.ClearValue()
		return
	}
	c.SetValue(gateway.GenuiValue{Kind: gateway.GenuiValueChoice, Selected: selected})
}

func viewChecks(c Context, p choiceProps) {
	picked := ui.Untrack(c.picked)
	checks := make([]*ui.Signal[bool], len(p.Options))
	for i, option := range p.Options {
		checks[i] = ui.NewSignal(slices.Contains(picked, option.Label))
	}
	ui.Column().Role(ui.RoleGroup).Label(p.Label).Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		for i, option := range p.Options {
			el := ui.Checkbox(checks[i], "")
			viewOption(c, el, option, checks[i].Get)
			if i == 0 {
				c.Control(el)
			}
		}
	})
	if !ui.Untrack(c.Waiting) {
		return
	}
	ui.WatchFunc(func() []string {
		var selected []string
		for i, option := range p.Options {
			if checks[i].Get() {
				selected = append(selected, option.Label)
			}
		}
		return selected
	}, func(selected, _ []string) { c.pick(selected) }, slices.Equal)
}

func viewRadios(c Context, p choiceProps) {
	initial := ""
	if picked := ui.Untrack(c.picked); len(picked) > 0 {
		initial = picked[0]
	}
	selected := ui.NewSignal(initial)
	ui.RadioGroup(func() {
		for i, option := range p.Options {
			el := ui.Radio(selected, option.Label, "")
			viewOption(c, el, option, func() bool { return selected.Get() == option.Label })
			if i == 0 {
				c.Control(el)
			}
		}
	}).Label(p.Label).Style(style.Width(style.Fill), style.Gap(theme.Space2))
	if !ui.Untrack(c.Waiting) {
		return
	}
	ui.Watch(selected.Get, func(label, _ string) {
		if label == "" {
			c.pick(nil)
		} else {
			c.pick([]string{label})
		}
	})
	if !p.field().Required {
		ui.Show(func() bool { return selected.Get() != "" && c.Editable() }, func() {
			kit.SmallGhostButton(locales.GenuiClearChoice()).Key(c.Key("clear")).
				Style(style.AlignSelf(style.Start)).
				OnClick(func() { selected.Set("") })
		})
	}
}

func viewOption(c Context, control ui.Element, option choiceOption, picked func() bool) {
	control.Label(option.Label).Key(c.Key("option:"+option.Label)).
		Disabled(func() bool { return !c.Editable() }).DimDisabled(false).
		Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(theme.Space2), style.Cursor(func() style.CursorShape {
			if c.Editable() {
				return style.CursorPointer
			}
			return style.CursorDefault
		})).
		Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				ui.Text(option.Label).Style(theme.Text(theme.TextMD), style.TextColor(func() style.Color {
					if c.Editable() || picked() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}))
				if option.Description != "" {
					ui.Text(option.Description).Style(theme.Text(theme.TextSM), style.LineHeight(theme.LineCompact), style.TextColor(style.Palette.TextMuted))
				}
			})
		})
}
