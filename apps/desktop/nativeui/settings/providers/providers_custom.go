package providers

import (
	"fmt"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewCustomProviderForm(st *State, hub *session.Hub) {
	pui := st.UI
	d := pui.CustomDraft
	if d == nil {
		return
	}
	isEdit := d.EditID != ""
	keyPlaceholder := "sk-…"
	if d.Configured {
		keyPlaceholder = locales.ProviderKeySet()
	}

	ui.Column().Key("custom-provider-form").Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(theme.ControlXL),
				s.Height(theme.ControlXL),
				s.Radius(theme.RadiusMD),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
			).Children(func() {
				ui.DynamicOn(d.ID.Get, func(id string) {
					theme.VendorLogo(id, theme.IconXL)
				})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				kit.CutTip(ui.Text(func() string {
					if n := strings.TrimSpace(d.Name.Get()); n != "" {
						return n
					}
					if id := strings.TrimSpace(d.ID.Get()); id != "" {
						return id
					}
					return locales.ProviderNew()
				}).Style(theme.Text(theme.TextXL), s.FontWeight(600), s.MaxLines(1)))
				ui.Text(locales.ProviderGroupCustom()).Style(
					theme.Text(theme.TextSM),
					s.TextColor(s.Palette.TextMuted),
					s.Background(s.Palette.SurfaceHover),
					s.Padding(theme.SpaceHalf, theme.Space2),
					s.Radius(theme.RadiusFull),
				)
			})
		})

		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			ui.Text(locales.ProviderBasicInfo()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(theme.Space3, theme.Space4),
				s.Gap(theme.Space3),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					shared.LabeledInput(locales.ProviderIdLabel()+" *", d.ID, "my-provider", "cp-id", false, isEdit)
					shared.LabeledInput(locales.ProviderDisplayName(), d.Name, locales.ProviderDisplayNameOptional(), "cp-name", false, false)
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					shared.LabeledInput(locales.ProviderBaseUrl()+" *", d.BaseURL, "https://api.example.com/v1", "cp-baseurl", false, false)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
						ui.Text(locales.ProviderApiType()+" *").Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
						ui.Select(d.API, knownModelAPIs).Key("cp-api").Label(locales.ProviderApiType()).Style(s.Width(s.Fill))
					})
				})
				shared.LabeledInput(locales.ProviderApiKey(), d.APIKey, keyPlaceholder, "cp-apikey", true, false)
			})
		})

		viewCustomProviderAdvanced(st, d)

		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ProviderModelList()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
				ui.Dynamic(func() {
					pui.CustomRev.Get()
					ui.Text(locales.ProviderModelCount(len(d.Models))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				})
				ui.Spacer()
				kit.SecondaryButton("+ "+locales.ProviderAddModel()).Key("cp-add-model").Style(s.Padding(theme.Space1, theme.Space3), theme.Text(theme.TextSM)).OnClick(func() {
					d.Models = append(d.Models, &CustomModelDraft{
						ID:            ui.NewSignal(""),
						Name:          ui.NewSignal(""),
						ContextWindow: ui.NewSignal(""),
						MaxTokens:     ui.NewSignal(""),
						Reasoning:     ui.NewSignal(false),
						Image:         ui.NewSignal(false),
						CostInput:     ui.NewSignal(""),
						CostOutput:    ui.NewSignal(""),
						Open:          ui.NewSignal(true),
					})
					pui.bumpCustom()
				})
			})
			ui.Dynamic(func() {
				pui.CustomRev.Get()
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					for i := range d.Models {
						viewCustomModelCard(st, d, i)
					}
				})
			})
		})

		ui.Dynamic(func() {
			pui.CustomRev.Get()
			if d.ErrorText != "" {
				ui.Text(d.ErrorText).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Danger))
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				if isEdit {
					kit.DangerButton(locales.ProviderDelete()).Key("cp-delete").OnClick(func() {
						pui.DeleteConfirm.Set(true)
					})
				}
				ui.Spacer()
				kit.SecondaryButton(locales.CommonCancel()).Key("cp-cancel").OnClick(func() {
					pui.Creating.Set(false)
					pui.EditingID.Set("")
					pui.CustomDraft = nil
				})
				kit.PrimaryButton(locales.CommonSave()).Key("cp-save").Disabled(d.Saving).OnClick(func() {
					saveCustomProvider(st, hub)
				})
			})
		})
	})
}

