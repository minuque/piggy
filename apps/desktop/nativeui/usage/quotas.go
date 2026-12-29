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

const quotaPctSlot = "\x00"

var (
	quotaLabelFade = ui.ContentTransition{Animation: ui.Animation{Duration: theme.MotionFast, Ease: ui.EaseOut}}
	quotaBarTx     = &ui.Transition{Animation: ui.Smooth, Width: true, Colors: true}
)

func quotaLayoutKey(q *gateway.UsageQuotasResponse) string {
	if q == nil || len(q.Quotas) == 0 {
		return ""
	}
	subs, balances, unavailable := splitQuotaTracks(q.Quotas)
	if len(subs) == 0 && len(balances) == 0 && len(unavailable) == 0 {
		return ""
	}
	var b strings.Builder
	for _, it := range subs {
		b.WriteString("S:")
		b.WriteString(it.key)
		if it.quota.Balance != nil {
			b.WriteString(":bal")
		}
		for _, w := range it.quota.Windows {
			b.WriteByte('/')
			b.WriteString(w.ID)
		}
		b.WriteByte(';')
	}
	for _, it := range balances {
		b.WriteString("B:")
		b.WriteString(it.key)
		b.WriteByte(';')
	}
	for _, it := range unavailable {
		b.WriteString("U:")
		b.WriteString(it.key)
		b.WriteByte(';')
	}
	return b.String()
}

func lookupQuotaItem(st *State, key string, fallback gateway.UsageProviderQuota) gateway.UsageProviderQuota {
	q := st.Quotas.Get()
	if q == nil {
		return fallback
	}
	subs, balances, unavailable := splitQuotaTracks(q.Quotas)
	for _, list := range [][]quotaCardItem{subs, balances, unavailable} {
		for _, it := range list {
			if it.key == key {
				return it.quota
			}
		}
	}
	return fallback
}

func lookupQuotaWindow(st *State, key string, fallback gateway.UsageProviderQuota, winID string, winFallback gateway.UsageQuotaWindow) gateway.UsageQuotaWindow {
	pq := lookupQuotaItem(st, key, fallback)
	for _, w := range pq.Windows {
		if w.ID == winID {
			return w
		}
	}
	return winFallback
}

func subscriptionCardBadge(pq gateway.UsageProviderQuota) *quotaBadge {
	badge := quotaStatusBadge(pq.Status)
	if peak := quotaPeakUsed(pq.Windows); badge == nil && peak >= 100 {
		return &quotaBadge{locales.UsageQuotaExhausted(), s.Palette.Danger, theme.DangerSubtle}
	} else if badge == nil && peak >= 85 {
		return &quotaBadge{locales.UsageQuotaNearLimit(), s.Palette.Warning, theme.WarningSubtle}
	}
	return badge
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

	ui.DynamicOn(func() string {
		return quotaLayoutKey(st.Quotas.Get())
	}, func(layoutKey string) {
		if layoutKey == "" {
			return
		}
		q := st.Quotas.Peek()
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

	ui.Column().Key(item.key).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Background(s.Palette.Surface),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			theme.VendorLogo(pq.Provider, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
			ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space1), s.NoShrink(true)).Children(func() {
				viewQuotaRefreshButton(st, hub, item)
				ui.Dynamic(func() {
					cur := lookupQuotaItem(st, item.key, pq)
					viewQuotaBadge(quotaCardItem{quota: cur, key: item.key}, subscriptionCardBadge(cur))
				})
			})
		})

		for _, w := range pq.Windows {
			viewQuotaWindowRow(st, item.key, pq, w, tickNow)
		}

		if pq.Balance != nil {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				ui.Text(locales.UsageBalanceLabel()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.NoWrap(true))
				kit.NumberText(kit.NumberPushed, func() string {
					return formatBalance(lookupQuotaItem(st, item.key, pq).Balance)
				}, theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), kit.NumberPushed.EaseWidth())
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

	ui.Row().Key(item.key).Style(
		s.Padding(theme.Space1, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Surface),
		s.NoShrink(true),
	).Children(func() {
		theme.VendorLogo(pq.Provider, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
		ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text), s.NoWrap(true))
		ui.Text(locales.UsageBalanceLabel()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		kit.NumberText(kit.NumberPushed, func() string {
			return formatBalance(lookupQuotaItem(st, item.key, pq).Balance)
		}, theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), kit.NumberPushed.EaseWidth())
		viewQuotaRefreshButton(st, hub, item)
		ui.Dynamic(func() {
			cur := lookupQuotaItem(st, item.key, pq)
			viewQuotaBadge(quotaCardItem{quota: cur, key: item.key}, quotaStatusBadge(cur.Status))
		})
	})
}

