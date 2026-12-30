package usage

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type weekCell struct {
	day       gateway.UsageHeatDay
	valid     bool
	monthEdge bool
}

type weekMonthMark struct {
	col   int
	label string
}

type monthCell struct {
	dayNum int
	day    gateway.UsageHeatDay
	valid  bool
}

type monthSummary struct {
	key        string
	year       int
	month      int
	cells      []monthCell
	rows       int
	activeDays int
	tokens     int64
	billed     int64
	equiv      int64
}

func parseHeatDate(raw string) (time.Time, bool) {
	if len(raw) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func mondayIndex(wd time.Weekday) int {
	if wd == time.Sunday {
		return 6
	}
	return int(wd) - 1
}

func buildCalendarWeeks(days []gateway.UsageHeatDay, weeks int) ([]weekCell, []weekMonthMark) {
	if weeks <= 0 {
		return nil, nil
	}
	byDate := make(map[string]gateway.UsageHeatDay, len(days))
	var latest time.Time
	for _, d := range days {
		if t, ok := parseHeatDate(d.Date); ok {
			byDate[d.Date] = d
			if latest.IsZero() || t.After(latest) {
				latest = t
			}
		}
	}
	if latest.IsZero() {
		latest = time.Now()
	}
	endSunday := latest.AddDate(0, 0, 6-mondayIndex(latest.Weekday()))
	startMonday := endSunday.AddDate(0, 0, -(weeks*7 - 1))

	cells := make([]weekCell, weeks*7)
	var marks []weekMonthMark
	lastMonth := -1
	for col := 0; col < weeks; col++ {
		colMonth := -1
		isBoundary := false
		for row := 0; row < 7; row++ {
			cur := startMonday.AddDate(0, 0, col*7+row)
			idx := col*7 + row
			if cur.After(latest) {
				continue
			}
			key := cur.Format("2006-01-02")
			d, ok := byDate[key]
			if !ok {
				d = gateway.UsageHeatDay{Date: key}
			}
			m := int(cur.Month())
			if cur.Day() == 1 || (col == 0 && row == 0) {
				colMonth = m
				if col > 0 && cur.Day() == 1 {
					isBoundary = true
				}
			}
			cells[idx] = weekCell{day: d, valid: true, monthEdge: isBoundary}
		}
		if colMonth > 0 && colMonth != lastMonth {
			if len(marks) == 0 || col-marks[len(marks)-1].col >= 2 {
				marks = append(marks, weekMonthMark{
					col:   col,
					label: locales.UsageMonthShort(strconv.Itoa(colMonth)),
				})
				lastMonth = colMonth
			}
		}
	}
	return cells, marks
}

func availableMonths(days []gateway.UsageHeatDay) []string {
	var months []string
	seen := make(map[string]bool)
	for _, d := range days {
		if len(d.Date) >= 7 {
			m := d.Date[:7]
			if !seen[m] {
				seen[m] = true
				months = append(months, m)
			}
		}
	}
	slices.Sort(months)
	return months
}

func buildMonthCalendar(days []gateway.UsageHeatDay, monthKey string) monthSummary {
	byDate := make(map[string]gateway.UsageHeatDay, len(days))
	for _, d := range days {
		byDate[d.Date] = d
	}
	first, err := time.Parse("2006-01", monthKey)
	if err != nil {
		now := time.Now()
		first = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
		monthKey = first.Format("2006-01")
	}
	nextMonth := first.AddDate(0, 1, 0)
	daysInMonth := int(nextMonth.Sub(first).Hours()/24 + 0.5)
	lead := mondayIndex(first.Weekday())
	totalSlots := lead + daysInMonth
	rows := (totalSlots + 6) / 7
	cells := make([]monthCell, rows*7)
	sum := monthSummary{
		key:   monthKey,
		year:  first.Year(),
		month: int(first.Month()),
		cells: cells,
		rows:  rows,
	}
	for dayNum := 1; dayNum <= daysInMonth; dayNum++ {
		cur := first.AddDate(0, 0, dayNum-1)
		key := cur.Format("2006-01-02")
		d, ok := byDate[key]
		if !ok {
			d = gateway.UsageHeatDay{Date: key}
		}
		if d.Requests > 0 || d.Tokens > 0 {
			sum.activeDays++
		}
		sum.tokens += d.Tokens
		sum.billed += d.BilledMicroUsd
		sum.equiv += d.EquivMicroUsd
		cells[lead+dayNum-1] = monthCell{dayNum: dayNum, day: d, valid: true}
	}
	return sum
}

func viewHeatmapCard(st *State) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			ui.Text(locales.UsageHeatmapTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold), s.Grow(1), s.MinWidth(0), s.MaxLines(1))
			viewSegmented(st.HeatmapMode, "usage-heatmap-mode", []string{
				locales.UsageHeatmapWeek(),
				locales.UsageHeatmapMonth(),
			}, theme.ControlSM, theme.TextXS)
		})

		viewOnData(st, func(data *gateway.UsageSummaryResponse) {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				if data.Totals.StreakDays > 0 {
					kit.Tag(locales.UsageHeatmapStreak(formatCount(data.Totals.StreakDays)), theme.AccentInk, theme.AccentSubtle)
				}
				ui.Spacer()
				ui.Dynamic(func() {
					if st.HeatmapMode.Get() == 1 {
						viewMonthStepper(st, data)
						return
					}
					kit.NumberText(kit.NumberPushed, func() string {
						return locales.UsageHeatmapActiveDays(formatCount(data.Totals.ActiveDays))
					}).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				})
			})

			ui.Dynamic(func() {
				mode := st.HeatmapMode.Get()
				cur := st.Currency.Get()
				rate := st.CnyRate.Get()
				if mode == 1 {
					viewHeatmapMonthly(st, data, cur, rate)
					return
				}
				viewHeatmapWeeks(st, data, cur, rate)
			})
		})
	})
}

