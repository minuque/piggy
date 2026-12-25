package usage

import (
	"fmt"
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
	colDetailW = float32(176)
	colTokensW = float32(92)
	colShareW  = float32(138)
	colCostW   = float32(96)
)

func viewBreakdownSection(st *State, hub *session.Hub, data *gateway.UsageSummaryResponse, onSelectSession func(string)) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(theme.Space3, theme.Space4),
			s.Align(s.Center),
			s.Gap(theme.Space3),
		).Children(func() {
			viewSegmented(st.BreakdownTab, "usage-breakdown-tab", []string{
				locales.UsageTabModels(),
				locales.UsageTabProjects(),
				locales.UsageTabProviders(),
				locales.UsageTabSessions(),
			}, theme.ControlLG, theme.TextMD)
			ui.Spacer()
			ui.SearchField(st.TableQuery).
				Key("usage-table-search").
				Placeholder(locales.UsageTableSearch()).
				Label(locales.UsageTableSearch()).
				Style(
					s.Width(224),
					s.Height(theme.ControlLG),
					s.Padding(0, theme.Space7, 0, theme.Space8),
					s.Radius(theme.RadiusMD),
					s.Background(theme.SidebarBg),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					theme.Text(theme.TextSM),
				)
		})
		ui.Divider()
		ui.DynamicOn(st.BreakdownTab.Get, func(tab int) {
			viewTableHeader(tab)
		})
		ui.Divider()
		ui.Dynamic(func() {
			tab := st.BreakdownTab.Get()
			q := strings.ToLower(strings.TrimSpace(st.TableQuery.Get()))
			cur := st.Currency.Get()
			rate := st.CnyRate.Get()
			switch tab {
			case 1:
				viewGroupTable(hub, "project", filterGroupRows("project", data.ByProject, q), data.CostMode, data.Totals.TotalTokens, cur, rate, q != "")
			case 2:
				viewGroupTable(hub, "provider", filterGroupRows("provider", data.ByProvider, q), data.CostMode, data.Totals.TotalTokens, cur, rate, q != "")
			case 3:
				viewSessionsTable(st, hub, filterSessionRows(data.TopSessions, q), data.CostMode, data.Totals.TotalTokens, cur, rate, q != "", onSelectSession)
			default:
				viewGroupTable(hub, "model", filterGroupRows("model", data.ByModel, q), data.CostMode, data.Totals.TotalTokens, cur, rate, q != "")
			}
		})
	})
}

func breakdownColumns(tab int) (nameCol, detailCol string) {
	switch tab {
	case 1:
		return locales.UsageColProject(), locales.UsageColSessionsActive()
	case 2:
		return locales.UsageColProvider(), locales.UsageColCallsHit()
	case 3:
		return locales.UsageColSession(), locales.UsageColTurnsCalls()
	default:
		return locales.UsageColModel(), locales.UsageColCallsHit()
	}
}

func viewTableHeader(tab int) {
	nameCol, detailCol := breakdownColumns(tab)
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space4),
		s.Gap(theme.Space5),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(nameCol).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0))
		ui.Text(detailCol).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(colDetailW), s.TextAlign(s.End), s.NoShrink(true))
		ui.Text(locales.UsageColTokens()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(colTokensW), s.TextAlign(s.End), s.NoShrink(true))
		ui.Text(locales.UsageColShare()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(colShareW), s.TextAlign(s.End), s.NoShrink(true))
		ui.Text(locales.UsageColCost()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(colCostW), s.TextAlign(s.End), s.NoShrink(true))
	})
}

func filterGroupRows(kind string, rows []gateway.UsageGroupRow, q string) []gateway.UsageGroupRow {
	if q == "" {
		return rows
	}
	var out []gateway.UsageGroupRow
	for _, r := range rows {
		title := r.Label
		if kind == "provider" {
			if name := theme.VendorDisplayName(r.Key); name != "" {
				title = name
			}
		}
		if strings.Contains(strings.ToLower(title), q) ||
			strings.Contains(strings.ToLower(r.Key), q) ||
			strings.Contains(strings.ToLower(r.Sublabel), q) ||
			strings.Contains(strings.ToLower(r.Provider), q) {
			out = append(out, r)
		}
	}
	return out
}

func filterSessionRows(rows []gateway.UsageSessionRow, q string) []gateway.UsageSessionRow {
	if q == "" {
		return rows
	}
	var out []gateway.UsageSessionRow
	for _, r := range rows {
		if strings.Contains(strings.ToLower(r.Title), q) ||
			strings.Contains(strings.ToLower(r.ProjectName), q) ||
			strings.Contains(strings.ToLower(r.ProjectCwd), q) ||
			strings.Contains(strings.ToLower(r.PrimaryModel), q) ||
			strings.Contains(strings.ToLower(r.PrimaryProvider), q) ||
			strings.Contains(strings.ToLower(r.SessionID), q) {
			out = append(out, r)
		}
	}
	return out
}