func viewCustomProviderAdvanced(st *State, d *CustomProviderDraft) {
	pui := st.UI
	cp := ui.CollapsibleBase(d.AdvancedOpen)
	cp.Trigger.Key("cp-adv-toggle").Label(locales.ProviderAdvanced()).Style(
		s.Gap(theme.Space2), s.Align(s.Center), s.Padding(theme.SpaceHalf, 0), s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(locales.ProviderAdvanced()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		shared.ExpandChevron(cp.Trigger, d.AdvancedOpen.Get, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(
			s.Width(s.Fill),
			s.Padding(theme.Space3, theme.Space4),
			s.Gap(theme.Space3),
			s.Radius(theme.RadiusLG),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			shared.ExpandPanelMotion(),
		)
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				ui.Text(locales.ProviderThinkingFormat()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				ui.Select(d.ThinkingFormat, thinkingFormats).Key("cp-tf").Label(locales.ProviderThinkingFormat()).Style(s.Width(s.Fill))
			})
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(theme.Space4, 0, 0, 0)).Children(func() {
				ui.Text(locales.ProviderAuthHeader()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Text), s.Grow(1))
				ui.Switch(d.AuthHeader, "").Key("cp-auth-header").Label(locales.ProviderAuthHeader())
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(locales.ProviderHeaders()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			kit.SecondaryButton("+ "+locales.ProviderAddHeader()).Key("cp-add-hdr").Style(s.Padding(theme.Space1, theme.Space2), theme.Text(theme.TextSM)).OnClick(func() {
				d.Headers = append(d.Headers, &KVRow{Key: ui.NewSignal(""), Value: ui.NewSignal("")})
				pui.bumpCustom()
			})
		})
		ui.Dynamic(func() {
			pui.CustomRev.Get()
			if len(d.Headers) == 0 {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyRow,
					Kind:  kit.EmptyFirstUse,
					Title: locales.EmptyHeadersNone(),
					Primary: &kit.EmptyAction{
						Label: locales.ProviderAddHeader(),
						OnClick: func() {
							d.Headers = append(d.Headers, &KVRow{Key: ui.NewSignal(""), Value: ui.NewSignal("")})
							pui.bumpCustom()
						},
					},
				})
				return
			}
			for i, h := range d.Headers {
				idx, rowHdr := i, h
				ui.Row().Key(fmt.Sprintf("cp-hdr:%d", idx)).Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					ui.TextInput(rowHdr.Key).Placeholder(locales.ProviderHeaderKey()).Style(s.Grow(1), s.MinWidth(0))
					ui.TextInput(rowHdr.Value).Placeholder(locales.ProviderHeaderValue()).Style(s.Grow(1), s.MinWidth(0))
					rm := ui.ButtonBase().Label(locales.ProviderRemoveParam()).Style(
						s.Width(theme.ControlMD), s.Height(theme.ControlMD), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.DangerSolid)),
					).OnClick(func() {
						d.Headers = slices.Delete(d.Headers, idx, idx+1)
						pui.bumpCustom()
					})
					rm.Children(func() { theme.DangerGlyphFor(rm, "trash", theme.IconMD) })
				})
			}
		})
	})
}

