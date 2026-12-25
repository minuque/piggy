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

const (
	modelSearchThreshold = 4
	modelRowHeight       = 54
	modelRowsVisible     = 8
)

func viewProviderModelsSection(ts *theme.ThemeState, st *State, hub *session.Hub, prov gateway.ProviderItem) {
	pui := st.UI
	enabledCount := countEnabledModels(prov.Models)
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(theme.ControlLG), s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Text(locales.ProviderModelList()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			if len(prov.Models) > 0 {
				ui.Dynamic(func() {
					st.PrefsRev.Get()
					favCount := countFavoriteModels(prov.ID, prov.Models, st.PrefsSig.Peek())
					ui.Segmented(
						pui.ModelFilter,
						locales.ProviderFilterAll(len(prov.Models)),
						locales.ProviderFilterEnabled(enabledCount),
						locales.ProviderFilterFavorites(favCount),
					).Key("pmodel-filter:" + prov.ID).Label(locales.ProviderModelList()).Style(theme.Text(theme.TextSM))
				})
			}
			ui.Spacer()
			if len(prov.Models) > modelSearchThreshold {
				ui.SearchField(pui.ModelSearch).
					Placeholder(locales.ProviderSearchModels()).
					Key("pmodel-search:"+prov.ID).
					Label(locales.ProviderSearchModels()).
					Style(
						s.Width(180),
						s.MinHeight(theme.ControlMD),
						s.Padding(theme.Space1, theme.Space6, theme.Space1, theme.Space7),
						s.Radius(theme.RadiusSM),
						s.Background(theme.SurfaceCard),
						theme.Text(theme.TextSM),
					)
			}
			theme.IconButton("rotate-cw", locales.ProviderRefreshModels()).
				Key("prefresh:" + prov.ID).
				Disabled(func() bool { return pui.RefreshingModels }).
				OnClick(func() { refreshProviderCatalog(st, hub) })
		})
		ui.Dynamic(func() {
			st.PrefsRev.Get()
			q := pui.ModelSearch.Get()
			filter := pui.ModelFilter.Get()
			prefs := st.PrefsSig.Peek()
			visible := filterAndSortProviderModels(prov.ID, prov.Models, filter, q, st.DefaultModel, prefs)
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxHeight(s.Percent(100)),
				s.MinHeight(0),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Overflow(s.Clip),
			).Children(func() {
				if len(prov.Models) == 0 {
					kit.EmptyState(kit.EmptyStateSpec{
						Size:  kit.EmptyRow,
						Kind:  kit.EmptyFirstUse,
						Title: locales.ProviderNoModels(),
						Primary: &kit.EmptyAction{
							Label:   locales.CommonRefresh(),
							Key:     "pmodel-empty-refresh:" + prov.ID,
							OnClick: func() { refreshProviderCatalog(st, hub) },
						},
					})
					return
				}
				if len(visible) == 0 {
					rawQ := strings.TrimSpace(q)
					if rawQ != "" {
						kit.NoResults(kit.NoResultsSpec{
							Key:      "pmodel-no-match:" + prov.ID,
							Title:    locales.EmptyModelNoMatchQuery(rawQ),
							ClearKey: "pmodel-clear-filter:" + prov.ID,
							OnClear:  func() { pui.ModelSearch.Set("") },
						})
						return
					}
					title := locales.ModelNoMatch()
					switch {
					case filter == 1:
						title = locales.EmptyModelNoEnabled()
					case filter == 2:
						title = locales.ModelNoFavorites()
					}
					kit.EmptyState(kit.EmptyStateSpec{
						Size:         kit.EmptyRow,
						Kind:         kit.EmptyNoResults,
						Title:        title,
						LiveAnnounce: true,
						Primary: &kit.EmptyAction{
							Label: locales.EmptyViewAll(),
							Key:   "pmodel-clear-filter:" + prov.ID,
							OnClick: func() {
								pui.ModelSearch.Set("")
								pui.ModelFilter.Set(0)
							},
						},
					})
					return
				}
				ui.List(visible, func(m gateway.ProviderModelItem) string { return prov.ID + ":" + m.ID }, func(m gateway.ProviderModelItem, r ui.ListRow) {
					ui.Show(func() bool { return r.Index() > 0 }, func() {
						ui.Box().Style(s.Width(s.Fill), s.Padding(0, theme.Space4)).Children(func() { ui.Divider() })
					})
					viewProviderModelRow(ts, st, hub, prov, m)
				}).Style(
					s.Width(s.Fill),
					s.Height(s.Auto),
					s.MaxHeight(func() float32 {
						return ts.FontPx(modelRowHeight*modelRowsVisible) + float32(modelRowsVisible-1)
					}),
				)
			})
		})
	})
}

