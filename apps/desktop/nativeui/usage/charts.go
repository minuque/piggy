package usage

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type trendSeries struct {
	label  string
	color  s.Color
	values []float64
}

type trendPlotKey struct {
	kind   int
	metric int
}

func viewChartsSection(ts *theme.ThemeState, st *State, data *gateway.UsageSummaryResponse) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Gap(theme.Space4),
		s.Align(s.Stretch),
	).Children(func() {
		viewTrendCard(ts, st, data)
		viewHeatmapCard(st, data)
	})
}

func buildTrendSeries(buckets []gateway.UsageBucket, metric int) ([]trendSeries, func(float64) string) {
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
		return []trendSeries{
			{label: locales.UsageSeriesInput(), color: theme.ContextMessages, values: in},
			{label: locales.UsageSeriesOutput(), color: theme.ContextPrompt, values: out},
			{label: locales.UsageSeriesCacheRead(), color: theme.ContextMcp, values: cr},
			{label: locales.UsageSeriesCacheWrite(), color: theme.ContextSkills, values: cw},
		}, func(v float64) string { return formatTokens(int64(v)) }
	}
	billed := make([]float64, len(buckets))
	equiv := make([]float64, len(buckets))
	hasEquiv := false
	for i, b := range buckets {
		billed[i] = float64(b.BilledMicroUsd)
		equiv[i] = float64(b.EquivMicroUsd)
		if b.EquivMicroUsd > 0 {
			hasEquiv = true
		}
	}
	list := []trendSeries{
		{label: locales.UsageSeriesBilled(), color: s.Palette.Accent, values: billed},
	}
	if hasEquiv {
		list = append(list, trendSeries{label: locales.UsageSeriesEquiv(), color: theme.Cyan, values: equiv})
	}
	return list, func(v float64) string { return formatMicroUSD(int64(v)) }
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
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			ui.Text(locales.UsageTrendTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(600))
			ui.Spacer()
			ui.DynamicOn(st.ChartMetric.Get, func(metric int) {
				series, _ := buildTrendSeries(data.Series, metric)
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					for _, item := range series {
						viewLegendDot(item.color, item.label)
					}
				})
			})
			viewIconSegmented(st.ChartKind, "usage-chart-kind", []segOption{
				{icon: "trending-up", label: locales.UsageChartLine()},
				{icon: "bar-chart-2", label: locales.UsageChartBar()},
			})
			viewSegmented(st.ChartMetric, "usage-chart-metric", []string{
				locales.UsageMetricTokens(),
				locales.UsageMetricCost(),
			}, theme.ControlMD, theme.TextSM)
		})

		ui.DynamicOn(func() trendPlotKey {
			return trendPlotKey{kind: st.ChartKind.Get(), metric: st.ChartMetric.Get()}
		}, func(k trendPlotKey) {
			viewTrendPlot(ts, st, data, k.kind, k.metric)
		})
	})
}