func viewCustomModelCard(st *State, d *CustomProviderDraft, idx int) {
	pui := st.UI
	m := d.Models[idx]
	ui.Column().Key(fmt.Sprintf("cp-model:%d", idx)).Style(
		s.Width(s.Fill),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(46), s.Padding(theme.Space2, theme.Space3, theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			toggle := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center), s.Cursor(s.CursorPointer)).OnClick(func() {
				m.Open.Set(!m.Open.Peek())
			})
			toggle.Children(func() {
				ui.Dynamic(func() {
					theme.ModelLogo(d.ID.Get(), m.ID.Get(), theme.IconMD).Style(theme.TextIcon(theme.TextMD))
				})
				kit.CutTip(ui.Text(func() string {
					if id := strings.TrimSpace(m.ID.Get()); id != "" {
						return id
					}
					return locales.ProviderNewModel()
				}).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.Grow(1), s.SingleLine(true)))
				ui.Text(func() string {
					if cw := strings.TrimSpace(m.ContextWindow.Get()); cw != "" {
						return cw
					}
					return "—"
				}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			})
			rm := ui.ButtonBase().Key(fmt.Sprintf("cp-rm-model:%d", idx)).Label(locales.ProviderRemoveModel()).Tooltip(locales.ProviderRemoveModel()).Style(
				s.Width(theme.ControlMD), s.Height(theme.ControlMD), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.DangerSolid)),
			).OnClick(func() {
				d.Models = slices.Delete(d.Models, idx, idx+1)
				pui.bumpCustom()
			})
			rm.Children(func() { theme.DangerGlyphFor(rm, "trash", theme.IconMD) })
			chev := ui.ButtonBase().Label(locales.ProviderExpandModel()).Style(
				s.Width(theme.ControlSM), s.Height(theme.ControlSM), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				m.Open.Set(!m.Open.Peek())
			})
			chev.Children(func() {
				shared.ExpandChevron(chev, m.Open.Get, theme.IconMD)
			})
		})
		ui.Show(m.Open.Get, func() {
			ui.Column().Style(s.Width(s.Fill), shared.ExpandPanelMotion()).Children(func() {
				ui.Divider()
				ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4, theme.Space3, theme.Space4), s.Gap(theme.Space2), s.Background(s.Palette.Background)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
						shared.LabeledInput(locales.ProviderModelId(), m.ID, "gpt-4.1", fmt.Sprintf("cpm-id:%d", idx), false, false)
						shared.LabeledInput(locales.ProviderDisplayName(), m.Name, locales.ProviderModelDisplayNameOptional(), fmt.Sprintf("cpm-name:%d", idx), false, false)
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
						shared.LabeledInput(locales.ProviderContextWindow(), m.ContextWindow, "128000", fmt.Sprintf("cpm-cw:%d", idx), false, false)
						shared.LabeledInput(locales.ProviderMaxTokens(), m.MaxTokens, "16384", fmt.Sprintf("cpm-mt:%d", idx), false, false)
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
						shared.LabeledInput(locales.ProviderCostInput(), m.CostInput, "0", fmt.Sprintf("cpm-ci:%d", idx), false, false)
						shared.LabeledInput(locales.ProviderCostOutput(), m.CostOutput, "0", fmt.Sprintf("cpm-co:%d", idx), false, false)
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
						ui.Row().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
							ui.Text(locales.ProviderImageInput()).Style(theme.Text(theme.TextMD), s.Grow(1))
							ui.Switch(m.Image, "").Key(fmt.Sprintf("cpm-img:%d", idx)).Label(locales.ProviderImageInput())
						})
						ui.Row().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
							ui.Text(locales.ProviderReasoning()).Style(theme.Text(theme.TextMD), s.Grow(1))
							ui.Switch(m.Reasoning, "").Key(fmt.Sprintf("cpm-rea:%d", idx)).Label(locales.ProviderReasoning())
						})
					})
				})
			})
		})
	})
}