func viewProviderModelsPreview(ts *theme.ThemeState, prov gateway.ProviderItem) {
	limit := min(len(prov.Models), 12)
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Text(locales.ProviderPreviewModels()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Text(locales.ProviderModelCount(len(prov.Models))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		})
		ui.Column().Style(
			s.Width(s.Fill),
			s.MaxHeight(s.Percent(100)),
			s.MinHeight(0),
			s.Radius(theme.RadiusLG),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Background(s.Palette.Surface)).Children(func() {
						ui.Text(locales.ProviderPreviewModelsHint()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
					})
					for i := 0; i < limit; i++ {
						m := prov.Models[i]
						ui.Divider()
						title := m.Name
						if title == "" {
							title = m.ID
						}
						ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
							theme.ModelLogo(prov.ID, m.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
								kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
								viewModelMetaChips(ts, m, title)
							})
						})
					}
				})
			})
		})
	})
}

func viewModelMetaChips(ts *theme.ThemeState, model gateway.ProviderModelItem, title string) {
	cw := formatModelContext(model.ContextWindow)
	hasImg := slices.Contains(model.Input, "image")
	if cw == "" && !model.Reasoning && !hasImg {
		if title != model.ID {
			kit.CutTip(ui.Text(model.ID).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
		}
		return
	}
	ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
		capIcon := func(icon, label string) {
			ui.Box().Label(label).Tooltip(label).Style(
				s.Width(20), s.Height(18), s.Radius(theme.RadiusXS), s.Justify(s.Center), s.Align(s.Center), s.NoShrink(true), s.Background(s.Palette.SurfaceHover),
			).Children(func() {
				theme.StaticIcon(icon, theme.IconMD, s.Palette.TextMuted)
			})
		}
		if model.Reasoning {
			capIcon("brain", locales.ProviderCapReasoning())
		}
		if hasImg {
			capIcon("eye", locales.ProviderCapImage())
		}
		if cw != "" {
			ui.Text(cw).Style(
				s.Font(ts.MonoFont),
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.TextMuted),
				s.Background(s.Palette.SurfaceHover),
				s.Padding(theme.SpaceHalf, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.NoShrink(true),
			)
		}
	})
}

func viewProviderModelRow(ts *theme.ThemeState, st *State, hub *session.Hub, prov gateway.ProviderItem, model gateway.ProviderModelItem) {
	pui := st.UI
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
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(func() float32 { return ts.FontPx(modelRowHeight) }), s.Padding(theme.Space2, theme.Space3, theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			toggle := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center), s.Cursor(s.CursorPointer)).OnClick(toggleExpand)
			toggle.Children(func() {
				theme.ModelLogo(prov.ID, model.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(titleCol), s.SingleLine(true)))
						if isDefault {
							ui.Text(locales.ProviderDefault()).Style(
								theme.Text(theme.TextXS),
								s.FontWeight(600),
								s.TextColor(s.Palette.Accent),
								s.Background(theme.SelectedBg),
								s.Padding(theme.SpaceHalf, theme.Space2),
								s.Radius(theme.RadiusFull),
								s.NoShrink(true),
							)
						}
						if customized {
							ui.Text(locales.ProviderParamsCustomized()).Style(
								theme.Text(theme.TextXS),
								s.FontWeight(500),
								s.TextColor(theme.Cyan),
								s.Background(theme.CyanSubtle),
								s.Padding(theme.SpaceHalf, theme.Space2),
								s.Radius(theme.RadiusFull),
								s.NoShrink(true),
							)
						}
					})
					viewModelMetaChips(ts, model, title)
				})
			})
			if cost := formatModelCost(model.Cost); cost != "" {
				ui.Text(cost).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.Padding(0, theme.Space1, 0, 0))
			}
			favCol := s.Palette.TextMuted.Alpha(0.55)
			favLabel := locales.ModelFavorite()
			if isFav {
				favCol = s.Palette.Warning
				favLabel = locales.ModelUnfavorite()
			}
			favBtn := ui.ButtonBase().Key("pfav:"+prov.ID+":"+model.ID).Label(favLabel).Tooltip(favLabel).Style(
				s.Width(theme.ControlMD), s.Height(theme.ControlMD), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				hub.ToggleFavoriteModel(prov.ID, model.ID)
			})
			favBtn.Children(func() {
				theme.GlyphFor(favBtn, "star", theme.IconMD, favCol)
			})
			testBtn := ui.ButtonBase().Key("ptestm:"+prov.ID+":"+model.ID).Label(locales.ProviderTestModel()).Tooltip(locales.ProviderTestModel()).Disabled(!model.Enabled || testing).Style(
				s.Width(theme.ControlMD), s.Height(theme.ControlMD), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				testProviderConnection(st, hub, prov.ID, model.ID, title)
			})
			testBtn.Children(func() {
				col := s.Palette.TextMuted
				if testing {
					col = theme.Cyan
				}
				theme.GlyphFor(testBtn, "link", theme.IconLG, col)
			})
			en := ui.NewSignal(model.Enabled)
			ui.Switch(en, "").Key("men:" + prov.ID + ":" + model.ID).Label(locales.ProviderModelEnabled(title)).OnChange(func() {
				setModelEnabled(st, hub, prov.ID, model.ID, en.Peek())
			})
			chevBtn := ui.ButtonBase().Key("pexp:"+prov.ID+":"+model.ID).Label(locales.ProviderExpandModel()).Tooltip(locales.ProviderExpandModel()).Style(
				s.Width(theme.ControlSM), s.Height(theme.ControlSM), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true), s.Hover(s.Background(theme.HoverBg)),
			).OnClick(toggleExpand)
			chevBtn.Children(func() {
				shared.ExpandChevron(chevBtn, func() bool { return pui.ExpandedModelID.Get() == modelKey }, theme.IconMD)
			})
		})
		ui.Show(func() bool { return pui.ExpandedModelID.Get() == modelKey }, func() {
			ui.Column().Style(s.Width(s.Fill), shared.ExpandPanelMotion()).Children(func() {
				ui.Divider()
				viewModelParamsForm(ts, st, hub, prov, model)
			})
		})
	})
}

