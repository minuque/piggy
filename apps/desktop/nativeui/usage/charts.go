package usage

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewChartsSection(ts *theme.ThemeState, st *State, data *gateway.UsageSummaryResponse) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Gap(theme.Space4),
		s.Align(s.Stretch),
	).Children(func() {
		viewTrendCard(ts, st, data)
		viewHeatmapCard(ts, st, data)
	})
}

func viewTrendCard(ts *theme.ThemeState, st *State, data *gateway.UsageSummaryResponse) {
	ui.Column().Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space3)).Children(func() {
			ui.Text(locales.UsageTrendTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(600))
			ui.Spacer()
			ui.Dynamic(func() {
				if st.ChartMetric.Get() == 0 {
					viewLegendDot(theme.ContextMessages, locales.UsageSeriesInput())
					viewLegendDot(theme.ContextPrompt, locales.UsageSeriesOutput())
					viewLegendDot(theme.ContextMcp, locales.UsageSeriesCacheRead())
					viewLegendDot(theme.ContextSkills, locales.UsageSeriesCacheWrite())
					return
				}
				viewLegendDot(s.Palette.Accent, locales.UsageSeriesBilled())
				if data.CostMode != "actual" {
					viewLegendDot(theme.Cyan, locales.UsageSeriesEquiv())
				}
			})
			viewMiniSegmented(st.ChartMetric, "usage-chart-metric", []string{
				locales.UsageMetricTokens(),
				locales.UsageMetricCost(),
			})
		})

		ui.DynamicOn(st.ChartMetric.Get, func(metric int) {
			viewTrendPlot(ts, st, data, metric)
		})

		ui.Row().Style(s.Width(s.Fill), s.MinHeight(18), s.Align(s.Center)).Children(func() {
			ui.Dynamic(func() {
				idx := st.SelectedBucket.Get()
				if idx < 0 || idx >= len(data.Series) {
					ui.Text(locales.UsageHoverHint()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
					return
				}
				b := data.Series[idx]
				costText := bucketCostLabel(data.CostMode, b.BilledMicroUsd, b.EquivMicroUsd)
				detail := locales.UsageBucketDetail(b.Label, formatCount(b.Requests), formatTokens(bucketTotalTokens(b)), costText)
				ui.Text(detail).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.FontWeight(500))
				if st.ChartMetric.Peek() == 0 {
					ui.Spacer()
					parts := fmt.Sprintf("%s %s · %s %s · %s %s · %s %s",
						locales.UsageSeriesInput(), formatTokens(b.InputTokens),
						locales.UsageSeriesOutput(), formatTokens(b.OutputTokens),
						locales.UsageSeriesCacheRead(), formatTokens(b.CacheReadTokens),
						locales.UsageSeriesCacheWrite(), formatTokens(b.CacheWriteTokens),
					)
					ui.Text(parts).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
				}
			})
		})
	})
}

