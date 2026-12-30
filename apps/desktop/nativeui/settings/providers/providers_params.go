package providers

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func tokenInput(ts *theme.ThemeState, label string, sig *ui.Signal[string], placeholder, key string) {
	ui.Column().Style(s.Grow(1), s.Width(0), s.MinWidth(0), s.Gap(theme.Space2)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(
			s.Width(s.Fill), s.Height(theme.ControlLG), s.Padding(0, theme.Space3, 0, 0), s.Gap(theme.Space2), s.Align(s.Center),
			s.Radius(theme.RadiusMD), s.BorderWidth(1), theme.Field(), s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		).Children(func() {
			ui.TextInputBase(sig).Placeholder(placeholder).Key(key).Label(label).Style(s.Grow(1), s.MinWidth(0), s.Padding(0, theme.Space3), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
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
	d := &ModelParamsDraft{
		ProviderID:    providerID,
		ModelID:       m.ID,
		ThinkingLevel: ui.NewSignal(tl),
		MaxTokens:     ui.NewSignal(mt),
		ContextWindow: ui.NewSignal(cw),
		ReserveTokens: ui.NewSignal(res),
		KeepRecent:    ui.NewSignal(keep),
		Sampling:      sampling,
	}
	d.Baseline = d.snapshot()
	return d
}

func (d *ModelParamsDraft) snapshot() string {
	values := []string{d.ThinkingLevel.Get(), d.MaxTokens.Get(), d.ContextWindow.Get(), d.ReserveTokens.Get(), d.KeepRecent.Get()}
	for _, row := range d.Sampling {
		k, v := row.Key.Get(), row.Value.Get()
		if k != "" || v != "" {
			values = append(values, k, v)
		}
	}
	raw, _ := json.Marshal(values)
	return string(raw)
}

func (d *ModelParamsDraft) dirty() bool {
	return d.snapshot() != d.Baseline
}

func (p *UIState) closeParams() {
	p.ParamsDraft = nil
	p.ParamsModelID.Set("")
}

func (p *UIState) leaveParams(then func()) {
	if p.ParamsDraft != nil && p.ParamsDraft.dirty() {
		p.pendingLeave = then
		p.DiscardConfirm.Set(true)
		return
	}
	p.closeParams()
	if then != nil {
		then()
	}
}

func (p *UIState) discardParams() {
	then := p.pendingLeave
	p.pendingLeave = nil
	p.closeParams()
	if then != nil {
		then()
	}
}

func viewModelParamsPage(ts *theme.ThemeState, st *State, hub *session.Hub, prov gateway.ProviderItem, model gateway.ProviderModelItem) {
	pui := st.UI
	if pui.ParamsDraft == nil || pui.ParamsDraft.ProviderID != prov.ID || pui.ParamsDraft.ModelID != model.ID {
		pui.ParamsDraft = newModelParamsDraft(prov.ID, model)
	}
	d := pui.ParamsDraft
	reserveDef, keepDef := 16384, 20000
	if st.CompactionDefaults != nil {
		if st.CompactionDefaults.ReserveTokens > 0 {
			reserveDef = st.CompactionDefaults.ReserveTokens
		}
		if st.CompactionDefaults.KeepRecentTokens > 0 {
			keepDef = st.CompactionDefaults.KeepRecentTokens
		}
	}
	title := model.Name
	if title == "" {
		title = model.ID
	}
	group := func(label string, content func()) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			ui.Text(label).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted))
			content()
		})
	}
	ui.Column().Key("mparams:"+prov.ID+":"+model.ID).Style(s.Width(s.Fill), s.Gap(theme.Space7)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Start)).Children(func() {
			back := ui.ButtonBase().Key("mparams-back").Label(locales.ProviderBack(prov.Name)).Style(
				s.Gap(theme.Space1), s.Align(s.Center), s.Padding(theme.SpaceHalf, theme.Space1), s.Radius(theme.RadiusSM), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() { pui.leaveParams(nil) })
			back.Children(func() {
				theme.StaticIcon("chevron-left", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				ui.Text(prov.Name).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
				logoBox(func() { theme.ModelLogo(prov.ID, model.ID, theme.IconXL) })
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.SingleLine(true), s.MinWidth(0)))
						if st.DefaultModel != nil && st.DefaultModel.Provider == prov.ID && st.DefaultModel.ID == model.ID {
							kit.Tag(locales.ProviderDefault(), theme.AccentInk, theme.SelectedBg)
						}
					})
					kit.CutTip(ui.Text(model.ID).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
				})
			})
		})
		group(locales.ThinkingLevel(), func() {
			if !model.Reasoning {
				ui.Text(locales.ProviderReasoningUnsupported()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				return
			}
			selIdx := ui.NewSignal(max(0, slices.Index(thinkingLevels, d.ThinkingLevel.Peek())))
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				ui.Segmented(selIdx,
					locales.ProviderLevelOff(), locales.ProviderLevelMinimal(), locales.ProviderLevelLow(), locales.ProviderLevelMedium(),
					locales.ProviderLevelHigh(), locales.ProviderLevelXHigh(), locales.ProviderLevelMax(),
				).Key("mparams-thinking:" + model.ID).Label(locales.ThinkingLevel()).Style(theme.Text(theme.TextSM)).OnChange(func() {
					if idx := selIdx.Peek(); idx >= 0 && idx < len(thinkingLevels) {
						d.ThinkingLevel.Set(thinkingLevels[idx])
					}
				})
			})
		})
		group(locales.ProviderLength(), func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
				tokenInput(ts, locales.ProviderMaxTokens(), d.MaxTokens, locales.ProviderMaxTokensPlaceholder(), "mp-mt:"+model.ID)
				tokenInput(ts, locales.ProviderContext(), d.ContextWindow, locales.ProviderContextWindowPlaceholder(), "mp-cw:"+model.ID)
			})
		})
		group(locales.ProviderCompaction(), func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
				tokenInput(ts, locales.ProviderCompactionReserve(), d.ReserveTokens, locales.ProviderCompactionDefault(reserveDef), "mp-res:"+model.ID)
				tokenInput(ts, locales.ProviderCompactionKeepRecent(), d.KeepRecent, locales.ProviderCompactionDefault(keepDef), "mp-keep:"+model.ID)
			})
		})
		viewSamplingParams(ts, pui, d, model.ID)
		ui.Dynamic(func() {
			pui.ParamsRev.Get()
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Justify(s.End)).Children(func() {
				kit.SecondaryButton(locales.ProviderParamsReset()).Key("mp-reset:" + model.ID).Disabled(d.Saving).OnClick(func() {
					resetModelParams(st, hub, prov.ID, model.ID)
				})
				kit.PrimaryButton(locales.CommonSave()).Key("mp-save:" + model.ID).Disabled(func() bool {
					pui.ParamsRev.Get()
					return d.Saving || !d.dirty()
				}).OnClick(func() {
					saveModelParams(st, hub, model.Reasoning)
				})
			})
		})
	})
}

