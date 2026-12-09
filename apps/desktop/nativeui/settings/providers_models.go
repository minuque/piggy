package settings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	modelSearchThreshold  = 4
	modelVirtualThreshold = 60
	modelBulkMaxCount     = 30
)

func viewProviderModelsSection(ts *theme.ThemeState, st *State, hub *session.Hub, prov gateway.ProviderItem) {
	pui := st.ProvidersUI
	enabledCount := countEnabledModels(prov.Models)
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(locales.ProviderModelList()).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Text(locales.ProviderModelEnabledCount(enabledCount, len(prov.Models))).Style(
				s.FontSize(11.5),
				s.TextColor(s.Palette.TextMuted),
				s.Background(s.Palette.SurfaceHover),
				s.Padding(2, 8),
				s.Radius(999),
			)
			ui.Spacer()
			if len(prov.Models) > 1 && len(prov.Models) <= modelBulkMaxCount {
				targetEnable := enabledCount < len(prov.Models)
				bulkLbl := locales.ProviderEnableAll()
				if !targetEnable {
					bulkLbl = locales.ProviderDisableAll()
				}
				bulkBtn := ui.ButtonBase().Key("pbulk:" + prov.ID).Label(bulkLbl).Disabled(pui.BulkUpdating.Get).Style(
					s.Padding(4, 8),
					s.Radius(6),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
					setAllModelsEnabled(st, hub, prov, targetEnable)
				})
				bulkBtn.Children(func() {
					ui.Text(bulkLbl).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			}
			refBtn := ui.ButtonBase().Key("prefresh:" + prov.ID).Label(locales.ProviderRefreshModels()).Disabled(pui.RefreshingModels).Style(
				s.Padding(4, 8),
				s.Radius(6),
				s.Gap(5),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				refreshProviderCatalog(st, hub)
			})
			refBtn.Children(func() {
				theme.StaticIcon("rotate-cw", 13, s.Palette.Accent)
				ui.Text(locales.ProviderRefreshModels()).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(s.Palette.Accent))
			})
		})
		if len(prov.Models) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					st.PrefsRev.Get()
					favCount := countFavoriteModels(prov.ID, prov.Models, st.PrefsSig.Peek())
					ui.Segmented(
						pui.ModelFilter,
						locales.ProviderFilterAll(len(prov.Models)),
						locales.ProviderFilterEnabled(enabledCount),
						locales.ProviderFilterFavorites(favCount),
					).Key("pmodel-filter:" + prov.ID)
				})
				if len(prov.Models) > modelSearchThreshold {
					ui.Row().Style(
						s.Grow(1),
						s.MinWidth(140),
						s.Padding(5, 10),
						s.Gap(6),
						s.Align(s.Center),
						s.Radius(8),
						s.Background(theme.SurfaceCard),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
					).Children(func() {
						theme.StaticIcon("search", 13, s.Palette.TextMuted)
						ui.TextInput(pui.ModelSearch).
							Placeholder(locales.ProviderSearchModels()).
							Key("pmodel-search:" + prov.ID).
							Label(locales.ProviderSearchModels()).
							Style(
								s.Grow(1),
								s.MinWidth(0),
								s.BorderWidth(0),
								s.BorderColor(s.Transparent),
								s.Background(s.Transparent),
								s.Padding(1, 0),
								s.FontSize(12.5),
							)
						ui.Show(func() bool { return strings.TrimSpace(pui.ModelSearch.Get()) != "" }, func() {
							clr := ui.ButtonBase().Key("pmodel-search-clear").Label(locales.CommonClearSearch()).Style(
								s.Width(20), s.Height(20), s.Radius(10), s.Justify(s.Center), s.Align(s.Center), s.Hover(s.Background(theme.HoverBg)),
							).OnClick(func() { pui.ModelSearch.Set("") })
							clr.Children(func() { theme.StaticIcon("x", 12, s.Palette.TextMuted) })
						})
					})
				}
			})
		}
		ui.Dynamic(func() {
			st.PrefsRev.Get()
			q := pui.ModelSearch.Get()
			filter := pui.ModelFilter.Get()
			prefs := st.PrefsSig.Peek()
			visible := filterAndSortProviderModels(prov.ID, prov.Models, filter, q, st.DefaultModel, prefs)
			ui.Column().Style(
				s.Width(s.Fill),
				s.Radius(10),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Overflow(s.Clip),
			).Children(func() {
				if len(prov.Models) == 0 {
					ui.Text(locales.ProviderNoModels()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(16))
					return
				}
				if len(visible) == 0 {
					ui.Text(locales.ModelNoMatch()).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(16))
					return
				}
				if len(visible) > modelVirtualThreshold {
					ui.Box().Style(s.Width(s.Fill), s.Height(460)).Children(func() {
						ui.List(visible, func(m gateway.ProviderModelItem) string { return prov.ID + ":" + m.ID }, func(m gateway.ProviderModelItem, r ui.ListRow) {
							ui.Show(func() bool { return r.Index() > 0 }, func() {
								ui.Box().Style(s.Width(s.Fill), s.Padding(0, 14)).Children(func() { ui.Divider() })
							})
							viewProviderModelRow(ts, st, hub, prov, m)
						}).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
					return
				}
				for i, item := range visible {
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Padding(0, 14)).Children(func() { ui.Divider() })
					}
					viewProviderModelRow(ts, st, hub, prov, item)
				}
			})
		})
	})
}

