package usage

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type bodyViewKey struct {
	mode   string
	errMsg string
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, onSelectSession func(string)) {
	st.watchView(hub)
	ui.Watch(st.Open.Get, func(open, _ bool) {
		if open {
			st.Load(hub)
			st.LoadQuotas(hub, false)
		}
	})
	ui.Watch(func() string {
		if !st.Open.Get() {
			return ""
		}
		return st.Range.Get() + "|" + st.Project.Get() + "|" + st.Provider.Get()
	}, func(next, prev string) {
		if next != "" && prev != "" && next != prev && st.Open.Peek() {
			st.Load(hub)
		}
	})

	kit.DialogBase(st.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(theme.Scrim), kit.DialogBackdropMotion())
		panel.Key("usage-dialog").Style(
			s.Padding(0),
			s.Gap(0),
			theme.PageDialogSurface(),
			kit.DialogPanelMotion(),
			s.Background(s.Palette.Background),
		).Label(locales.UsageTitle())

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			viewTopBar(ts, st, hub)
			ui.Divider()
			showSkeleton := kit.DelayedLoading(st.Loading.Get)
			ui.DynamicOn(func() bodyViewKey {
				data := st.Data.Get()
				errMsg := st.Error.Get()
				loading := st.Loading.Get()
				switch {
				case data != nil && data.Totals.Requests == 0:
					mode := "empty"
					if st.HasActiveFilter() {
						mode = "empty-filtered"
					}
					return bodyViewKey{mode: mode}
				case data != nil:
					return bodyViewKey{mode: "ready"}
				case loading:
					if showSkeleton.Get() {
						return bodyViewKey{mode: "loading"}
					}
					return bodyViewKey{mode: "pending"}
				case errMsg != "":
					return bodyViewKey{mode: "error", errMsg: errMsg}
				default:
					if showSkeleton.Get() {
						return bodyViewKey{mode: "loading"}
					}
					return bodyViewKey{mode: "pending"}
				}
			}, func(k bodyViewKey) {
				switch k.mode {
				case "pending":
					ui.Box().Style(s.Grow(1), s.Width(s.Fill))
				case "loading":
					ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						kit.Skeleton(kit.SkeletonUsage)
					})
				case "error":
					kit.EmptyState(kit.EmptyStateSpec{
						Key:    "usage-error",
						Size:   kit.EmptyPage,
						Kind:   kit.EmptyFailed,
						Icon:   "circle-alert",
						Title:  locales.UsageErrorTitle(),
						Detail: k.errMsg,
						Primary: &kit.EmptyAction{
							Label:   locales.UsageRetry(),
							Key:     "usage-retry",
							Retry:   true,
							Busy:    st.Loading.Get,
							OnClick: func() { st.Load(hub) },
						},
					})
				case "empty", "empty-filtered":
					kind := kit.EmptyFirstUse
					title := locales.UsageEmptyTitle()
					desc := locales.UsageEmptyDesc()
					if k.mode == "empty-filtered" {
						kind = kit.EmptyNoResults
						title = locales.UsageNoData()
						desc = ""
					}
					kit.EmptyState(kit.EmptyStateSpec{
						Key:         "usage-empty",
						Size:        kit.EmptyPage,
						Kind:        kind,
						Icon:        "database",
						Title:       title,
						Description: desc,
					})
				default:
					if st.Data.Peek() != nil {
						ui.Column().Style(
							s.Grow(1),
							s.Width(s.Fill),
							s.MinHeight(0),
							ui.Animate(kit.FadeTx),
							s.Opacity(func() float32 {
								if st.Loading.Get() {
									return 0.55
								}
								return 1
							}),
						).Children(func() {
							viewBody(ts, st, hub, onSelectSession)
						})
					}
				}
			})
		})
	})

	viewPricingDialog(ts, st, hub)
}

