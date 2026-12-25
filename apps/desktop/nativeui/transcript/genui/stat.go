package genui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type statProps struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Delta string `json:"delta"`
	Tone  string `json:"tone"`
}

func toneColor(tone string, fallback style.Color) style.Color {
	switch tone {
	case "info":
		return theme.Cyan
	case "success":
		return style.Palette.Success
	case "warning":
		return style.Palette.Warning
	case "danger":
		return style.Palette.Danger
	}
	return fallback
}

func viewStat(_ Context, p statProps) {
	valueColor, deltaColor := style.Palette.Text, toneColor(p.Tone, style.Palette.TextMuted)
	if p.Delta == "" {
		valueColor = toneColor(p.Tone, valueColor)
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceHalf)).Children(func() {
		ui.Text(p.Label).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Baseline), style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
			ui.Text(p.Value).Selectable().Style(theme.Text(theme.TextDisplay), style.FontWeight(theme.WeightSemibold), style.FontFeatures("tnum"), style.TextColor(valueColor))
			if p.Delta != "" {
				ui.Text(p.Delta).Selectable().Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightMedium), style.FontFeatures("tnum"), style.TextColor(deltaColor))
			}
		})
	})
}