func viewTrendPlot(ts *theme.ThemeState, st *State, data *gateway.UsageSummaryResponse, kind, metric int) {
	buckets := data.Series
	if len(buckets) == 0 {
		ui.Box().Style(s.Width(s.Fill), s.Height(220), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			ui.Text(locales.UsageNoData()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		})
		return
	}

	series, formatY := buildTrendSeries(buckets, metric)
	labels := make([]string, len(buckets))
	for i, b := range buckets {
		labels[i] = b.Label
	}
	xScale := chart.NewBand(labels...).Padding(0.24, 0.08)
	xs := make([]float32, len(buckets))
	for i := range buckets {
		xs[i] = xScale.At(i)
	}

	rawVals := make([][]float64, len(series))
	for i, item := range series {
		rawVals[i] = item.values
	}

	var stacked [][]chart.Segment
	maxHi := 0.0
	if kind == 1 {
		stacked = chart.Stack(rawVals, chart.StackStandard)
		for _, layer := range stacked {
			for _, seg := range layer {
				if seg.Hi > maxHi {
					maxHi = seg.Hi
				}
			}
		}
	} else {
		for _, item := range series {
			for _, v := range item.values {
				if v > maxHi {
					maxHi = v
				}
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

	lineYs := make([][]float32, len(series))
	if kind == 0 {
		for k, item := range series {
			ys := make([]float32, len(buckets))
			for i, v := range item.values {
				ys[i] = yScale.At(v)
			}
			lineYs[k] = ys
		}
	}

	chart.Plot(chart.Axes{
		Left:   yTicks,
		Bottom: xTicks,
		Gap:    theme.Space2,
		Label: func(_ chart.Side, t chart.Tick) {
			ui.Text(t.Label).Style(s.FontSize(tickSize), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
		},
	}, func(area ui.Element) {
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			th := p.Theme()
			gridCol := th.Resolve(theme.BorderSubtle)
			for _, tick := range yTicks {
				py := chart.Y(r, tick.At)
				p.Line(r.X, py, r.X+r.W, py, 1, gridCol)
			}
			if kind == 0 && len(buckets) >= 2 {
				for k, item := range series {
					col := th.Resolve(item.color)
					areaPath := chart.Area(r, xs, nil, lineYs[k], chart.CurveMonotone)
					p.FillPathGradient(areaPath, ui.LinearGradient{
						Angle: 180,
						From:  col.Alpha(0.24),
						To:    col.Alpha(0.0),
					})
					linePath := chart.Line(r, xs, lineYs[k], chart.CurveMonotone)
					p.StrokePath(linePath, 2, col)
				}
			}
		})

		if kind == 1 {
			ui.DynamicOn(st.SelectedBucket.Get, func(sel int) {
				if sel >= 0 && sel < len(buckets) {
					chart.Rect(xScale.Band(sel), chart.Span{Lo: 0, Hi: 1}).Style(
						s.Background(theme.HoverBg.Alpha(0.7)),
						s.Radius(theme.Radius2XS),
					)
				}
			})
			for k, layer := range stacked {
				col := series[k].color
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
		} else if len(buckets) == 1 {
			for k, item := range series {
				if item.values[0] > 0 {
					chart.Point(xs[0], lineYs[k][0], 7, 7).Style(
						s.Background(item.color),
						s.Radius(theme.RadiusFull),
					)
				}
			}
		}

		ui.DynamicOn(st.SelectedBucket.Get, func(sel int) {
			if sel < 0 || sel >= len(buckets) {
				return
			}
			chart.RuleX(xs[sel], 1).Style(s.Background(s.Palette.TextMuted.Alpha(0.45))).PassThrough(true)
			if kind == 0 {
				for k, item := range series {
					chart.Point(xs[sel], lineYs[k][sel], 8, 8).Style(
						s.Background(item.color),
						s.BorderWidth(2),
						s.BorderColor(theme.SurfaceCard),
						s.Radius(theme.RadiusFull),
					).PassThrough(true)
				}
			}
			viewTrendTooltip(buckets[sel], series, sel, xs[sel], metric, data.CostMode)
		})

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
	}).Style(s.Width(s.Fill), s.Height(220))
}

func viewTrendTooltip(b gateway.UsageBucket, series []trendSeries, idx int, xFrac float32, metric int, costMode string) {
	anchorX := xFrac + 0.02
	hAlign := s.Start
	if xFrac > 0.56 {
		anchorX = xFrac - 0.02
		hAlign = s.End
	}
	totalVal := formatTokens(bucketTotalTokens(b))
	if metric != 0 {
		totalVal = bucketCostLabel(costMode, b.BilledMicroUsd, b.EquivMicroUsd)
	}
	chart.Anchor(anchorX, 0.94, hAlign, s.Start, func() {
		ui.Column().Style(
			s.MinWidth(196),
			s.Padding(theme.Space3),
			s.Gap(theme.Space2),
			theme.TooltipSurface(),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space3)).Children(func() {
				ui.Text(b.Label).Style(theme.Text(theme.TextSM), s.FontWeight(600), s.TextColor(s.Palette.Text), s.NoWrap(true))
				ui.Spacer()
				ui.Text(locales.UsageRowRequests(formatCount(b.Requests))).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
				for _, item := range series {
					valText := formatTokens(int64(item.values[idx]))
					if metric != 0 {
						valText = formatMicroUSD(int64(item.values[idx]))
					}
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
						ui.Box().Style(s.Width(7), s.Height(7), s.Radius(theme.RadiusFull), s.Background(item.color), s.NoShrink(true))
						ui.Text(item.label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.NoWrap(true))
						ui.Text(valText).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
					})
				}
			})
			ui.Divider()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				ui.Text(locales.UsageTooltipTotal()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.NoWrap(true))
				ui.Text(totalVal).Style(theme.Text(theme.TextSM), s.FontWeight(600), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
			})
		})
	}).PassThrough(true)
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

func viewHeatmapCard(st *State, data *gateway.UsageSummaryResponse) {
	const weeks = 12
	cells := padHeatmap(data.Heatmap, weeks)
	xScale := chart.NewLinear(0, weeks)
	yScale := chart.NewLinear(0, 7)

	ui.Column().Style(
		s.Width(256),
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
		}).Style(s.Width(s.Fill), s.Height(150))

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
			ui.DynamicOn(st.HoveredHeat.Get, func(idx int) {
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

type segOption struct {
	icon  string
	label string
}

func viewIconSegmented(selected *ui.Signal[int], key string, opts []segOption) {
	seg := ui.SegmentedBase(selected)
	seg.Group.Key(key).Style(
		s.NoShrink(true),
		s.Height(theme.ControlMD),
		s.Padding(theme.SpaceHalf),
		s.Gap(theme.SpaceHalf),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Align(s.Center),
	)
	seg.Group.Children(func() {
		for i, opt := range opts {
			idx, o := i, opt
			active := func() bool { return selected.Get() == idx }
			item := seg.Segment().Label(o.label).Tooltip(o.label).Style(
				s.Height(s.Fill),
				s.Padding(0, theme.Space2),
				s.Gap(theme.Space1),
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
				theme.StaticIconFor(item, o.icon, 13, s.Palette.TextMuted, s.Palette.Text)
				ui.Text(o.label).Style(
					theme.Text(theme.TextSM),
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

func viewSegmented(selected *ui.Signal[int], key string, labels []string, height, textSize float32) {
	seg := ui.SegmentedBase(selected)
	seg.Group.Key(key).Style(
		s.NoShrink(true),
		s.Height(height),
		s.Padding(theme.SpaceHalf),
		s.Gap(theme.SpaceHalf),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Align(s.Center),
	)
	seg.Group.Children(func() {
		for i, label := range labels {
			idx, text := i, label
			active := func() bool { return selected.Get() == idx }
			item := seg.Segment().Label(text).Style(
				s.Height(s.Fill),
				s.Padding(0, theme.Space3),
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
					theme.Text(textSize),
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