func viewModelParamsForm(ts *theme.ThemeState, st *State, hub *session.Hub, prov gateway.ProviderItem, model gateway.ProviderModelItem) {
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
	ui.Column().Key("mparams:"+prov.ID+":"+model.ID).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4, theme.Space3, theme.Space4),
		s.Gap(theme.Space3),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ThinkingLevel()).Style(theme.Text(theme.TextMD), s.FontWeight(500))
				if !model.Reasoning {
					ui.Text(locales.ProviderReasoningUnsupported()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				}
				ui.Spacer()
				ui.Text(locales.ProviderThinkingCurrent()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				ui.Text(d.ThinkingLevel.Get).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.Accent))
			})
			initIdx := max(0, slices.Index(thinkingLevels, d.ThinkingLevel.Peek()))
			selIdx := ui.NewSignal(initIdx)
			seg := ui.SegmentedBase(selIdx)
			seg.Group.Key("mparams-thinking:"+model.ID).Label(locales.ThinkingLevel()).Style(
				s.Width(s.Fill), s.Padding(theme.SpaceHalf), s.Gap(theme.SpaceHalf), s.Radius(theme.RadiusMD), s.Background(theme.SurfaceCard), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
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
					item := seg.Segment().Key("mth:"+lv).Label(lv).Disabled(disabled).Style(
						s.Grow(1), s.Height(theme.ControlMD), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(theme.HoverBg)),
						s.Background(func() s.Color {
							if isActive() {
								return theme.SelectedBg
							}
							return s.Transparent
						}),
						s.BorderWidth(func() float32 {
							if isActive() {
								return 1
							}
							return 0
						}),
						s.BorderColor(s.Palette.Accent.Alpha(0.4)),
					)
					item.Children(func() {
						ui.Text(lv).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.FontWeight(func() s.Weight {
							if isActive() {
								return s.Medium
							}
							return s.Regular
						}), s.TextColor(func() s.Color {
							if isActive() {
								return s.Palette.Accent
							}
							return s.Palette.TextMuted
						}))
					})
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
			tokenInput(ts, locales.ProviderMaxTokens(), d.MaxTokens, locales.ProviderMaxTokensPlaceholder(), "mp-mt:"+model.ID)
			tokenInput(ts, locales.ProviderContextWindow(), d.ContextWindow, locales.ProviderContextWindowPlaceholder(), "mp-cw:"+model.ID)
		})
		cp := ui.CollapsibleBase(d.AdvancedOpen)
		cp.Trigger.Key("mp-adv:"+model.ID).Label(locales.ProviderAdvancedParams()).Style(
			s.Gap(theme.Space2), s.Align(s.Center), s.Padding(theme.SpaceHalf, 0), s.Cursor(s.CursorPointer),
		).Children(func() {
			ui.Text(locales.ProviderAdvancedParams()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			shared.ExpandChevron(cp.Trigger, d.AdvancedOpen.Get, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
			ui.Dynamic(func() {
				pui.ParamsRev.Get()
				n := len(d.Sampling)
				if strings.TrimSpace(d.ReserveTokens.Get()) != "" {
					n++
				}
				if strings.TrimSpace(d.KeepRecent.Get()) != "" {
					n++
				}
				if n > 0 {
					ui.Text(strconv.Itoa(n)).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(s.Palette.Accent), s.Background(theme.SelectedBg), s.Padding(0, theme.Space2), s.Radius(theme.RadiusFull))
				}
			})
		})
		cp.Panel(func(panel ui.Element) {
			panel.Style(s.Width(s.Fill), s.Padding(theme.Space2, 0, 0, 0), shared.ExpandPanelMotion())
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(theme.Space3),
				s.Gap(theme.Space3),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
					tokenInput(ts, locales.ProviderCompactionReserve(), d.ReserveTokens, locales.ProviderCompactionDefault(reserveDef), "mp-res:"+model.ID)
					tokenInput(ts, locales.ProviderCompactionKeepRecent(), d.KeepRecent, locales.ProviderCompactionDefault(keepDef), "mp-keep:"+model.ID)
				})
				ui.Divider()
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(locales.ProviderSamplingParams()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
					ui.Spacer()
					addBtn := ui.ButtonBase().Key("mp-addp:"+model.ID).Label(locales.ProviderAddParam()).Style(
						s.Height(theme.ControlMD), s.Padding(0, theme.Space2), s.Radius(theme.RadiusSM), s.Gap(theme.Space1), s.Align(s.Center), s.Cursor(s.CursorPointer),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(theme.HoverBg)),
					).OnClick(func() {
						d.Sampling = append(d.Sampling, &KVRow{Key: ui.NewSignal(""), Value: ui.NewSignal("")})
						d.AdvancedOpen.Set(true)
						pui.bumpParams()
					})
					addBtn.Children(func() {
						theme.StaticIcon("plus", theme.IconMD, s.Palette.Accent).Style(theme.TextIcon(theme.TextSM))
						ui.Text(locales.ProviderAddParam()).Style(theme.Text(theme.TextSM))
					})
				})
				ui.Dynamic(func() {
					pui.ParamsRev.Get()
					if len(d.Sampling) == 0 {
						kit.EmptyState(kit.EmptyStateSpec{
							Size:  kit.EmptyRow,
							Kind:  kit.EmptyFirstUse,
							Title: locales.ProviderSamplingEmpty(),
							Primary: &kit.EmptyAction{
								Label: locales.ProviderAddParam(),
								OnClick: func() {
									d.Sampling = append(d.Sampling, &KVRow{Key: ui.NewSignal(""), Value: ui.NewSignal("")})
									d.AdvancedOpen.Set(true)
									pui.bumpParams()
								},
							},
						})
						return
					}
					for i, kv := range d.Sampling {
						idx, rowKV := i, kv
						ui.Row().Key(fmt.Sprintf("mp-kv:%s:%d", model.ID, idx)).Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
							ui.TextInput(rowKV.Key).Placeholder(locales.ProviderParamKey()).Style(s.Grow(1), s.MinWidth(0), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
							ui.TextInput(rowKV.Value).Placeholder(locales.ProviderParamValue()).Style(s.Width(140), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
							rm := ui.ButtonBase().Label(locales.ProviderRemoveParam()).Tooltip(locales.ProviderRemoveParam()).Style(
								s.Width(theme.ControlMD), s.Height(theme.ControlMD), s.Radius(theme.RadiusSM), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.DangerSolid)),
							).OnClick(func() {
								d.Sampling = slices.Delete(d.Sampling, idx, idx+1)
								pui.bumpParams()
							})
							rm.Children(func() { theme.DangerGlyphFor(rm, "trash", theme.IconMD) })
						})
					}
				})
			})
		})
		ui.Dynamic(func() {
			pui.ParamsRev.Get()
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Padding(theme.Space3, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.BorderSubtle)).Children(func() {
				kit.CutTip(ui.Text(model.ID).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0)))
				kit.SecondaryButton(locales.ProviderParamsReset()).Key("mp-reset:" + model.ID).Disabled(d.Saving).OnClick(func() {
					resetModelParams(st, hub, prov.ID, model.ID)
				})
				kit.PrimaryButton(locales.CommonSave()).Key("mp-save:" + model.ID).Disabled(d.Saving).OnClick(func() {
					saveModelParams(st, hub, model.Reasoning)
				})
			})
		})
	})
}
