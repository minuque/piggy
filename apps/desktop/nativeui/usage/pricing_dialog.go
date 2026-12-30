package usage

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type pricingListItem struct {
	key       string
	unpriced  bool
	hasCustom bool
	isFree    bool
	override  gateway.UsageModelPriceOverride
}

func buildPricingItems(data *gateway.UsageSummaryResponse) []pricingListItem {
	if data == nil {
		return nil
	}
	byKey := make(map[string]pricingListItem)
	for _, k := range data.UnpricedModels {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		byKey[key] = pricingListItem{key: key, unpriced: true}
	}
	for k, ov := range data.PriceOverrides {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		item := byKey[key]
		item.key = key
		item.hasCustom = true
		item.isFree = ov.Free
		item.override = ov
		byKey[key] = item
	}
	items := make([]pricingListItem, 0, len(byKey))
	for _, item := range byKey {
		items = append(items, item)
	}
	slices.SortFunc(items, func(a, b pricingListItem) int {
		if a.unpriced != b.unpriced {
			if a.unpriced {
				return -1
			}
			return 1
		}
		return strings.Compare(a.key, b.key)
	})
	return items
}

func parseRateInput(raw string) (float64, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, true
	}
	v, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || v < 0 {
		return 0, false
	}
	return v, true
}

