package usage

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type quotaCardItem struct {
	quota gateway.UsageProviderQuota
	key   string
}

func splitQuotaTracks(quotas []gateway.UsageProviderQuota) (subs, balances, unavailable []quotaCardItem) {
	seen := make(map[string]int, len(quotas))
	for _, pq := range quotas {
		n := seen[pq.Provider]
		seen[pq.Provider] = n + 1
		key := "usage-quota:" + pq.Provider
		if n > 0 {
			key = fmt.Sprintf("usage-quota:%s:%d", pq.Provider, n)
		}
		item := quotaCardItem{quota: pq, key: key}
		switch {
		case len(pq.Windows) > 0:
			subs = append(subs, item)
		case pq.Balance != nil:
			balances = append(balances, item)
		case strings.TrimSpace(pq.Error) != "":
			unavailable = append(unavailable, item)
		}
	}
	return subs, balances, unavailable
}

func quotaDisplayTitle(pq gateway.UsageProviderQuota) string {
	if title := strings.TrimSpace(pq.Label); title != "" {
		return title
	}
	if name := theme.VendorDisplayName(pq.Provider); name != "" {
		return name
	}
	return pq.Provider
}

func quotaPeakUsed(windows []gateway.UsageQuotaWindow) float64 {
	peak := 0.0
	for _, w := range windows {
		if w.UsedPercent == 0 && w.RemainingPercent == 0 && strings.TrimSpace(w.Display) != "" {
			continue
		}
		used, _ := quotaPercents(w)
		if used > peak {
			peak = used
		}
	}
	return peak
}

func viewQuotasSection(st *State, hub *session.Hub) {
	tickNow := ui.NewSignal(time.Now().UnixMilli())
	c := ui.Current()
	var cancelTick func()
	var scheduleTick func()
	scheduleTick = func() {
		if c == nil {
			return
		}
		cancelTick = c.After(60*time.Second, func() {
			cancelTick = nil
			tickNow.Set(time.Now().UnixMilli())
			scheduleTick()
		})
	}
	scheduleTick()
	ui.OnCleanup(func() {
		if cancelTick != nil {
			cancelTick()
			cancelTick = nil
		}
	})

	ui.Dynamic(func() {
		q := st.Quotas.Get()
		if q == nil || len(q.Quotas) == 0 {
			return
		}
		subs, balances, unavailable := splitQuotaTracks(q.Quotas)
		if len(subs) == 0 && len(balances) == 0 && len(unavailable) == 0 {
			return
		}

		initMode := 0
		if st.QuotaShowLeft.Peek() {
			initMode = 1
		}
		modeSel := ui.NewSignal(initMode)
		ui.Watch(modeSel.Get, func(idx, prev int) {
			if idx == prev {
				return
			}
			st.QuotaShowLeft.Set(idx == 1)
		})
		ui.Watch(st.QuotaShowLeft.Get, func(showLeft, _ bool) {
			want := 0
			if showLeft {
				want = 1
			}
			if modeSel.Peek() != want {
				modeSel.Set(want)
			}
		})

		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				ui.Text(locales.UsageQuotasTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold), s.NoWrap(true))
				ui.Spacer()
				if len(subs) > 0 {
					viewSegmented(modeSel, "usage-quota-mode", []string{
						locales.UsageQuotaUsed(),
						locales.UsageQuotaLeft(),
					}, theme.ControlSM, theme.TextXS)
				}
				theme.SmallIconButton("rotate-cw", locales.CommonRefresh()).
					Key("usage-quota-refresh").
					Disabled(st.QuotasLoading.Get).
					OnClick(func() {
						st.LoadQuotas(hub, true)
					})
			})

			if len(subs) > 0 {
				cols := min(len(subs), 3)
				ui.Box().Style(
					s.Width(s.Fill),
					s.Columns(s.Repeat(cols, s.Fr(1))),
					s.Gap(theme.Space3),
					s.Align(s.Stretch),
				).Children(func() {
					for _, item := range subs {
						viewSubscriptionCard(st, hub, item, tickNow)
					}
				})
			}

			if len(balances) > 0 || len(unavailable) > 0 {
				viewBalanceAndUnavailableStrip(st, hub, balances, unavailable)
			}
		})
	})
}