func viewGroupRowIcon(hub *session.Hub, kind string, row gateway.UsageGroupRow) {
	switch kind {
	case "model":
		theme.ModelLogo(row.Provider, row.Label, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
	case "project":
		theme.ProjectIcon(projectIconSpec(hub, row.Key), false, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
	case "provider":
		theme.VendorLogo(row.Key, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
	}
}

func groupRowDetail(kind string, row gateway.UsageGroupRow) string {
	if kind == "project" {
		text := locales.UsageKpiSessions(formatCount(row.Sessions))
		if row.ActiveSeconds > 0 {
			text += " · " + formatDuration(row.ActiveSeconds)
		}
		return text
	}
	detail := locales.UsageRowRequests(formatCount(row.Requests))
	if row.CacheKnownPromptTokens > 0 {
		detail += " · " + locales.UsageRowCacheHit(formatCacheHit(row.CacheKnownReadTokens, row.CacheKnownPromptTokens))
	}
	return detail
}

func viewGroupTable(hub *session.Hub, kind string, rows []gateway.UsageGroupRow, costMode string, totalTokens int64, currency string, cnyRate float64, filtered bool) {
	if len(rows) == 0 {
		viewEmptyTable(filtered)
		return
	}
	denom := maxGroupTokens(rows, totalTokens)
	topTok := maxGroupPeak(rows)
	for i, row := range rows {
		if i > 0 {
			ui.Divider()
		}
		pctShare := shareRatio(row.TotalTokens, denom)
		barFill := shareRatio(row.TotalTokens, topTok)
		detail := groupRowDetail(kind, row)
		title := row.Label
		sub := row.Sublabel
		if kind == "provider" {
			if name := theme.VendorDisplayName(row.Key); name != "" {
				title = name
			}
			if sub == "" && row.Key != title {
				sub = row.Key
			}
		}
		ui.Row().Key("usage-grp:"+row.Key).Style(
			s.Width(s.Fill),
			s.Padding(theme.Space2, theme.Space4),
			s.Gap(theme.Space5),
			s.Align(s.Center),
		).Children(func() {
			viewGroupRowIcon(hub, kind, row)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
				ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.SingleLine(true), s.MinWidth(0))
				chipLabel, chipFg, chipBg, hasChip := sourceChip(row.CostSource)
				if sub != "" || hasChip {
					ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						if sub != "" {
							ui.Text(sub).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0))
						}
						if hasChip {
							kit.Tag(chipLabel, chipFg, chipBg)
						}
					})
				}
			})
			ui.Text(detail).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.Width(colDetailW), s.TextAlign(s.End), s.NoShrink(true), s.MaxLines(1))
			kit.NumberText(kit.NumberPushed, func() string { return formatTokens(row.TotalTokens) }).
				Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.Width(colTokensW), s.TextAlign(s.End), s.NoShrink(true))
			viewShareCell(pctShare, barFill)
			viewCostCell(costMode, row.BilledMicroUsd, row.EquivMicroUsd, currency, cnyRate)
		})
	}
}

