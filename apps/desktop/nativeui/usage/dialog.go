package usage

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type bodyViewKey struct {
	mode   string
	stamp  string
	errMsg string
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, onSelectSession func(string)) {
	ui.Watch(st.Open.Get, func(open, _ bool) {
		if open {
			st.Load(hub)
		}
	})
	ui.Watch(func() string {
		if !st.Open.Get() {
			return ""
		}
		return st.Range.Get() + "|" + st.Project.Get() + "|" + st.Provider.Get() + "|" + st.CostMode.Get()
	}, func(next, prev string) {
		if next != "" && prev != "" && next != prev && st.Open.Peek() {
			st.Load(hub)
		}
	})

	ui.Dialog(st.Open, func(panel ui.Element) {
		panel.Key("usage-dialog").Style(
			s.Width(1080),
			s.Height(760),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(90)),
			s.Padding(0),
			s.Gap(0),
			theme.DialogSurface(),
			s.Background(theme.SidebarBg),
		).Label(locales.UsageTitle())

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			viewTopBar(ts, st, hub)
			ui.Divider()
			ui.DynamicOn(func() bodyViewKey {
				data := st.Data.Get()
				loading := st.Loading.Get()
				errMsg := st.Error.Get()
				switch {
				case loading && data == nil:
					return bodyViewKey{mode: "loading"}
				case errMsg != "" && data == nil:
					return bodyViewKey{mode: "error", errMsg: errMsg}
				case data == nil || data.Totals.Requests == 0:
					mode := "empty"
					if st.HasActiveFilter() {
						mode = "empty-filtered"
					}
					return bodyViewKey{mode: mode}
				default:
					return bodyViewKey{mode: "ready", stamp: data.Stamp + "|" + data.Range + "|" + data.CostMode}
				}
			}, func(k bodyViewKey) {
				switch k.mode {
				case "loading":
					ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						kit.Skeleton(kit.SkeletonSettings)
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
					if data := st.Data.Peek(); data != nil {
						viewBody(ts, st, data, onSelectSession)
					}
				}
			})
		})
	})
}

func viewTopBar(ts *theme.ThemeState, st *State, hub *session.Hub) {
	rangeSel := ui.NewSignal(rangeIndex(st.Range.Peek()))
	ui.Watch(rangeSel.Get, func(idx, prev int) {
		if idx == prev || idx < 0 || idx >= len(rangeKeys) {
			return
		}
		st.Range.Set(rangeKeys[idx])
	})

	findOptionLabel := func(val, all string, opts []gateway.UsageFilterOption) string {
		if val == "" {
			return all
		}
		for _, o := range opts {
			if o.Value == val {
				return o.Label
			}
		}
		return all
	}
	var initProjects, initProviders []gateway.UsageFilterOption
	if d := st.Data.Peek(); d != nil {
		initProjects = d.Projects
		initProviders = d.Providers
	}
	projectLabelSig := ui.NewSignal(findOptionLabel(st.Project.Peek(), locales.UsageFilterAllProjects(), initProjects))
	providerLabelSig := ui.NewSignal(findOptionLabel(st.Provider.Peek(), locales.UsageFilterAllProviders(), initProviders))
	costLabelSig := ui.NewSignal(costModeLabel(st.CostMode.Peek()))

	optionLabels := func(all string, opts []gateway.UsageFilterOption) []string {
		out := make([]string, 0, len(opts)+1)
		out = append(out, all)
		for _, o := range opts {
			out = append(out, o.Label)
		}
		return out
	}
	findOptionValue := func(label string, opts []gateway.UsageFilterOption) string {
		for _, o := range opts {
			if o.Label == label {
				return o.Value
			}
		}
		return ""
	}
	projectOpts := func() []string {
		if d := st.Data.Get(); d != nil {
			return optionLabels(locales.UsageFilterAllProjects(), d.Projects)
		}
		return []string{locales.UsageFilterAllProjects()}
	}
	providerOpts := func() []string {
		if d := st.Data.Get(); d != nil {
			return optionLabels(locales.UsageFilterAllProviders(), d.Providers)
		}
		return []string{locales.UsageFilterAllProviders()}
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			theme.StaticIcon("bar-chart-2", 18, s.Palette.Accent)
			ui.Text(locales.UsageTitle()).Style(theme.Text(theme.TextXL), s.FontWeight(600), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(theme.Space2))
		rangeLabels := make([]string, len(rangeKeys))
		for i, k := range rangeKeys {
			rangeLabels[i] = rangeLabel(k)
		}
		viewMiniSegmented(rangeSel, "usage-range", rangeLabels)
		ui.Spacer()
		ui.Select(projectLabelSig, projectOpts).Key("usage-project-filter").Style(s.Width(148)).OnChange(func() {
			var opts []gateway.UsageFilterOption
			if d := st.Data.Peek(); d != nil {
				opts = d.Projects
			}
			st.Project.Set(findOptionValue(projectLabelSig.Peek(), opts))
		})
		ui.Select(providerLabelSig, providerOpts).Key("usage-provider-filter").Style(s.Width(136)).OnChange(func() {
			var opts []gateway.UsageFilterOption
			if d := st.Data.Peek(); d != nil {
				opts = d.Providers
			}
			st.Provider.Set(findOptionValue(providerLabelSig.Peek(), opts))
		})
		ui.Select(costLabelSig, costModeOptions()).Key("usage-cost-mode").Style(s.Width(148)).OnChange(func() {
			st.CostMode.Set(costModeByLabel(costLabelSig.Peek()))
		})
		refreshBtn := theme.IconButton("rotate-cw", locales.CommonRefresh()).Key("usage-refresh").OnClick(func() {
			st.Load(hub)
		})
		theme.ShortcutTooltip(ts, refreshBtn, locales.CommonRefresh, nil)
		theme.CloseButton(locales.CommonClose()).Key("usage-close").OnClick(st.CloseDialog)
	})
}

