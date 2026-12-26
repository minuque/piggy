package providers

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func tokenInput(ts *theme.ThemeState, label string, sig *ui.Signal[string], placeholder, key string) {
	ui.Column().Style(s.Grow(1), s.Width(0), s.MinWidth(0), s.Gap(theme.Space2)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.TextInput(sig).Placeholder(placeholder).Key(key).Label(label).Style(s.Grow(1), s.MinWidth(0), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
			ui.Text(locales.ProviderTokensUnit()).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		})
	})
}

func newModelParamsDraft(providerID string, m gateway.ProviderModelItem) *ModelParamsDraft {
	tl := m.ThinkingLevel
	if tl == "" {
		tl = "off"
	}
	mt, cw, res, keep := "", "", "", ""
	if m.MaxTokens > 0 {
		mt = strconv.Itoa(m.MaxTokens)
	}
	if m.ContextWindow > 0 {
		cw = strconv.Itoa(m.ContextWindow)
	}
	if m.CompactionOverride != nil {
		if m.CompactionOverride.ReserveTokens != nil {
			res = strconv.Itoa(*m.CompactionOverride.ReserveTokens)
		}
		if m.CompactionOverride.KeepRecentTokens != nil {
			keep = strconv.Itoa(*m.CompactionOverride.KeepRecentTokens)
		}
	}
	keys := make([]string, 0, len(m.SamplingParams))
	for k := range m.SamplingParams {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	sampling := make([]*KVRow, 0, len(keys))
	for _, k := range keys {
		sampling = append(sampling, &KVRow{
			Key:   ui.NewSignal(k),
			Value: ui.NewSignal(formatSamplingValue(m.SamplingParams[k])),
		})
	}
	return &ModelParamsDraft{
		ProviderID:    providerID,
		ModelID:       m.ID,
		ThinkingLevel: ui.NewSignal(tl),
		MaxTokens:     ui.NewSignal(mt),
		ContextWindow: ui.NewSignal(cw),
		ReserveTokens: ui.NewSignal(res),
		KeepRecent:    ui.NewSignal(keep),
		AdvancedOpen:  ui.NewSignal(res != "" || keep != "" || len(sampling) > 0),
		Sampling:      sampling,
	}
}

func buildModelParamsPatch(d *ModelParamsDraft, reasoning bool) (map[string]any, bool) {
	mt, ok1 := parseOptionalRangeInt(d.MaxTokens.Peek(), 1, 1_000_000)
	cw, ok2 := parseOptionalRangeInt(d.ContextWindow.Peek(), 1_000, 10_000_000)
	res, ok3 := parseOptionalRangeInt(d.ReserveTokens.Peek(), 0, 10_000_000)
	keep, ok4 := parseOptionalRangeInt(d.KeepRecent.Peek(), 0, 10_000_000)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, false
	}
	patch := map[string]any{
		"maxTokens":                  mt,
		"contextWindow":              cw,
		"compactionReserveTokens":    res,
		"compactionKeepRecentTokens": keep,
	}
	tl := d.ThinkingLevel.Peek()
	if !reasoning || tl == "" || tl == "off" {
		if reasoning && tl == "off" {
			patch["thinkingLevel"] = "off"
		} else {
			patch["thinkingLevel"] = nil
		}
	} else {
		patch["thinkingLevel"] = tl
	}
	sampling := make(map[string]any)
	for _, row := range d.Sampling {
		k := strings.TrimSpace(row.Key.Peek())
		if k == "" {
			continue
		}
		if v, ok := parseSamplingValue(row.Value.Peek()); ok {
			sampling[k] = v
		}
	}
	if len(sampling) > 0 {
		patch["samplingParams"] = sampling
	} else {
		patch["samplingParams"] = nil
	}
	return patch, true
}
