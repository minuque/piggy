package usage

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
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
		})
		ui.Divider()
		viewTableHeader()
		ui.Divider()
		ui.DynamicOn(st.BreakdownTab.Get, func(tab int) {
			switch tab {
			case 1:
				viewGroupTable(hub, "project", data.ByProject, data.CostMode, data.Totals.TotalTokens)
			case 2:
				viewGroupTable(hub, "provider", data.ByProvider, data.CostMode, data.Totals.TotalTokens)
			case 3:
				viewSessionsTable(st, hub, data.TopSessions, data.CostMode, data.Totals.TotalTokens, onSelectSession)
			default:
				viewGroupTable(hub, "model", data.ByModel, data.CostMode, data.Totals.TotalTokens)
			}
		})
	})
}

func viewTableHeader() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space4),
		s.Gap(theme.Space3),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(locales.UsageColName()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0))
		ui.Text(locales.UsageColTokens()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(84), s.TextAlign(s.End), s.NoShrink(true))
		ui.Text(locales.UsageColDetail()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(136), s.TextAlign(s.End), s.NoShrink(true))
		ui.Text(locales.UsageColShare()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(96), s.TextAlign(s.End), s.NoShrink(true))
		ui.Text(locales.UsageColCost()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Width(116), s.TextAlign(s.End), s.NoShrink(true))
	})
}

func viewGroupRowIcon(hub *session.Hub, kind string, row gateway.UsageGroupRow) {
	switch kind {
	case "model":
		theme.ModelLogo(row.Provider, row.Label, 16)
	case "project":
		theme.ProjectIcon(projectIconSpec(hub, row.Key), false, 15)
	case "provider":
		theme.VendorLogo(row.Key, 16)
	}
}

func viewGroupTable(hub *session.Hub, kind string, rows []gateway.UsageGroupRow, costMode string, totalTokens int64) {
	if len(rows) == 0 {
		viewEmptyTable()
		return
	}
	maxTokens := maxGroupTokens(rows, totalTokens)
	for i, row := range rows {
		if i > 0 {
			ui.Divider()
		}
		share := shareRatio(row.TotalTokens, maxTokens)
		detail := locales.UsageRowRequests(formatCount(row.Requests))
		if row.CacheKnownPromptTokens > 0 {
			detail += " · " + locales.UsageRowCacheHit(formatCacheHit(row.CacheKnownReadTokens, row.CacheKnownPromptTokens))
		}
		title := row.Label
		if kind == "provider" {
			if name := theme.VendorDisplayName(row.Key); name != "" {
				title = name
			}
		}
		ui.Row().Key("usage-grp:"+row.Key).Style(
			s.Width(s.Fill),
			s.Padding(theme.Space2, theme.Space4),
			s.Gap(theme.Space3),
			s.Align(s.Center),
		).Children(func() {
			viewGroupRowIcon(hub, kind, row)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
					ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.MaxLines(1), s.MinWidth(0))
					if label, fg, bg, ok := sourceChip(row.CostSource); ok {
						viewBadge(label, fg, bg)
					}
				})
				if row.Sublabel != "" {
					ui.Text(row.Sublabel).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				}
			})
			kit.NumberText(kit.NumberPushed, func() string { return formatTokens(row.TotalTokens) }).
				Style(theme.Text(theme.TextSM), s.FontWeight(500), s.Width(84), s.TextAlign(s.End), s.NoShrink(true))
			ui.Text(detail).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.Width(136), s.TextAlign(s.End), s.NoShrink(true), s.MaxLines(1))
			viewShareBar(share)
			viewCostCell(costMode, row.BilledMicroUsd, row.EquivMicroUsd)
		})
	}
}

func viewSessionsTable(st *State, hub *session.Hub, rows []gateway.UsageSessionRow, costMode string, totalTokens int64, onSelectSession func(string)) {
	if len(rows) == 0 {
		viewEmptyTable()
		return
	}
	maxTokens := maxSessionTokens(rows, totalTokens)
	for i, row := range rows {
		if i > 0 {
			ui.Divider()
		}
		r := row
		share := shareRatio(r.TotalTokens, maxTokens)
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
			s.Gap(theme.Space3),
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
			theme.ProjectIcon(projectIconSpec(hub, r.ProjectCwd), false, 15)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf), s.Align(s.Start)).Children(func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
					ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.MaxLines(1), s.MinWidth(0))
					if label, fg, bg, ok := sourceChip(r.CostSource); ok {
						viewBadge(label, fg, bg)
					}
					if r.SubagentRequests > 0 {
						viewBadge(locales.UsageSubagentCount(formatCount(r.SubagentRequests)), s.Palette.TextMuted, theme.RaisedTrack)
					}
				})
				if sub != "" {
					ui.Text(sub).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				}
			})
			kit.NumberText(kit.NumberPushed, func() string { return formatTokens(r.TotalTokens) }).
				Style(theme.Text(theme.TextSM), s.FontWeight(500), s.Width(84), s.TextAlign(s.End), s.NoShrink(true))
			ui.Text(detail).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.Width(136), s.TextAlign(s.End), s.NoShrink(true), s.MaxLines(1))
			viewShareBar(share)
			viewCostCell(costMode, r.BilledMicroUsd, r.EquivMicroUsd)
		})
	}
}

func viewShareBar(share float32) {
	ui.Row().Style(s.Width(96), s.Align(s.Center), s.Justify(s.End), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(4), s.Radius(theme.Radius2XS), s.Background(theme.BorderSubtle)).Children(func() {
			if share > 0 {
				ui.Box().Style(
					s.Width(s.Percent(max(share*100, 3))),
					s.Height(s.Fill),
					s.Radius(theme.Radius2XS),
					s.Background(s.Palette.Accent),
				)
			}
		})
	})
}

func viewCostCell(costMode string, billed, equiv int64) {
	primary, secondary := displayCost(costMode, billed, equiv)
	ui.Column().Style(s.Width(116), s.Align(s.End), s.Gap(theme.SpaceHalf), s.NoShrink(true)).Children(func() {
		kit.NumberText(kit.NumberPushed, func() string { return formatMicroUSD(primary) }).
			Style(theme.Text(theme.TextSM), s.FontWeight(600), s.MaxLines(1))
		if secondary > 0 {
			ui.Text(locales.UsageKpiCostEquiv(formatMicroUSD(secondary))).
				Style(theme.Text(theme.TextXS), s.TextColor(theme.Cyan), s.FontFeatures("tnum"), s.MaxLines(1))
		}
	})
}

func viewEmptyTable() {
	ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space6), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		ui.Text(locales.UsageNoData()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
	})
}

func maxGroupTokens(rows []gateway.UsageGroupRow, fallback int64) int64 {
	if fallback > 0 {
		return fallback
	}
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