func viewBody(ts *theme.ThemeState, st *State, data *gateway.UsageSummaryResponse, onSelectSession func(string)) {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(theme.Space4, theme.Space5, theme.Space6, theme.Space5),
			s.Gap(theme.Space4),
		).Children(func() {
			viewKpiRow(data)
			if len(data.UnpricedModels) > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					theme.StaticIcon("circle-alert", 14, s.Palette.Warning)
					ui.Text(locales.UsageUnpricedNotice(strings.Join(data.UnpricedModels, ", "))).
						Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Warning), s.MaxLines(1))
				})
			}
			viewChartsSection(ts, st, data)
			viewBreakdownSection(st, data, onSelectSession)
		})
	})
}

func viewKpiRow(data *gateway.UsageSummaryResponse) {
	t := data.Totals
	primary, secondary := displayCost(data.CostMode, t.BilledMicroUsd, t.EquivMicroUsd)

	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Stretch)).Children(func() {
		viewKpiCard(locales.UsageKpiCost(), formatMicroUSD(primary), func() {
			if secondary > 0 {
				viewBadge(locales.UsageKpiCostEquiv(formatMicroUSD(secondary)), theme.Cyan, theme.CyanSubtle)
			}
			if t.UnpricedRequests > 0 {
				viewBadge(locales.UsageKpiUnpriced(formatCount(t.UnpricedRequests)), s.Palette.Warning, theme.WarningSubtle)
			}
		})

		viewKpiCard(locales.UsageKpiTokens(), formatTokens(t.TotalTokens), func() {
			ui.Text(locales.UsageKpiTokensBreakdown(formatTokens(t.InputTokens), formatTokens(t.OutputTokens))).
				Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
			if t.ReasoningTokens > 0 {
				ui.Text(locales.UsageKpiReasoning(formatTokens(t.ReasoningTokens))).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
			}
		})

		hitRate := formatCacheHit(t.CacheKnownReadTokens, t.CacheKnownPromptTokens)
		viewKpiCard(locales.UsageKpiCacheRead(), formatTokens(t.CacheReadTokens), func() {
			ui.Text(locales.UsageKpiCacheHit(hitRate)).
				Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
		})

		viewKpiCard(locales.UsageKpiRequests(), formatCount(t.Requests), func() {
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
}

func viewKpiCard(label, value string, sub func()) {
	ui.Column().Style(
		s.Grow(1),
		s.Basis(0),
		s.MinWidth(0),
		s.Padding(theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
		kit.NumberText(kit.NumberPushed, func() string { return value }).
			Style(theme.Text(theme.TextDisplay), s.FontWeight(600), s.MaxLines(1))
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(sub)
	})
}