func viewUnavailableToggle(st *State, count int) {
	label := locales.UsageQuotaUnavailableCount(formatCount(count))
	ui.ButtonBase().Key("usage-quota-unavailable-toggle").Label(label).Style(
		s.Direction(s.Horizontal),
		s.Padding(theme.Space1, theme.Space2),
		s.Gap(theme.Space1),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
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
	ui.Column().Key("usage-quota-unavailable-list").Label(locales.UsageQuotaUnavailableCount(formatCount(len(items)))).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Surface),
	).Children(func() {
		for _, item := range items {
			pq := item.quota
			title := quotaDisplayTitle(pq)
			errMsg := strings.TrimSpace(pq.Error)
			ui.Row().Key(item.key).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				theme.VendorLogo(pq.Provider, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
				ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.Text), s.NoWrap(true), s.NoShrink(true))
				viewQuotaRefreshButton(st, hub, item)
				viewQuotaBadge(item, quotaStatusBadge(pq.Status))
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

func viewQuotaRefreshButton(st *State, hub *session.Hub, item quotaCardItem) {
	if !item.quota.Refreshable {
		return
	}
	errMsg := strings.TrimSpace(item.quota.Error)
	tip := locales.CommonRefresh()
	if errMsg != "" {
		tip += " · " + errMsg
	}
	label, busy, refresh := quotaRefreshAction(st, hub, item)
	kit.InlineRefreshButton(label, tip, busy, refresh).Key("usage-quota-refresh:" + item.key)
}

func viewQuotaBadge(item quotaCardItem, badge *quotaBadge) {
	if badge == nil {
		return
	}
	tag := kit.Tag(badge.text, badge.fg, badge.bg)
	if errMsg := strings.TrimSpace(item.quota.Error); errMsg != "" {
		tag.Tooltip(errMsg)
	}
}

func quotaRefreshAction(st *State, hub *session.Hub, item quotaCardItem) (label string, busy func() bool, refresh func()) {
	provider, title := item.quota.Provider, quotaDisplayTitle(item.quota)
	return locales.CommonRefresh() + " " + title,
		func() bool { return st.QuotaRefreshing.Get()[provider] },
		func() { st.RefreshQuota(hub, provider, title) }
}

func quotaBarColors(used float64) (barCol, textCol s.Color) {
	switch {
	case used >= 95:
		return s.Palette.Danger, s.Palette.Danger
	case used >= 85:
		return s.Palette.Warning, s.Palette.Warning
	default:
		return s.Palette.Accent, theme.AccentInk
	}
}

func viewQuotaWindowRow(st *State, itemKey string, fallback gateway.UsageProviderQuota, w gateway.UsageQuotaWindow, tickNow *ui.Signal[int64]) {
	winID := w.ID
	curWin := ui.NewMemo(func() gateway.UsageQuotaWindow {
		return lookupQuotaWindow(st, itemKey, fallback, winID, w)
	})
	displayOnly := w.UsedPercent == 0 && w.RemainingPercent == 0 && strings.TrimSpace(w.Display) != ""
	label := strings.TrimSpace(w.Label)
	if label == "" {
		label = w.ID
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Text), s.FontWeight(theme.WeightMedium), s.NoWrap(true))
			if !displayOnly && strings.TrimSpace(w.Display) != "" {
				ui.Text(func() string { return strings.TrimSpace(curWin.Get().Display) }).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0))
			}
			if w.ResetsAt != nil && *w.ResetsAt > 0 {
				ui.Text(func() string { return formatResetLabel(curWin.Get().ResetsAt, tickNow.Get()) }).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0))
			}
			ui.Spacer()
			if displayOnly {
				ui.Text(func() string { return strings.TrimSpace(curWin.Get().Display) }).Style(theme.Text(theme.TextXS), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
				return
			}
			textCol := func() s.Color {
				used, _ := quotaPercents(curWin.Get())
				_, col := quotaBarColors(used)
				return col
			}
			pctTpl := func() string {
				if st.QuotaShowLeft.Get() {
					return locales.UsageQuotaLeftPct(quotaPctSlot)
				}
				return locales.UsageQuotaUsedPct(quotaPctSlot)
			}
			prefix := func() string {
				p, _, _ := strings.Cut(pctTpl(), quotaPctSlot)
				return strings.TrimSpace(p)
			}
			suffix := func() string {
				_, sf, _ := strings.Cut(pctTpl(), quotaPctSlot)
				return strings.TrimSpace(sf)
			}
			pctText := func() string {
				used, rem := quotaPercents(curWin.Get())
				if st.QuotaShowLeft.Get() {
					return fmt.Sprintf("%.0f%%", rem)
				}
				return fmt.Sprintf("%.0f%%", used)
			}
			ui.Row().Label(func() string {
				used, rem := quotaPercents(curWin.Get())
				if st.QuotaShowLeft.Get() {
					return locales.UsageQuotaLeftPct(fmt.Sprintf("%.0f%%", rem))
				}
				return locales.UsageQuotaUsedPct(fmt.Sprintf("%.0f%%", used))
			}).Style(s.Align(s.Center), s.Gap(theme.Space1), s.NoShrink(true)).Children(func() {
				ui.Show(func() bool { return prefix() != "" }, func() {
					ui.Text(prefix).Style(theme.Text(theme.TextXS), s.FontWeight(theme.WeightMedium), s.TextColor(textCol), s.NoWrap(true)).ContentTransition(quotaLabelFade)
				})
				kit.NumberText(kit.NumberPushed, pctText, theme.Text(theme.TextXS), s.FontWeight(theme.WeightMedium), s.TextColor(textCol), kit.NumberPushed.EaseWidth())
				ui.Show(func() bool { return suffix() != "" }, func() {
					ui.Text(suffix).Style(theme.Text(theme.TextXS), s.FontWeight(theme.WeightMedium), s.TextColor(textCol), s.NoWrap(true)).ContentTransition(quotaLabelFade)
				})
			})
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
			ui.Box().Style(
				s.Width(func() s.Length {
					used, rem := quotaPercents(curWin.Get())
					pct := float32(used)
					if st.QuotaShowLeft.Get() {
						pct = float32(rem)
					}
					if pct <= 0 {
						return s.Px(0)
					}
					return s.Percent(min(max(pct, 2), 100))
				}),
				s.Height(s.Fill),
				s.Radius(theme.Radius2XS),
				s.Background(func() s.Color {
					used, _ := quotaPercents(curWin.Get())
					col, _ := quotaBarColors(used)
					return col
				}),
				ui.Animate(quotaBarTx),
			)
		})
	})
}