func viewTrendPlot(ts *theme.ThemeState, st *State, data *gateway.UsageSummaryResponse, metric int) {
	buckets := data.Series
	if len(buckets) == 0 {
		ui.Box().Style(s.Width(s.Fill), s.Height(188), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			ui.Text(locales.UsageNoData()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		})
		return
	}
	labels := make([]string, len(buckets))
	xs := make([]float32, len(buckets))
	for i, b := range buckets {
		labels[i] = b.Label
	}
	xScale := chart.NewBand(labels...).Padding(0.24, 0.08)
	for i := range buckets {
		xs[i] = xScale.At(i)
	}

	var seriesVals [][]float64
	var colors []s.Color
	var formatY func(float64) string
	if metric == 0 {
		in := make([]float64, len(buckets))
		out := make([]float64, len(buckets))
		cr := make([]float64, len(buckets))
		cw := make([]float64, len(buckets))
		for i, b := range buckets {
			in[i] = float64(b.InputTokens)
			out[i] = float64(b.OutputTokens)
			cr[i] = float64(b.CacheReadTokens)
			cw[i] = float64(b.CacheWriteTokens)
		}
		seriesVals = [][]float64{in, out, cr, cw}
		colors = []s.Color{theme.ContextMessages, theme.ContextPrompt, theme.ContextMcp, theme.ContextSkills}
		formatY = func(v float64) string { return formatTokens(int64(v)) }
	} else {
		billed := make([]float64, len(buckets))
		equiv := make([]float64, len(buckets))
		for i, b := range buckets {
			billed[i] = float64(b.BilledMicroUsd)
			if data.CostMode != "actual" {
				equiv[i] = float64(b.EquivMicroUsd)
			}
		}
		if data.CostMode == "actual" {
			seriesVals = [][]float64{billed}
			colors = []s.Color{s.Palette.Accent}
		} else {
			seriesVals = [][]float64{billed, equiv}
			colors = []s.Color{s.Palette.Accent, theme.Cyan}
		}
		formatY = func(v float64) string { return formatMicroUSD(int64(v)) }
	}

	stacked := chart.Stack(seriesVals, chart.StackStandard)
	maxHi := 0.0
	for _, layer := range stacked {
		for _, seg := range layer {
			if seg.Hi > maxHi {
				maxHi = seg.Hi
			}
		}
	}
	if maxHi <= 0 {
		maxHi = 1
	}
	yScale := chart.NewLinear(0, maxHi).Nice(4)
	yScale.Format = formatY
	yTicks := yScale.Ticks(4)

	xTicks := thinnedTicks(xScale.Ticks(), 7)
	tickSize := func() float32 { return ts.FontPx(theme.TextXS) }

	chart.Plot(chart.Axes{
		Left:   yTicks,
		Bottom: xTicks,
		Gap:    theme.Space2,
		Label: func(_ chart.Side, t chart.Tick) {
			ui.Text(t.Label).Style(s.FontSize(tickSize), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
		},
	}, func(area ui.Element) {
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			gridCol := p.Theme().Resolve(theme.BorderSubtle)
			for _, tick := range yTicks {
				py := chart.Y(r, tick.At)
				p.Line(r.X, py, r.X+r.W, py, 1, gridCol)
			}
		})
		ui.Dynamic(func() {
			if i := st.SelectedBucket.Get(); i >= 0 && i < len(buckets) {
				chart.Rect(xScale.Band(i), chart.Span{Lo: 0, Hi: 1}).Style(
					s.Background(theme.HoverBg.Alpha(0.7)),
					s.Radius(theme.Radius2XS),
				)
			}
		})
		for k, layer := range stacked {
			col := colors[k]
			for i, seg := range layer {
				if seg.Hi <= seg.Lo {
					continue
				}
				idx := i
				chart.Rect(xScale.Band(i), yScale.Span(seg.Lo, seg.Hi)).Style(
					s.Background(col),
					s.Radius(theme.Radius2XS),
					s.Opacity(func() float32 {
						sel := st.SelectedBucket.Get()
						if sel >= 0 && sel != idx {
							return 0.42
						}
						return 1
					}),
				)
			}
		}
		chart.Select(area, chart.Selection{
			Index: st.SelectedBucket,
			Xs:    func() []float32 { return xs },
			Label: locales.UsageTrendTitle(),
			Describe: func(i int) string {
				if i < 0 || i >= len(buckets) {
					return ""
				}
				b := buckets[i]
				return locales.UsageBucketDetail(b.Label, formatCount(b.Requests), formatTokens(bucketTotalTokens(b)), bucketCostLabel(data.CostMode, b.BilledMicroUsd, b.EquivMicroUsd))
			},
		})
	}).Style(s.Width(s.Fill), s.Height(188))
}

func thinnedTicks(ticks []chart.Tick, maxCount int) []chart.Tick {
	if len(ticks) <= maxCount || maxCount <= 1 {
		return ticks
	}
	step := (len(ticks) + maxCount - 1) / maxCount
	out := make([]chart.Tick, 0, maxCount+1)
	for i := 0; i < len(ticks); i += step {
		out = append(out, ticks[i])
	}
	last := ticks[len(ticks)-1]
	if len(out) == 0 || out[len(out)-1].At != last.At {
		out = append(out, last)
	}
	return out
}