func resolveSelectedMonth(st *State, months []string) (string, int) {
	if len(months) == 0 {
		return time.Now().Format("2006-01"), -1
	}
	cur := st.HeatmapMonth.Get()
	for i, m := range months {
		if m == cur {
			return m, i
		}
	}
	return months[len(months)-1], len(months) - 1
}

func viewMonthStepper(st *State, data *gateway.UsageSummaryResponse) {
	months := availableMonths(data.Heatmap)
	curKey, idx := resolveSelectedMonth(st, months)
	label := curKey
	if t, err := time.Parse("2006-01", curKey); err == nil {
		label = locales.UsageMonthYear(strconv.Itoa(t.Year()), strconv.Itoa(int(t.Month())))
	}
	canPrev := idx > 0
	canNext := idx >= 0 && idx < len(months)-1
	ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space1), s.NoShrink(true)).Children(func() {
		prevBtn := ui.ButtonBase().Key("usage-month-prev").Label(locales.UsageMonthPrev()).Disabled(!canPrev).Style(
			s.Width(20),
			s.Height(20),
			s.Radius(theme.RadiusXS),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			if canPrev {
				st.HeatmapMonth.Set(months[idx-1])
			}
		})
		prevBtn.Children(func() {
			theme.MutedGlyphFor(prevBtn, "chevron-left", theme.IconLG)
		})
		ui.Text(label).Style(theme.Text(theme.TextXS), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
		nextBtn := ui.ButtonBase().Key("usage-month-next").Label(locales.UsageMonthNext()).Disabled(!canNext).Style(
			s.Width(20),
			s.Height(20),
			s.Radius(theme.RadiusXS),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			if canNext {
				st.HeatmapMonth.Set(months[idx+1])
			}
		})
		nextBtn.Children(func() {
			theme.MutedGlyphFor(nextBtn, "chevron-right", theme.IconLG)
		})
	})
}

func viewHeatmapWeeks(st *State, data *gateway.UsageSummaryResponse, currency string, cnyRate float64) {
	const weeks = 12
	cells, marks := buildCalendarWeeks(data.Heatmap, weeks)
	xScale := chart.NewLinear(0, weeks)
	yScale := chart.NewLinear(0, 7)

	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 0, 0, theme.Space4), s.Align(s.Center)).Children(func() {
			for col := 0; col < weeks; col++ {
				text := ""
				for _, m := range marks {
					if m.col == col {
						text = m.label
						break
					}
				}
				ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					if text != "" {
						ui.Text(text).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
					}
				})
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space1), s.Align(s.Stretch)).Children(func() {
			weekdays := []string{locales.UsageWeekdayMon(), "", locales.UsageWeekdayWed(), "", locales.UsageWeekdayFri(), "", ""}
			ui.Column().Style(s.Width(14), s.Height(140), s.Justify(s.SpaceBetween), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				for _, wd := range weekdays {
					ui.Text(wd).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				}
			})
			chart.Plot(chart.Axes{}, func(area ui.Element) {
				area.Draw(func(p *ui.Painter, r ui.Rect) {
					divCol := p.Theme().Resolve(s.Palette.Border).Alpha(0.55)
					for _, m := range marks {
						if m.col <= 0 {
							continue
						}
						px := chart.X(r, xScale.At(float64(m.col)))
						p.Line(px, r.Y+2, px, r.Y+r.H-2, 1, divCol)
					}
				})
				for i, cell := range cells {
					if !cell.valid {
						continue
					}
					idx := i
					d := cell.day
					col := i / 7
					row := i % 7
					xs := xScale.Span(float64(col)+0.12, float64(col)+0.88)
					ys := yScale.Span(float64(6-row)+0.12, float64(6-row)+0.88)
					cost := bucketCostLabelIn(data.CostMode, d.BilledMicroUsd, d.EquivMicroUsd, currency, cnyRate)
					tip := locales.UsageHeatmapDayTip(d.Date, formatTokens(d.Tokens), formatCount(d.Requests), cost)
					chart.Rect(xs, ys).Style(
						s.Background(heatLevelColor(d.Level)),
						s.Radius(theme.RadiusXS),
					).Label(tip).Tooltip(tip).OnHover(func(in bool) {
						if in {
							st.HoveredHeat.Set(idx)
						} else if st.HoveredHeat.Peek() == idx {
							st.HoveredHeat.Set(-1)
						}
					})
				}
			}).Style(s.Grow(1), s.MinWidth(0), s.Height(140))
		})

		ui.Spacer()
		viewHeatmapLegendFooter(st, data, cells, currency, cnyRate)
	})
}