func viewSubscriptionCard(st *State, hub *session.Hub, item quotaCardItem, tickNow *ui.Signal[int64]) {
	pq := item.quota
	title := quotaDisplayTitle(pq)
	badge := quotaStatusBadge(pq.Status)
	if peak := quotaPeakUsed(pq.Windows); badge == nil && peak >= 100 {
		badge = &quotaBadge{locales.UsageQuotaExhausted(), s.Palette.Danger, theme.DangerSubtle}
	} else if badge == nil && peak >= 85 {
		badge = &quotaBadge{locales.UsageQuotaNearLimit(), s.Palette.Warning, theme.WarningSubtle}
	}

	ui.Column().Key(item.key).Group().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			theme.VendorLogo(pq.Provider, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
			ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			viewQuotaBadge(st, hub, item, badge)
		})
		if badge == nil {
			viewQuotaCornerRefresh(st, hub, item)
		}

		for _, w := range pq.Windows {
			viewQuotaWindowRow(st, w, tickNow)
		}

		if pq.Balance != nil {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				ui.Text(locales.UsageBalanceLabel()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.NoWrap(true))
				ui.Text(formatBalance(pq.Balance)).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
			})
		}
	})
}

func viewBalanceAndUnavailableStrip(st *State, hub *session.Hub, balances, unavailable []quotaCardItem) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2), s.Wrap(true)).Children(func() {
			for _, item := range balances {
				viewBalanceChip(st, hub, item)
			}
			if len(unavailable) > 0 {
				if len(balances) > 0 {
					ui.Spacer()
				}
				viewUnavailableToggle(st, len(unavailable))
			}
		})

		if len(unavailable) > 0 {
			ui.Show(st.QuotaErrExpanded.Get, func() {
				viewUnavailableDrawer(st, hub, unavailable)
			})
		}
	})
}

func viewBalanceChip(st *State, hub *session.Hub, item quotaCardItem) {
	pq := item.quota
	title := quotaDisplayTitle(pq)
	badge := quotaStatusBadge(pq.Status)

	ui.Row().Key(item.key).Group().Style(
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.NoShrink(true),
	).Children(func() {
		theme.VendorLogo(pq.Provider, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
		ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text), s.NoWrap(true))
		ui.Text(locales.UsageBalanceLabel()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		ui.Text(formatBalance(pq.Balance)).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
		viewQuotaBadge(st, hub, item, badge)
		if badge == nil {
			viewQuotaCornerRefresh(st, hub, item)
		}
	})
}

func viewUnavailableToggle(st *State, count int) {
	label := locales.UsageQuotaUnavailableCount(formatCount(count))
	ui.ButtonBase().Key("usage-quota-unavailable-toggle").Label(label).Style(
		s.Direction(s.Horizontal),
		s.Padding(theme.Space1, theme.Space3),
		s.Gap(theme.Space1),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Background(s.Transparent),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.NoShrink(true),
	).OnClick(func() {
		st.QuotaErrExpanded.Set(!st.QuotaErrExpanded.Peek())
	}).Children(func() {
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		ui.DynamicOn(st.QuotaErrExpanded.Get, func(open bool) {
			icon := "chevron-right"
			if open {
				icon = "chevron-down"
			}
			theme.StaticIcon(icon, theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextXS))
		})
	})
}

func viewUnavailableDrawer(st *State, hub *session.Hub, items []quotaCardItem) {
	ui.Column().Key("usage-quota-unavailable-list").Group().Label(locales.UsageQuotaUnavailableCount(formatCount(len(items)))).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	).Children(func() {
		for _, item := range items {
			pq := item.quota
			title := quotaDisplayTitle(pq)
			errMsg := strings.TrimSpace(pq.Error)
			ui.Row().Key(item.key).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				theme.VendorLogo(pq.Provider, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), s.NoWrap(true), s.NoShrink(true))
				viewQuotaBadge(st, hub, item, quotaStatusBadge(pq.Status))
				ui.Text(errMsg).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(errMsg)
			})
		}
	})
}

type quotaBadge struct {
	text   string
	fg, bg s.Color
}