func viewHeatmapCard(ts *theme.ThemeState, st *State, data *gateway.UsageSummaryResponse) {
	const weeks = 12
	cells := padHeatmap(data.Heatmap, weeks)
	xScale := chart.NewLinear(0, weeks)
	yScale := chart.NewLinear(0, 7)

	ui.Column().Style(
		s.Width(248),
		s.NoShrink(true),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			ui.Text(locales.UsageHeatmapTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(600), s.Grow(1), s.MinWidth(0), s.MaxLines(1))
			if data.Totals.StreakDays > 0 {
				viewBadge(locales.UsageHeatmapStreak(formatCount(data.Totals.StreakDays)), s.Palette.Accent, s.Palette.Accent.Alpha(0.12))
			}
		})

		chart.Plot(chart.Axes{}, func(area ui.Element) {
			for i, day := range cells {
				idx := i
				d := day
				col := i / 7
				row := i % 7
				xs := xScale.Span(float64(col)+0.1, float64(col)+0.9)
				ys := yScale.Span(float64(6-row)+0.1, float64(6-row)+0.9)
				rect := chart.Rect(xs, ys).Style(
					s.Background(heatLevelColor(d.Level)),
					s.Radius(theme.Radius2XS),
				).OnHover(func(in bool) {
					if in && d.Date != "" {
						st.HoveredHeat.Set(idx)
					} else if !in && st.HoveredHeat.Peek() == idx {
						st.HoveredHeat.Set(-1)
					}
				})
				if d.Date != "" {
					cost := bucketCostLabel(data.CostMode, d.BilledMicroUsd, d.EquivMicroUsd)
					tip := locales.UsageHeatmapDayTip(d.Date, formatTokens(d.Tokens), formatCount(d.Requests), cost)
					rect.Label(tip).Tooltip(tip)
				}
			}
		}).Style(s.Width(s.Fill), s.Height(138))

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space1)).Children(func() {
			kit.NumberText(kit.NumberPushed, func() string {
				return locales.UsageHeatmapActiveDays(formatCount(data.Totals.ActiveDays))
			}).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1))
			ui.Text(locales.UsageHeatmapLess()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			for lv := 0; lv <= 4; lv++ {
				ui.Box().Style(s.Width(10), s.Height(10), s.Radius(theme.Radius2XS), s.Background(heatLevelColor(lv)))
			}
			ui.Text(locales.UsageHeatmapMore()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
		})

		ui.Box().Style(s.Width(s.Fill), s.MinHeight(18)).Children(func() {
			ui.Dynamic(func() {
				idx := st.HoveredHeat.Get()
				if idx < 0 || idx >= len(cells) || cells[idx].Date == "" {
					return
				}
				d := cells[idx]
				cost := bucketCostLabel(data.CostMode, d.BilledMicroUsd, d.EquivMicroUsd)
				ui.Text(locales.UsageHeatmapDayTip(d.Date, formatTokens(d.Tokens), formatCount(d.Requests), cost)).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
			})
		})
	})
}

func viewLegendDot(col s.Color, label string) {
	ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(theme.Radius2XS), s.Background(col), s.NoShrink(true))
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	})
}

func viewBadge(text string, fg, bg s.Color) {
	ui.Box().Style(
		s.NoShrink(true),
		s.Padding(theme.SpaceHalf, theme.Space2),
		s.Radius(theme.RadiusXS),
		s.Background(bg),
	).Children(func() {
		ui.Text(text).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(fg), s.FontFeatures("tnum"), s.NoWrap(true))
	})
}

func viewMiniSegmented(selected *ui.Signal[int], key string, labels []string) {
	seg := ui.SegmentedBase(selected)
	seg.Group.Key(key).Style(
		s.NoShrink(true),
		s.Padding(theme.SpaceHalf),
		s.Gap(theme.SpaceHalf),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	)
	seg.Group.Children(func() {
		for i, label := range labels {
			idx, text := i, label
			active := func() bool { return selected.Get() == idx }
			item := seg.Segment().Label(text).Style(
				s.Padding(theme.SpaceHalf, theme.Space2),
				s.Radius(theme.RadiusSM),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				theme.RaisedHover(active),
				theme.RaisedLift(active),
				s.Background(func() s.Color {
					if active() {
						return theme.SidebarBg
					}
					return s.Transparent
				}),
			)
			item.Children(func() {
				ui.Text(text).Style(
					theme.Text(theme.TextXS),
					s.FontWeight(func() s.Weight {
						if active() {
							return s.Weight(600)
						}
						return s.Weight(400)
					}),
					s.TextColor(func() s.Color {
						if active() {
							return s.Palette.Text
						}
						return s.Palette.TextMuted
					}),
					s.NoWrap(true),
				)
			})
		}
	})
}
