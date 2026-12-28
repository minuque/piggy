package genui

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	inputMinLines = 3
	inputMaxLines = 8
)

type inputProps struct {
	Label       string `json:"label"`
	Placeholder string `json:"placeholder"`
	Multiline   bool   `json:"multiline"`
	Required    bool   `json:"required"`
}

func (p inputProps) field() Field {
	return Field{Label: p.Label, Required: p.Required}
}

func viewInput(c Context, p inputProps) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		viewInputLabel(c, p.field())
		ui.DynamicOn(c.Waiting, func(waiting bool) {
			if waiting {
				viewTextField(c, p)
				return
			}
			var ok bool
			value := ui.Untrack(func() (v gateway.GenuiValue) { v, ok = c.Value(); return })
			switch {
			case ok && value.Kind == gateway.GenuiValueText:
				ui.Text(value.Text).Selectable().Style(style.Width(style.Fill), theme.Text(theme.TextMD), style.LineHeight(c.Theme.BodyLineHeight))
			case ui.Untrack(c.State) != session.GenuiSubmitted && p.Placeholder != "":
				ui.Text(p.Placeholder).Style(style.Width(style.Fill), theme.Text(theme.TextMD), style.TextColor(style.Palette.TextMuted))
			}
		})
	})
}

func viewTextField(c Context, p inputProps) {
	text := Local(c, "text", func() *ui.Signal[string] { return ui.NewSignal("") })
	ui.Watch(text.Get, func(typed, _ string) {
		if strings.TrimSpace(typed) == "" {
			c.ClearValue()
			return
		}
		c.SetValue(gateway.GenuiValue{Kind: gateway.GenuiValueText, Text: typed})
	})
	var el ui.Element
	if p.Multiline {
		el = kit.TextArea(text).Lines(inputMinLines, inputMaxLines).Placeholder(p.Placeholder).Element
	} else {
		el = kit.TextInput(text).Placeholder(p.Placeholder).Element
	}
	el.Key(c.Key("field")).Label(p.Label).
		Disabled(func() bool { return !c.Editable() }).
		Style(style.Width(style.Fill), theme.Text(theme.TextMD))
	c.Control(el)
}

func viewInputLabel(c Context, field Field) {
	note := func() string {
		_, answered := c.Value()
		switch {
		case c.Waiting() && !field.Required:
			return locales.GenuiOptional()
		case c.State() == session.GenuiSubmitted && !answered:
			return locales.GenuiNotAnswered()
		}
		return ""
	}
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Baseline)).Children(func() {
		ui.Text(field.Label).Style(theme.Text(theme.TextMD), style.FontWeight(theme.WeightMedium), style.MinWidth(0))
		ui.DynamicOn(note, func(text string) {
			if text != "" {
				ui.Text(text).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
			}
		})
	})
}