func viewSessionsTable(st *State, hub *session.Hub, rows []gateway.UsageSessionRow, costMode string, totalTokens int64, currency string, cnyRate float64, filtered bool, onSelectSession func(string)) {
	if len(rows) == 0 {
		viewEmptyTable(filtered)
		return
	}
	denom := maxSessionTokens(rows, totalTokens)
	topTok := maxSessionPeak(rows)
	for i, row := range rows {
		if i > 0 {
			ui.Divider()
		}
		r := row
		pctShare := shareRatio(r.TotalTokens, denom)
		barFill := shareRatio(r.TotalTokens, topTok)
		detail := locales.UsageRowTurns(formatCount(r.Turns)) + " · " + locales.UsageRowRequests(formatCount(r.Requests))
		title := r.Title
		if title == "" {
			title = r.SessionID
		}
		sub := r.ProjectName
		if r.PrimaryModel != "" {
			if sub != "" {
				sub += " · " + r.PrimaryModel
			} else {
				sub = r.PrimaryModel
			}
		}
		item := ui.ButtonBase().Key("usage-sess:"+r.SessionID).Label(title).Style(
			s.Width(s.Fill),
			s.Direction(s.Horizontal),
			s.Padding(theme.Space2, theme.Space4),
			s.Gap(theme.Space5),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
			st.CloseDialog()
			if onSelectSession != nil && r.SessionID != "" {
				onSelectSession(r.SessionID)
			}
		})
		item.Children(func() {
			theme.ProjectIcon(projectIconSpec(hub, r.ProjectCwd), false, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf), s.Align(s.Start)).Children(func() {
				ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.SingleLine(true), s.Width(s.Fill), s.MinWidth(0))
				chipLabel, chipFg, chipBg, hasChip := sourceChip(r.CostSource)
				if sub != "" || hasChip || r.SubagentRequests > 0 {
					ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						if sub != "" {
							ui.Text(sub).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0))
						}
						if hasChip {
							kit.Tag(chipLabel, chipFg, chipBg)
						}
						if r.SubagentRequests > 0 {
							kit.Tag(locales.UsageSubagentCount(formatCount(r.SubagentRequests)), s.Palette.TextMuted, theme.RaisedTrack)
						}
					})
				}
			})
			ui.Text(detail).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.Width(colDetailW), s.TextAlign(s.End), s.NoShrink(true), s.MaxLines(1))
			kit.NumberText(kit.NumberPushed, func() string { return formatTokens(r.TotalTokens) }).
				Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.Width(colTokensW), s.TextAlign(s.End), s.NoShrink(true))
			viewShareCell(pctShare, barFill)
			viewCostCell(costMode, r.BilledMicroUsd, r.EquivMicroUsd, currency, cnyRate)
		})
	}
}

func formatSharePct(ratio float32) string {
	if ratio <= 0 {
		return "0%"
	}
	pct := ratio * 100
	if pct < 0.1 {
		return "<0.1%"
	}
	if pct < 10 {
		return fmt.Sprintf("%.1f%%", pct)
	}
	return fmt.Sprintf("%.0f%%", pct)
}

func viewShareCell(pctShare, barFill float32) {
	ui.Row().Style(s.Width(colShareW), s.Align(s.Center), s.Justify(s.End), s.Gap(theme.Space2), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(80), s.Height(5), s.Radius(theme.Radius2XS), s.Background(theme.BorderSubtle), s.NoShrink(true)).Children(func() {
			if barFill > 0 {
				ui.Box().Style(
					s.Width(s.Percent(max(barFill*100, 4))),
					s.Height(s.Fill),
					s.Radius(theme.Radius2XS),
					s.Background(s.Palette.Accent),
				)
			}
		})
		ui.Text(formatSharePct(pctShare)).Style(
			theme.Text(theme.TextXS),
			s.TextColor(s.Palette.TextMuted),
			s.FontFeatures("tnum"),
			s.Width(46),
			s.TextAlign(s.End),
			s.NoShrink(true),
			s.NoWrap(true),
		)
	})
}

func viewCostCell(costMode string, billed, equiv int64, currency string, cnyRate float64) {
	primary, secondary := displayCost(costMode, billed, equiv)
	ui.Column().Style(s.Width(colCostW), s.Align(s.End), s.Gap(theme.SpaceHalf), s.NoShrink(true)).Children(func() {
		kit.NumberText(kit.NumberPushed, func() string { return formatMoney(primary, currency, cnyRate) }).
			Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.MaxLines(1))
		if secondary > 0 {
			ui.Text(locales.UsageKpiCostEquiv(formatMoney(secondary, currency, cnyRate))).
				Style(theme.Text(theme.TextXS), s.TextColor(theme.Cyan), s.FontFeatures("tnum"), s.MaxLines(1))
		}
	})
}

func viewEmptyTable(filtered bool) {
	text := locales.UsageNoData()
	if filtered {
		text = locales.UsageTableNoMatch()
	}
	ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space6), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		ui.Text(text).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
	})
}

func maxGroupTokens(rows []gateway.UsageGroupRow, fallback int64) int64 {
	if fallback > 0 {
		return fallback
	}
	return maxGroupPeak(rows)
}

func maxGroupPeak(rows []gateway.UsageGroupRow) int64 {
	var m int64
	for _, r := range rows {
		if r.TotalTokens > m {
			m = r.TotalTokens
		}
	}
	return m
}

func maxSessionTokens(rows []gateway.UsageSessionRow, fallback int64) int64 {
	if fallback > 0 {
		return fallback
	}
	return maxSessionPeak(rows)
}

func maxSessionPeak(rows []gateway.UsageSessionRow) int64 {
	var m int64
	for _, r := range rows {
		if r.TotalTokens > m {
			m = r.TotalTokens
		}
	}
	return m
}

func shareRatio(val, total int64) float32 {
	if total <= 0 || val <= 0 {
		return 0
	}
	r := float32(val) / float32(total)
	if r > 1 {
		return 1
	}
	return r
}