func quotaStatusBadge(status string) *quotaBadge {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "rate_limited", "limited":
		return &quotaBadge{locales.UsageQuotaStatusLimited(), s.Palette.Warning, theme.WarningSubtle}
	case "stale":
		return &quotaBadge{locales.UsageQuotaStatusStale(), s.Palette.Warning, theme.WarningSubtle}
	case "error":
		return &quotaBadge{locales.UsageQuotaStatusError(), s.Palette.Danger, theme.DangerSubtle}
	default:
		return nil
	}
}

func viewQuotaBadge(st *State, hub *session.Hub, item quotaCardItem, badge *quotaBadge) {
	if badge == nil {
		return
	}
	errMsg := strings.TrimSpace(item.quota.Error)
	tag := func() ui.Element { return kit.Tag(badge.text, badge.fg, badge.bg) }
	if !item.quota.Refreshable {
		tag().Tooltip(errMsg)
		return
	}
	tip := locales.CommonRefresh()
	if errMsg != "" {
		tip += " · " + errMsg
	}
	label, busy, refresh := quotaRefreshAction(st, hub, item)
	kit.RefreshTag(func() { tag() }, label, tip, busy, refresh).Key("usage-quota-refresh:" + item.key)
}

func viewQuotaCornerRefresh(st *State, hub *session.Hub, item quotaCardItem) {
	if !item.quota.Refreshable {
		return
	}
	label, busy, refresh := quotaRefreshAction(st, hub, item)
	kit.CornerRefreshButton(label, busy, refresh).Key("usage-quota-refresh:" + item.key)
}

func quotaRefreshAction(st *State, hub *session.Hub, item quotaCardItem) (label string, busy func() bool, refresh func()) {
	provider, title := item.quota.Provider, quotaDisplayTitle(item.quota)
	return locales.CommonRefresh() + " " + title,
		func() bool { return st.QuotaRefreshing.Get()[provider] },
		func() { st.RefreshQuota(hub, provider, title) }
}

func viewQuotaWindowRow(st *State, w gateway.UsageQuotaWindow, tickNow *ui.Signal[int64]) {
	display := strings.TrimSpace(w.Display)
	displayOnly := w.UsedPercent == 0 && w.RemainingPercent == 0 && display != ""
	used, rem := quotaPercents(w)
	barCol, textCol := s.Palette.Accent, theme.AccentInk
	switch {
	case used >= 95:
		barCol, textCol = s.Palette.Danger, s.Palette.Danger
	case used >= 85:
		barCol, textCol = s.Palette.Warning, s.Palette.Warning
	}
	label := strings.TrimSpace(w.Label)
	if label == "" {
		label = w.ID
	}
	resetsAt := w.ResetsAt

	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Text), s.FontWeight(theme.WeightMedium), s.NoWrap(true))
			if !displayOnly && display != "" {
				ui.Text(display).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0))
			}
			if resetsAt != nil && *resetsAt > 0 {
				ui.Text(func() string { return formatResetLabel(resetsAt, tickNow.Get()) }).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0))
			}
			ui.Spacer()
			if displayOnly {
				ui.Text(display).Style(theme.Text(theme.TextXS), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
				return
			}
			ui.Text(func() string {
				if st.QuotaShowLeft.Get() {
					return locales.UsageQuotaLeftPct(fmt.Sprintf("%.0f%%", rem))
				}
				return locales.UsageQuotaUsedPct(fmt.Sprintf("%.0f%%", used))
			}).Style(theme.Text(theme.TextXS), s.FontWeight(theme.WeightMedium), s.TextColor(textCol), s.FontFeatures("tnum"), s.NoWrap(true))
		})

		if displayOnly {
			return
		}

		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(6),
			s.Radius(theme.Radius2XS),
			s.Background(theme.BorderSubtle),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.DynamicOn(st.QuotaShowLeft.Get, func(showLeft bool) {
				pct := float32(used)
				if showLeft {
					pct = float32(rem)
				}
				if pct <= 0 {
					return
				}
				ui.Box().Style(
					s.Width(s.Percent(min(max(pct, 2), 100))),
					s.Height(s.Fill),
					s.Radius(theme.Radius2XS),
					s.Background(barCol),
				)
			})
		})
	})
}