func viewProviderModelsPreview(ts *theme.ThemeState, prov gateway.ProviderItem) {
	limit := min(len(prov.Models), 12)
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(locales.ProviderPreviewModels()).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Text(locales.ProviderModelCount(len(prov.Models))).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(10),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Padding(9, 14), s.Background(s.Palette.Surface)).Children(func() {
				ui.Text(locales.ProviderPreviewModelsHint()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			for i := 0; i < limit; i++ {
				m := prov.Models[i]
				ui.Divider()
				title := m.Name
				if title == "" {
					title = m.ID
				}
				ui.Row().Style(s.Width(s.Fill), s.Padding(8, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
					theme.ModelLogo(prov.ID, m.ID, 15)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(title).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						viewModelMetaChips(ts, m, title)
					})
				})
			}
		})
	})
}

func viewModelMetaChips(ts *theme.ThemeState, model gateway.ProviderModelItem, title string) {
	cw := formatModelContext(model.ContextWindow)
	cost := formatModelCost(model.Cost)
	hasImg := slices.Contains(model.Input, "image")
	if cw == "" && !model.Reasoning && !hasImg && cost == "" {
		if title != model.ID {
			ui.Text(model.ID).Style(s.Font(ts.MonoFont), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
		return
	}
	ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
		if cw != "" {
			ui.Text(cw).Style(s.Font(ts.MonoFont), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
		}
		if model.Reasoning {
			ui.Text(locales.ProviderCapReasoning()).Style(
				s.FontSize(10.5),
				s.TextColor(s.Palette.TextMuted),
				s.Background(s.Palette.SurfaceHover),
				s.Padding(1, 5),
				s.Radius(4),
				s.NoShrink(true),
			)
		}
		if hasImg {
			ui.Text(locales.ProviderCapImage()).Style(
				s.FontSize(10.5),
				s.TextColor(s.Palette.TextMuted),
				s.Background(s.Palette.SurfaceHover),
				s.Padding(1, 5),
				s.Radius(4),
				s.NoShrink(true),
			)
		}
		if cost != "" {
			ui.Text(cost).Style(s.Font(ts.MonoFont), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
		}
	})
}

func viewProviderModelRow(ts *theme.ThemeState, st *State, hub *session.Hub, prov gateway.ProviderItem, model gateway.ProviderModelItem) {
	pui := st.ProvidersUI
	modelKey := prov.ID + "/" + model.ID
	isDefault := st.DefaultModel != nil && st.DefaultModel.Provider == prov.ID && st.DefaultModel.ID == model.ID
	isFav := session.IsFavoriteModel(st.PrefsSig.Peek(), prov.ID, model.ID)
	customized := isModelCustomized(model)
	testing := pui.TestingModels[modelKey]
	title := model.Name
	if title == "" {
		title = model.ID
	}
	titleCol := s.Palette.Text
	if !model.Enabled {
		titleCol = s.Palette.TextMuted
	}
	toggleExpand := func() {
		if pui.ExpandedModelID.Peek() == modelKey {
			pui.ExpandedModelID.Set("")
			pui.ParamsDraft = nil
			return
		}
		pui.ParamsDraft = newModelParamsDraft(prov.ID, model)
		pui.ExpandedModelID.Set(modelKey)
	}
	ui.Column().Key("pm:" + prov.ID + ":" + model.ID).Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(50), s.Padding(8, 12, 8, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
			toggle := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(10), s.Align(s.Center), s.Cursor(s.CursorPointer)).OnClick(toggleExpand)
			toggle.Children(func() {
				theme.ModelLogo(prov.ID, model.ID, 16)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(title).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(titleCol), s.SingleLine(true))
						if isDefault {
							ui.Text(locales.ProviderDefault()).Style(
								s.FontSize(11),
								s.FontWeight(600),
								s.TextColor(s.Palette.Accent),
								s.Background(theme.SelectedBg),
								s.Padding(1, 6),
								s.Radius(999),
								s.NoShrink(true),
							)
						}
						if customized {
							ui.Text(locales.ProviderParamsCustomized()).Style(
								s.FontSize(11),
								s.FontWeight(500),
								s.TextColor(theme.Cyan),
								s.Background(theme.CyanSubtle),
								s.Padding(1, 6),
								s.Radius(999),
								s.NoShrink(true),
							)
						}
					})
					viewModelMetaChips(ts, model, title)
				})
			})
			favCol := s.Palette.TextMuted.Alpha(0.55)
			favLabel := locales.ModelFavorite()
			if isFav {
				favCol = theme.WarningSolid
				favLabel = locales.ModelUnfavorite()
			}
			favBtn := ui.ButtonBase().Key("pfav:" + prov.ID + ":" + model.ID).Label(favLabel).Tooltip(favLabel).Style(
				s.Width(26), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				hub.ToggleFavoriteModel(prov.ID, model.ID)
			})
			favBtn.Children(func() {
				theme.GlyphFor(favBtn, "star", 13.5, favCol)
			})
			testBtn := ui.ButtonBase().Key("ptestm:" + prov.ID + ":" + model.ID).Label(locales.ProviderTestModel()).Tooltip(locales.ProviderTestModel()).Disabled(!model.Enabled || testing).Style(
				s.Width(26), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				testProviderConnection(st, hub, prov.ID, model.ID, title)
			})
			testBtn.Children(func() {
				col := s.Palette.TextMuted
				if testing {
					col = theme.Cyan
				}
				theme.StaticIcon("zap", 13.5, col)
			})
			en := ui.NewSignal(model.Enabled)
			ui.Switch(en, "").Key("men:" + prov.ID + ":" + model.ID).Label(locales.ProviderModelEnabled(title)).OnChange(func() {
				setModelEnabled(st, hub, prov.ID, model.ID, en.Peek())
			})
			chevBtn := ui.ButtonBase().Key("pexp:" + prov.ID + ":" + model.ID).Label(locales.ProviderExpandModel()).Tooltip(locales.ProviderExpandModel()).Style(
				s.Width(24), s.Height(24), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(toggleExpand)
			chevBtn.Children(func() {
				ui.Show(func() bool { return pui.ExpandedModelID.Get() == modelKey }, func() {
					theme.StaticIcon("chevron-down", 13.5, s.Palette.Text)
				}, func() {
					theme.StaticIcon("chevron-right", 13.5, s.Palette.TextMuted)
				})
			})
		})
		ui.Show(func() bool { return pui.ExpandedModelID.Get() == modelKey }, func() {
			ui.Divider()
			viewModelParamsForm(st, hub, prov, model)
		})
	})
}

