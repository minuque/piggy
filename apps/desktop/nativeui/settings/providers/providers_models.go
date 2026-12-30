package providers

import (
	"slices"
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
			ui.Text(locales.ProviderModelList()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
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
				kit.SmallSearchField(pui.ModelSearch, locales.ProviderSearchModels(), "pmodel-search:"+prov.ID).Style(s.Width(180))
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
						ui.Divider()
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
			ui.Text(locales.ProviderPreviewModels()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted))
			ui.Text(locales.ProviderModelsTotal(len(prov.Models))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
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
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(s.Percent(100))).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					for i := 0; i < limit; i++ {
						m := prov.Models[i]
						if i > 0 {
							ui.Divider()
						}
						title := m.Name
						if title == "" {
							title = m.ID
						}
						ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
							theme.ModelLogo(prov.ID, m.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
								kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextMD), s.SingleLine(true)))
								viewModelMeta(ts, m, title)
							})
						})
					}
				})
			})
		})
	})
}

func viewModelMeta(ts *theme.ThemeState, model gateway.ProviderModelItem, title string) {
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
			capIcon("brain", locales.ProviderReasoning())
		}
		if hasImg {
			capIcon("eye", locales.ProviderImageInput())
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
	openParams := func() {
		pui.ParamsDraft = newModelParamsDraft(prov.ID, model)
		pui.ParamsModelID.Set(model.ID)
	}
	ui.Column().Key("pm:" + prov.ID + ":" + model.ID).Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(func() float32 { return ts.FontPx(modelRowHeight) }), s.Padding(theme.Space2, theme.Space3, theme.Space2, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			toggle := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Center), s.Cursor(s.CursorPointer)).OnClick(openParams)
			toggle.Children(func() {
				theme.ModelLogo(prov.ID, model.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(titleCol), s.SingleLine(true)))
						if isDefault {
							kit.Tag(locales.ProviderDefault(), theme.AccentInk, theme.SelectedBg)
						}
						if customized {
							kit.Tag(locales.ProviderParamsCustomized(), s.Palette.TextMuted, s.Palette.SurfaceHover)
						}
					})
					viewModelMeta(ts, model, title)
				})
			})
			if cost := formatModelCost(model.Cost); cost != "" {
				ui.Text(cost).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.Padding(0, theme.Space1, 0, 0))
			}
			favCol := theme.TextDim
			favLabel := locales.ModelFavorite()
			if isFav {
				favCol = s.Palette.Warning
				favLabel = locales.ModelUnfavorite()
			}
			favBtn := kit.SquareButton(favLabel, theme.ControlMD).Key("pfav:" + prov.ID + ":" + model.ID).OnClick(func() {
				hub.ToggleFavoriteModel(prov.ID, model.ID)
			})
			favBtn.Children(func() {
				theme.GlyphFor(favBtn, "star", theme.IconLG, favCol)
			})
			testBtn := kit.SquareButton(locales.ProviderTestModel(), theme.ControlMD).Key("ptestm:" + prov.ID + ":" + model.ID).Disabled(testing).OnClick(func() {
				testProviderConnection(st, hub, prov.ID, model.ID, title)
			})
			testBtn.Children(func() {
				if testing {
					kit.Spinner(theme.IconMD, theme.Cyan)
					return
				}
				theme.MutedGlyphFor(testBtn, "zap", theme.IconLG)
			})
			en := ui.NewSignal(model.Enabled)
			ui.Switch(en, "").Key("men:" + prov.ID + ":" + model.ID).Label(locales.ProviderModelEnabled(title)).OnChange(func() {
				setModelEnabled(st, hub, prov.ID, model.ID, en.Peek())
			})
			chevBtn := kit.SquareButton(locales.ProviderExpandModel(), theme.ControlSM).Key("pexp:" + prov.ID + ":" + model.ID).OnClick(openParams)
			chevBtn.Children(func() { theme.StaticIcon("chevron-right", theme.IconMD, s.Palette.TextMuted) })
		})
	})
}