func viewPricingDialog(ts *theme.ThemeState, st *State, hub *session.Hub) {
	inputVal := ui.NewSignal("")
	outputVal := ui.NewSignal("")
	cacheReadVal := ui.NewSignal("")
	cacheWriteVal := ui.NewSignal("")
	freeVal := ui.NewSignal(false)

	loadForm := func(key string) {
		st.PricingError.Set("")
		data := st.Data.Peek()
		if data != nil {
			if ov, ok := data.PriceOverrides[key]; ok {
				inputVal.Set(formatPriceRate(ov.Input))
				outputVal.Set(formatPriceRate(ov.Output))
				cacheReadVal.Set(formatPriceRate(ov.CacheRead))
				cacheWriteVal.Set(formatPriceRate(ov.CacheWrite))
				freeVal.Set(ov.Free)
				return
			}
		}
		inputVal.Set("")
		outputVal.Set("")
		cacheReadVal.Set("")
		cacheWriteVal.Set("")
		freeVal.Set(false)
	}

	ui.Watch(func() string {
		if !st.PricingOpen.Get() {
			return ""
		}
		return st.SelectedPriceKey.Get()
	}, func(key, _ string) {
		if !st.PricingOpen.Peek() {
			return
		}
		items := buildPricingItems(st.Data.Peek())
		if key == "" && len(items) > 0 {
			st.SelectedPriceKey.Set(items[0].key)
			return
		}
		loadForm(key)
	})

	ui.Watch(func() string {
		if !st.PricingOpen.Get() {
			return ""
		}
		d := st.Data.Get()
		if d == nil {
			return ""
		}
		return d.Stamp + "|" + strconv.Itoa(len(d.PriceOverrides)) + "|" + strconv.Itoa(len(d.UnpricedModels))
	}, func(next, prev string) {
		if next == "" || next == prev || !st.PricingOpen.Peek() {
			return
		}
		items := buildPricingItems(st.Data.Peek())
		cur := st.SelectedPriceKey.Peek()
		if cur == "" && len(items) > 0 {
			st.SelectedPriceKey.Set(items[0].key)
			return
		}
		if cur != "" {
			loadForm(cur)
		}
	})

	kit.DialogBase(st.PricingOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(theme.Scrim), kit.DialogBackdropMotion())
		panel.Key("usage-pricing-dialog").Style(
			s.Width(760),
			s.Height(500),
			s.MaxWidth(s.Percent(92)),
			s.MaxHeight(s.Percent(86)),
			s.Padding(0),
			s.Gap(0),
			theme.DialogSurface(),
			kit.DialogPanelMotion(),
			s.Background(s.Palette.Background),
		).Label(locales.UsagePricingTitle())

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(theme.Space3, theme.Space4),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.NoShrink(true),
			).Children(func() {
				theme.StaticIcon("scale", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextXL))
				ui.Text(locales.UsagePricingTitle()).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.NoWrap(true))
				ui.Dynamic(func() {
					d := st.Data.Get()
					if d == nil {
						return
					}
					if tsStr := formatUpdatedTime(d.ModelsDevUpdatedAt); tsStr != "" {
						ui.Text(locales.UsagePricingUpdatedAt(tsStr)).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
					}
				})
				ui.Spacer()
				refreshLabel := func() string {
					if st.PricingBusy.Get() {
						return locales.UsagePricingRefreshing()
					}
					return locales.UsagePricingRefresh()
				}
				kit.GhostRetryButton(refreshLabel(), st.PricingBusy.Get, func() {
					st.RefreshPricingCatalog(hub, nil)
				}).Key("usage-pricing-refresh")
				theme.CloseButton(locales.CommonClose()).Key("usage-pricing-close").OnClick(func() {
					st.PricingOpen.Set(false)
				})
			})
			ui.Divider()

			ui.Dynamic(func() {
				items := buildPricingItems(st.Data.Get())
				if len(items) == 0 {
					kit.EmptyState(kit.EmptyStateSpec{
						Key:    "usage-pricing-empty",
						Size:   kit.EmptyPage,
						Kind:   kit.EmptyFirstUse,
						Figure: hairline.Plot,
						Title:  locales.UsagePricingEmpty(),
					})
					return
				}

				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
					ui.ScrollView().Style(
						s.Width(272),
						s.Height(s.Fill),
						s.NoShrink(true),
						s.BorderWidth(0, 1, 0, 0),
						s.BorderColor(theme.BorderSubtle),
					).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2), s.Gap(theme.Space1)).Children(func() {
							for _, it := range items {
								item := it
								active := func() bool { return st.SelectedPriceKey.Get() == item.key }
								prov, mod := splitModelKey(item.key)
								row := ui.ButtonBase().Key("usage-price-item:"+item.key).Label(item.key).Style(
									s.Width(s.Fill),
									s.Direction(s.Horizontal),
									s.Padding(theme.Space2, theme.Space3),
									s.Gap(theme.Space2),
									s.Radius(theme.RadiusMD),
									s.Align(s.Center),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(theme.HoverBg)),
									s.Background(func() s.Color {
										if active() {
											return theme.SelectedBg
										}
										return s.Transparent
									}),
								).OnClick(func() {
									st.SelectedPriceKey.Set(item.key)
								})
								row.Children(func() {
									theme.ModelLogo(prov, mod, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
									ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf), s.Align(s.Start)).Children(func() {
										ui.Text(mod).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Width(s.Fill))
										if prov != "" {
											ui.Text(prov).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Width(s.Fill))
										}
									})
									switch {
									case item.isFree:
										kit.Tag(locales.UsagePricingTagFree(), s.Palette.TextMuted, theme.RaisedTrack)
									case item.hasCustom:
										kit.Tag(locales.UsagePricingTagCustom(), theme.AccentInk, theme.AccentSubtle)
									case item.unpriced:
										kit.Tag(locales.UsagePricingTagUnpriced(), s.Palette.Warning, theme.WarningSubtle)
									}
								})
							}
						})
					})

					viewPricingForm(ts, st, hub, items, inputVal, outputVal, cacheReadVal, cacheWriteVal, freeVal)
				})
			})
		})
	})
}