func viewSamplingParams(ts *theme.ThemeState, pui *UIState, d *ModelParamsDraft, modelID string) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(locales.ProviderSamplingParams()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			textButton("mp-addp:"+modelID, "plus", locales.ProviderAddParam(), func() {
				d.Sampling = append(d.Sampling, &KVRow{Key: ui.NewSignal(""), Value: ui.NewSignal("")})
				pui.bumpParams()
			})
		})
		ui.Dynamic(func() {
			pui.ParamsRev.Get()
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				for i, kv := range d.Sampling {
					idx, rowKV := i, kv
					ui.Row().Key(fmt.Sprintf("mp-kv:%s:%d", modelID, idx)).Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						kit.TextInput(rowKV.Key).Placeholder(locales.ProviderParamKey()).Label(locales.ProviderParamKey()).Style(s.Grow(1), s.MinWidth(0), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
						kit.TextInput(rowKV.Value).Placeholder(locales.ProviderParamValue()).Label(locales.ProviderParamValue()).Style(s.Width(shared.ControlWidthSmall), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
						rm := kit.SquareButton(locales.ProviderRemoveParam(), theme.ControlMD).Style(s.Hover(s.Background(theme.DangerSolid))).OnClick(func() {
							d.Sampling = slices.Delete(d.Sampling, idx, idx+1)
							pui.bumpParams()
						})
						rm.Children(func() { theme.DangerGlyphFor(rm, "trash", theme.IconLG) })
					})
				}
			})
		})
	})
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