func viewTopBar(ts *theme.ThemeState, st *State, hub *session.Hub) {
	rangeSel := ui.NewSignal(rangeIndex(st.Range.Peek()))
	ui.Watch(rangeSel.Get, func(idx, prev int) {
		if idx == prev || idx < 0 || idx >= len(rangeKeys) {
			return
		}
		st.Range.Set(rangeKeys[idx])
	})
	ui.Watch(st.Range.Get, func(key, _ string) {
		if want := rangeIndex(key); rangeSel.Peek() != want {
			rangeSel.Set(want)
		}
	})

	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space3),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			theme.StaticIcon("bar-chart-2", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextXL))
			ui.Text(locales.UsageTitle()).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.NoWrap(true))
		})
		rangeLabels := make([]string, len(rangeKeys))
		for i, k := range rangeKeys {
			rangeLabels[i] = rangeLabel(k)
		}
		viewSegmented(rangeSel, "usage-range", rangeLabels, theme.ControlLG, theme.TextMD)
		ui.Spacer()
		viewProjectFilter(ts, st, hub)
		viewProviderFilter(ts, st)
		initCur := 0
		if normalizeCurrency(st.Currency.Peek()) == "CNY" {
			initCur = 1
		}
		curSel := ui.NewSignal(initCur)
		ui.Watch(curSel.Get, func(idx, prev int) {
			if idx == prev {
				return
			}
			cur := "USD"
			if idx == 1 {
				cur = "CNY"
			}
			st.SetCurrency(hub, cur)
		})
		ui.Watch(st.Currency.Get, func(cur, _ string) {
			want := 0
			if normalizeCurrency(cur) == "CNY" {
				want = 1
			}
			if curSel.Peek() != want {
				curSel.Set(want)
			}
		})
		viewSegmented(curSel, "usage-currency", []string{
			locales.UsageCurrencyUsd(),
			locales.UsageCurrencyCny(),
		}, theme.ControlLG, theme.TextSM)
		pricingBtn := ui.Button("").Key("usage-pricing-btn").Label(locales.UsagePricingTitle()).Tooltip(locales.UsagePricingTitle()).Style(
			s.Padding(theme.IconButtonPad),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
		).OnClick(func() {
			st.OpenPricingDialog("")
		})
		pricingBtn.Children(func() {
			theme.StaticIconFor(pricingBtn, "scale", theme.IconXL, s.Palette.TextMuted, s.Palette.Text)
		})
		theme.ShortcutTooltip(ts, pricingBtn, locales.UsagePricingTitle, nil)
		refreshBtn := ui.Button("").Key("usage-refresh").Label(locales.CommonRefresh()).Tooltip(locales.CommonRefresh()).Disabled(st.Loading.Get).Style(
			s.Padding(theme.IconButtonPad),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
		).OnClick(func() {
			st.Load(hub)
		})
		refreshBtn.Children(func() {
			kit.SpinningReload(theme.IconXL, s.Palette.TextMuted, st.Loading.Get)
		})
		theme.ShortcutTooltip(ts, refreshBtn, locales.CommonRefresh, nil)
		theme.CloseButton(locales.CommonClose()).Key("usage-close").OnClick(st.CloseDialog)
	})
}

func viewBody(ts *theme.ThemeState, st *State, hub *session.Hub, onSelectSession func(string)) {
	dataStamp := func() string {
		d := st.Data.Get()
		if d == nil {
			return ""
		}
		return d.Stamp + "|" + d.Range
	}
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(theme.Space5),
			s.Gap(theme.Space4),
		).Children(func() {
			viewQuotasSection(st, hub)
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
				viewKpiCards(st)
				ui.DynamicOn(dataStamp, func(stamp string) {
					if stamp == "" {
						return
					}
					data := st.Data.Peek()
					if data == nil {
						return
					}
					if len(data.UnpricedModels) > 0 {
						firstUnpriced := data.UnpricedModels[0]
						ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
							theme.StaticIcon("circle-alert", theme.IconMD, s.Palette.Warning).Style(theme.TextIcon(theme.TextXS))
							ui.Text(locales.UsageUnpricedNotice(strings.Join(data.UnpricedModels, ", "))).
								Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Warning), s.MaxLines(1), s.Grow(1), s.MinWidth(0))
							kit.SmallButton(kit.ButtonSecondary, locales.UsageOpenPricing()).
								Key("usage-open-pricing").
								OnClick(func() {
									st.OpenPricingDialog(firstUnpriced)
								})
						})
					}
					ui.Box().Style(
						s.Width(s.Fill),
						s.Columns(s.Repeat(4, s.Fr(1))),
						s.Gap(theme.Space3),
						s.Align(s.Stretch),
					).Children(func() {
						viewTrendCard(ts, st, data)
						viewHeatmapCard(st, data)
					})
				})
			})
			ui.DynamicOn(dataStamp, func(stamp string) {
				if stamp == "" {
					return
				}
				if data := st.Data.Peek(); data != nil {
					viewBreakdownSection(st, hub, data, onSelectSession)
				}
			})
		})
	})
}