func viewModelParamsForm(st *State, hub *session.Hub, prov gateway.ProviderItem, model gateway.ProviderModelItem) {
	pui := st.ProvidersUI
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
	ui.Column().Key("mparams:" + prov.ID + ":" + model.ID).Style(
		s.Width(s.Fill),
		s.Padding(12, 16, 14, 16),
		s.Gap(12),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ThinkingLevel()).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
				if !model.Reasoning {
					ui.Text(locales.ProviderReasoningUnsupported()).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				}
			})
			initIdx := max(0, slices.Index(thinkingLevels, d.ThinkingLevel.Peek()))
			selIdx := ui.NewSignal(initIdx)
			seg := ui.SegmentedBase(selIdx)
			seg.Group.Key("mparams-thinking:" + model.ID).Label(locales.ThinkingLevel()).Style(
				s.Width(s.Fill), s.Padding(3), s.Gap(2), s.Radius(8), s.Background(theme.SurfaceCard), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).OnChange(func() {
				idx := selIdx.Peek()
				if idx >= 0 && idx < len(thinkingLevels) {
					d.ThinkingLevel.Set(thinkingLevels[idx])
				}
			})
			seg.Group.Children(func() {
				for i, lvl := range thinkingLevels {
					idx, lv := i, lvl
					disabled := lv != "off" && !model.Reasoning
					isActive := func() bool { return selIdx.Get() == idx }
					item := seg.Segment().Key("mth:" + lv).Label(lv).Disabled(disabled).Style(
						s.Grow(1), s.Padding(5, 4), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Background(func() s.Color {
							if isActive() {
								return theme.SelectedBg
							}
							return s.Transparent
						}),
					)
					item.Children(func() {
						ui.Text(lv).Style(s.FontSize(11.5), s.TextColor(func() s.Color {
							if isActive() {
								return s.Palette.Accent
							}
							return s.Palette.TextMuted
						}))
					})
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			labeledInput(locales.ProviderMaxTokens(), d.MaxTokens, locales.ProviderMaxTokensPlaceholder(), "mp-mt:"+model.ID, false, false)
			labeledInput(locales.ProviderContextWindow(), d.ContextWindow, locales.ProviderContextWindowPlaceholder(), "mp-cw:"+model.ID, false, false)
		})
		cp := ui.CollapsibleBase(d.AdvancedOpen)
		cp.Trigger.Key("mp-adv:" + model.ID).Label(locales.ProviderAdvancedParams()).Style(
			s.Gap(6), s.Align(s.Center), s.Padding(2, 0), s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Text(locales.ProviderAdvancedParams()).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Show(d.AdvancedOpen.Get, func() {
				theme.StaticIcon("chevron-down", 13, s.Palette.TextMuted)
			}, func() {
				theme.StaticIcon("chevron-right", 13, s.Palette.TextMuted)
			})
		})
		cp.Panel(func(panel ui.Element) {
			panel.Style(s.Width(s.Fill), s.Padding(8, 0, 0, 0), s.Gap(10))
			ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				labeledInput(locales.ProviderCompactionReserve(), d.ReserveTokens, locales.ProviderCompactionDefault(reserveDef), "mp-res:"+model.ID, false, false)
				labeledInput(locales.ProviderCompactionKeepRecent(), d.KeepRecent, locales.ProviderCompactionDefault(keepDef), "mp-keep:"+model.ID, false, false)
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ProviderSamplingParams()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.Spacer()
				ui.Button("+ "+locales.ProviderAddParam()).Key("mp-addp:"+model.ID).Style(s.Padding(3, 8), s.FontSize(11.5)).OnClick(func() {
					d.Sampling = append(d.Sampling, &KVRow{Key: ui.NewSignal(""), Value: ui.NewSignal("")})
					pui.bumpParams()
				})
			})
			ui.Dynamic(func() {
				pui.ParamsRev.Get()
				for i, kv := range d.Sampling {
					idx, rowKV := i, kv
					ui.Row().Key(fmt.Sprintf("mp-kv:%s:%d", model.ID, idx)).Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.TextInput(rowKV.Key).Placeholder(locales.ProviderParamKey()).Style(s.Grow(1), s.MinWidth(0))
						ui.TextInput(rowKV.Value).Placeholder(locales.ProviderParamValue()).Style(s.Grow(1), s.MinWidth(0))
						rm := ui.ButtonBase().Label(locales.ProviderRemoveParam()).Style(
							s.Width(26), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.DangerSubtle)),
						).OnClick(func() {
							d.Sampling = slices.Delete(d.Sampling, idx, idx+1)
							pui.bumpParams()
						})
						rm.Children(func() { theme.StaticIconFor(rm, "trash-2", 13.5, s.Palette.TextMuted, theme.DangerSolid) })
					})
				}
			})
		})
		ui.Dynamic(func() {
			pui.ParamsRev.Get()
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button(locales.ProviderParamsReset()).Key("mp-reset:" + model.ID).Disabled(d.Saving).OnClick(func() {
					resetModelParams(st, hub, prov.ID, model.ID)
				})
				ui.PrimaryButton(locales.CommonSave()).Key("mp-save:" + model.ID).Disabled(d.Saving).OnClick(func() {
					saveModelParams(st, hub, model.Reasoning)
				})
			})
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