func newCustomDraft(prov *gateway.ProviderItem) *CustomProviderDraft {
	if prov == nil {
		return &CustomProviderDraft{
			ID:             ui.NewSignal(""),
			Name:           ui.NewSignal(""),
			BaseURL:        ui.NewSignal(""),
			API:            ui.NewSignal(knownModelAPIs[0]),
			APIKey:         ui.NewSignal(""),
			AuthHeader:     ui.NewSignal(false),
			ThinkingFormat: ui.NewSignal("auto"),
			AdvancedOpen:   ui.NewSignal(false),
		}
	}
	api := prov.API
	if api == "" {
		api = knownModelAPIs[0]
	}
	authHdr := prov.AuthHeader != nil && *prov.AuthHeader
	tf := "auto"
	if prov.Compat != nil && prov.Compat.ThinkingFormat != "" {
		tf = prov.Compat.ThinkingFormat
	}
	keys := make([]string, 0, len(prov.Headers))
	for k := range prov.Headers {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	headers := make([]*KVRow, 0, len(keys))
	for _, k := range keys {
		headers = append(headers, &KVRow{Key: ui.NewSignal(k), Value: ui.NewSignal(prov.Headers[k])})
	}
	models := make([]*CustomModelDraft, 0, len(prov.Models))
	for _, m := range prov.Models {
		cw, mt := "", ""
		if m.ContextWindow > 0 {
			cw = strconv.Itoa(m.ContextWindow)
		}
		if m.MaxTokens > 0 {
			mt = strconv.Itoa(m.MaxTokens)
		}
		ci, co := "", ""
		if m.Cost != nil {
			ci = strconv.FormatFloat(m.Cost.Input, 'f', -1, 64)
			co = strconv.FormatFloat(m.Cost.Output, 'f', -1, 64)
		}
		models = append(models, &CustomModelDraft{
			ID:             ui.NewSignal(m.ID),
			Name:           ui.NewSignal(m.Name),
			ContextWindow:  ui.NewSignal(cw),
			MaxTokens:      ui.NewSignal(mt),
			Reasoning:      ui.NewSignal(m.Reasoning),
			Image:          ui.NewSignal(slices.Contains(m.Input, "image")),
			CostInput:      ui.NewSignal(ci),
			CostOutput:     ui.NewSignal(co),
			Open:           ui.NewSignal(false),
			SamplingParams: m.SamplingParams,
		})
	}
	return &CustomProviderDraft{
		EditID:         prov.ID,
		ID:             ui.NewSignal(prov.ID),
		Name:           ui.NewSignal(prov.Name),
		BaseURL:        ui.NewSignal(prov.BaseURL),
		API:            ui.NewSignal(api),
		APIKey:         ui.NewSignal(""),
		AuthHeader:     ui.NewSignal(authHdr),
		ThinkingFormat: ui.NewSignal(tf),
		AdvancedOpen:   ui.NewSignal(tf != "auto" || authHdr || len(headers) > 0),
		Configured:     prov.Status.Configured,
		Headers:        headers,
		Models:         models,
	}
}

func buildCustomProviderPayload(d *CustomProviderDraft) (string, map[string]any, string) {
	id := strings.TrimSpace(d.ID.Peek())
	baseURL := strings.TrimSpace(d.BaseURL.Peek())
	if id == "" || baseURL == "" {
		return "", nil, locales.ProviderRequiredFields()
	}
	name := strings.TrimSpace(d.Name.Peek())
	if name == "" {
		name = id
	}
	api := strings.TrimSpace(d.API.Peek())
	if api == "" {
		api = knownModelAPIs[0]
	}
	seen := make(map[string]bool)
	models := make([]map[string]any, 0, len(d.Models))
	for _, m := range d.Models {
		mid := strings.TrimSpace(m.ID.Peek())
		if mid == "" || seen[mid] {
			continue
		}
		seen[mid] = true
		input := []string{"text"}
		if m.Image.Peek() {
			input = []string{"text", "image"}
		}
		entry := map[string]any{
			"id":        mid,
			"input":     input,
			"reasoning": m.Reasoning.Peek(),
		}
		if mn := strings.TrimSpace(m.Name.Peek()); mn != "" {
			entry["name"] = mn
		} else {
			entry["name"] = nil
		}
		if cw, ok := parsePositiveInt(m.ContextWindow.Peek()); ok {
			entry["contextWindow"] = cw
		} else {
			entry["contextWindow"] = nil
		}
		if mt, ok := parsePositiveInt(m.MaxTokens.Peek()); ok {
			entry["maxTokens"] = mt
		} else {
			entry["maxTokens"] = nil
		}
		if m.SamplingParams != nil {
			entry["samplingParams"] = m.SamplingParams
		}
		ciText := strings.TrimSpace(m.CostInput.Peek())
		coText := strings.TrimSpace(m.CostOutput.Peek())
		if ciText == "" && coText == "" {
			entry["cost"] = nil
		} else {
			ci, ok1 := parseNonNegativeFloat(ciText)
			co, ok2 := parseNonNegativeFloat(coText)
			if ok1 && ok2 {
				entry["cost"] = map[string]float64{"input": ci, "output": co}
			}
		}
		models = append(models, entry)
	}
	headers := make(map[string]string)
	for _, h := range d.Headers {
		k := strings.TrimSpace(h.Key.Peek())
		if k != "" {
			headers[k] = strings.TrimSpace(h.Value.Peek())
		}
	}
	payload := map[string]any{
		"name":       name,
		"baseUrl":    baseURL,
		"api":        api,
		"authHeader": d.AuthHeader.Peek(),
		"models":     models,
	}
	if apiKey := strings.TrimSpace(d.APIKey.Peek()); apiKey != "" {
		payload["apiKey"] = apiKey
	}
	if len(headers) > 0 {
		payload["headers"] = headers
	} else {
		payload["headers"] = nil
	}
	tf := strings.TrimSpace(d.ThinkingFormat.Peek())
	if tf != "" && tf != "auto" {
		payload["compat"] = map[string]string{"thinkingFormat": tf}
	} else {
		payload["compat"] = nil
	}
	return id, payload, ""
}