func viewKpiCards(st *State) {
	ui.Box().Style(
		s.Width(s.Fill),
		s.Columns(s.Repeat(4, s.Fr(1))),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Overflow(s.Clip),
	).Children(func() {
		viewKpiCardReactive(true, locales.UsageKpiCost(), func() string {
			d := st.Data.Get()
			if d == nil {
				return ""
			}
			primary, _ := displayCost(d.CostMode, d.Totals.BilledMicroUsd, d.Totals.EquivMicroUsd)
			return formatMoney(primary, st.Currency.Get(), st.CnyRate.Get())
		}, func() {
			ui.Dynamic(func() {
				d := st.Data.Get()
				if d == nil {
					return
				}
				_, secondary := displayCost(d.CostMode, d.Totals.BilledMicroUsd, d.Totals.EquivMicroUsd)
				if secondary > 0 {
					kit.Tag(locales.UsageKpiCostEquiv(formatMoney(secondary, st.Currency.Get(), st.CnyRate.Get())), theme.Cyan, theme.CyanSubtle)
				}
				if d.Totals.UnpricedRequests > 0 {
					kit.Tag(locales.UsageKpiUnpriced(formatCount(d.Totals.UnpricedRequests)), s.Palette.Warning, theme.WarningSubtle)
				}
			})
		})

		viewKpiCardReactive(false, locales.UsageKpiTokens(), func() string {
			d := st.Data.Get()
			if d == nil {
				return ""
			}
			return formatTokens(d.Totals.TotalTokens)
		}, func() {
			ui.Dynamic(func() {
				d := st.Data.Get()
				if d == nil {
					return
				}
				t := d.Totals
				ui.Text(locales.UsageKpiTokensBreakdown(formatTokens(t.InputTokens), formatTokens(t.OutputTokens))).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
				if t.ReasoningTokens > 0 {
					ui.Text(locales.UsageKpiReasoning(formatTokens(t.ReasoningTokens))).
						Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
				}
			})
		})

		viewKpiCardReactive(false, locales.UsageKpiCacheRead(), func() string {
			d := st.Data.Get()
			if d == nil {
				return ""
			}
			return formatTokens(d.Totals.CacheReadTokens)
		}, func() {
			ui.Text(func() string {
				d := st.Data.Get()
				if d == nil {
					return ""
				}
				return locales.UsageKpiCacheHit(formatCacheHit(d.Totals.CacheKnownReadTokens, d.Totals.CacheKnownPromptTokens))
			}).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
		})

		viewKpiCardReactive(false, locales.UsageKpiRequests(), func() string {
			d := st.Data.Get()
			if d == nil {
				return ""
			}
			return formatCount(d.Totals.Requests)
		}, func() {
			ui.Dynamic(func() {
				d := st.Data.Get()
				if d == nil {
					return
				}
				t := d.Totals
				ui.Text(locales.UsageKpiSessions(formatCount(t.Sessions))).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
				if t.MedianTps != nil && *t.MedianTps > 0 {
					ui.Text(locales.UsageKpiMedianTps(formatCount(*t.MedianTps))).
						Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
				} else if t.ActiveSeconds > 0 {
					ui.Text(formatDuration(t.ActiveSeconds)).
						Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
				}
				if t.Failed > 0 {
					ui.Text(locales.UsageKpiFailures(formatCount(t.Failed))).
						Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Danger), s.FontFeatures("tnum"), s.MaxLines(1))
				} else if t.Canceled > 0 {
					ui.Text(locales.UsageKpiCanceled(formatCount(t.Canceled))).
						Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
				}
			})
		})
	})
}

func viewKpiCardReactive(first bool, label string, value func() string, sub func()) {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.Space4),
		s.Gap(theme.Space2),
	}
	if !first {
		attrs = append(attrs, s.BorderWidth(0, 0, 0, 1), s.BorderColor(theme.BorderSubtle))
	}
	ui.Column().Style(attrs...).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		kit.NumberText(kit.NumberPushed, value).
			Style(theme.DisplayText(), theme.OpticalTrim(), s.FontWeight(theme.WeightSemibold), s.MaxLines(1))
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(sub)
	})
}