func viewPricingForm(
	ts *theme.ThemeState,
	st *State,
	hub *session.Hub,
	items []pricingListItem,
	inputVal, outputVal, cacheReadVal, cacheWriteVal *ui.Signal[string],
	freeVal *ui.Signal[bool],
) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(theme.Space5), s.Gap(theme.Space4)).Children(func() {
		selKey := st.SelectedPriceKey.Get()
		var cur *pricingListItem
		for i := range items {
			if items[i].key == selKey {
				cur = &items[i]
				break
			}
		}
		if cur == nil && len(items) > 0 {
			cur = &items[0]
			selKey = cur.key
		}
		if cur == nil {
			return
		}
		prov, mod := splitModelKey(cur.key)
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.ModelLogo(prov, mod, theme.IconMD).Style(theme.TextIcon(theme.TextLG))
			ui.Text(cur.key).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold), s.SingleLine(true), s.MinWidth(0), s.Grow(1))
		})

		ui.Show(func() bool { return st.PricingError.Get() != "" }, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(theme.Space2, theme.Space3),
				s.Gap(theme.Space2),
				s.Radius(theme.RadiusMD),
				s.Background(theme.DangerSubtle),
				s.Align(s.Center),
			).Children(func() {
				theme.StaticIcon("circle-alert", theme.IconMD, s.Palette.Danger).Style(theme.TextIcon(theme.TextXS))
				ui.Text(st.PricingError.Get).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Danger), s.MaxLines(2))
			})
		})

		ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(theme.Space3)).Children(func() {
			viewPriceField(ts, locales.UsagePricingInput(), "usage-price-input", inputVal, freeVal.Get)
			viewPriceField(ts, locales.UsagePricingOutput(), "usage-price-output", outputVal, freeVal.Get)
			viewPriceField(ts, locales.UsagePricingCacheRead(), "usage-price-cache-read", cacheReadVal, freeVal.Get)
			viewPriceField(ts, locales.UsagePricingCacheWrite(), "usage-price-cache-write", cacheWriteVal, freeVal.Get)
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			ui.Text(locales.UsagePricingFree()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Text))
			ui.Spacer()
			ui.Switch(freeVal, "").Key("usage-price-free").Label(locales.UsagePricingFree())
		})

		ui.Spacer()
		ui.Divider()
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			hasCustom := cur.hasCustom
			targetKey := cur.key
			kit.SecondaryButton(locales.UsagePricingReset()).
				Key("usage-pricing-reset").
				Disabled(func() bool { return !hasCustom || st.PricingBusy.Get() }).
				OnClick(func() {
					st.SaveModelPrice(hub, targetKey, nil, nil)
				})
			ui.Spacer()
			kit.PrimaryButton(locales.UsagePricingSave()).
				Key("usage-pricing-save").
				Disabled(st.PricingBusy.Get).
				OnClick(func() {
					if freeVal.Peek() {
						st.SaveModelPrice(hub, targetKey, &gateway.UsageModelPriceOverride{Free: true}, nil)
						return
					}
					in, ok1 := parseRateInput(inputVal.Peek())
					out, ok2 := parseRateInput(outputVal.Peek())
					cr, ok3 := parseRateInput(cacheReadVal.Peek())
					cw, ok4 := parseRateInput(cacheWriteVal.Peek())
					if !ok1 || !ok2 || !ok3 || !ok4 {
						st.PricingError.Set(locales.UsagePricingInvalidNumber())
						return
					}
					st.SaveModelPrice(hub, targetKey, &gateway.UsageModelPriceOverride{
						Input:      in,
						Output:     out,
						CacheRead:  cr,
						CacheWrite: cw,
						Free:       false,
					}, nil)
				})
		})
	})
}

func viewPriceField(ts *theme.ThemeState, label, key string, sig *ui.Signal[string], disabled func() bool) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontWeight(theme.WeightMedium))
		kit.TextInput(sig).
			Key(key).
			Label(label).
			Placeholder("0").
			Disabled(disabled).
			Style(
				s.Width(s.Fill),
				s.Height(theme.ControlLG),
				s.Padding(0, theme.Space3),
				s.Radius(theme.RadiusMD),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.FontSize(func() float32 { return ts.FontPx(theme.TextMD) }),
				s.FontFeatures("tnum"),
			)
	})
}