func viewHeatmapLegendFooter(st *State, data *gateway.UsageSummaryResponse, cells []weekCell, currency string, cnyRate float64) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space1)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(st.HoveredHeat.Get, func(idx int) {
				if idx < 0 || idx >= len(cells) || !cells[idx].valid {
					return
				}
				d := cells[idx].day
				cost := bucketCostLabelIn(data.CostMode, d.BilledMicroUsd, d.EquivMicroUsd, currency, cnyRate)
				ui.Text(fmt.Sprintf("%s · %s · %s", d.Date[5:], formatTokens(d.Tokens), cost)).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.MaxLines(1))
			})
		})
		ui.Text(locales.UsageHeatmapLess()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		for lv := 0; lv <= 4; lv++ {
			ui.Box().Style(s.Width(10), s.Height(10), s.Radius(theme.Radius2XS), s.Background(heatLevelColor(lv)))
		}
		ui.Text(locales.UsageHeatmapMore()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	})
}

func viewHeatmapMonthly(st *State, data *gateway.UsageSummaryResponse, currency string, cnyRate float64) {
	ui.Dynamic(func() {
		months := availableMonths(data.Heatmap)
		curKey, _ := resolveSelectedMonth(st, months)
		sum := buildMonthCalendar(data.Heatmap, curKey)
		headers := []string{
			locales.UsageWeekdayMon(),
			locales.UsageWeekdayTue(),
			locales.UsageWeekdayWed(),
			locales.UsageWeekdayThu(),
			locales.UsageWeekdayFri(),
			locales.UsageWeekdaySat(),
			locales.UsageWeekdaySun(),
		}
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
				for _, h := range headers {
					ui.Box().Style(s.Grow(1), s.Basis(0), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
						ui.Text(h).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
					})
				}
			})
			for r := 0; r < sum.rows; r++ {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
					for c := 0; c < 7; c++ {
						cell := sum.cells[r*7+c]
						if !cell.valid {
							ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(22))
							continue
						}
						d := cell.day
						cost := bucketCostLabelIn(data.CostMode, d.BilledMicroUsd, d.EquivMicroUsd, currency, cnyRate)
						tip := locales.UsageHeatmapDayTip(d.Date, formatTokens(d.Tokens), formatCount(d.Requests), cost)
						textCol := s.Palette.TextMuted
						if d.Level >= 3 {
							textCol = s.Palette.AccentText
						} else if d.Level > 0 {
							textCol = s.Palette.Text
						}
						ui.Box().Label(tip).Tooltip(tip).Style(
							s.Grow(1),
							s.Basis(0),
							s.Height(22),
							s.Radius(theme.RadiusXS),
							s.Background(heatLevelColor(d.Level)),
							s.Justify(s.Center),
							s.Align(s.Center),
						).Children(func() {
							ui.Text(strconv.Itoa(cell.dayNum)).Style(
								theme.Text(theme.TextXS),
								s.TextColor(textCol),
								s.FontFeatures("tnum"),
								s.NoWrap(true),
							)
						})
					}
				})
			}
			ui.Spacer()
			costStr := bucketCostLabelIn(data.CostMode, sum.billed, sum.equiv, currency, cnyRate)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				ui.Text(locales.UsageHeatmapActiveDays(formatCount(sum.activeDays))).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
				ui.Spacer()
				ui.Text(formatTokens(sum.tokens)+" · "+costStr).
					Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
			})
		})
	})
}
