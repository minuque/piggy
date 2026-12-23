package usage

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewQuotasSection(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		q := st.Quotas.Get()
		if q == nil || len(q.Quotas) == 0 {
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
				ui.Text(locales.UsageQuotasTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(600), s.NoWrap(true))
				ui.Spacer()
				viewSegmented(modeSel, "usage-quota-mode", []string{
					locales.UsageQuotaUsed(),
					locales.UsageQuotaLeft(),
				}, theme.ControlSM, theme.TextXS)
				theme.SmallIconButton("rotate-cw", locales.CommonRefresh()).
					Key("usage-quota-refresh").
					Disabled(st.QuotasLoading.Get).
					OnClick(func() {
						st.LoadQuotas(hub, true)
					})
			})

			ui.Box().Style(
				s.Width(s.Fill),
				s.Columns(s.Repeat(3, s.Fr(1))),
				s.Gap(theme.Space3),
				s.Align(s.Stretch),
			).Children(func() {
				nowMs := time.Now().UnixMilli()
				seen := make(map[string]int, len(q.Quotas))
				for _, pq := range q.Quotas {
					n := seen[pq.Provider]
					seen[pq.Provider] = n + 1
					cardKey := "usage-quota:" + pq.Provider
					if n > 0 {
						cardKey = fmt.Sprintf("usage-quota:%s:%d", pq.Provider, n)
					}
					viewQuotaCard(st, pq, cardKey, nowMs)
				}
			})
		})
	})
}

func viewQuotaCard(st *State, pq gateway.UsageProviderQuota, cardKey string, nowMs int64) {
	title := strings.TrimSpace(pq.Label)
	if title == "" {
		if name := theme.VendorDisplayName(pq.Provider); name != "" {
			title = name
		} else {
			title = pq.Provider
		}
	}

	ui.Column().Key(cardKey).Style(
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
			theme.VendorLogo(pq.Provider, 16)
			ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(600), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			viewQuotaStatusBadge(pq.Status, pq.Error)
		})

		if len(pq.Windows) > 0 {
			for _, w := range pq.Windows {
				viewQuotaWindowRow(st, w, nowMs)
			}
		}

		if pq.Balance != nil {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				ui.Text(locales.UsageBalanceLabel()).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.NoWrap(true))
				ui.Text(formatBalance(pq.Balance)).Style(theme.Text(theme.TextXL), s.FontWeight(600), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
			})
		}

		if len(pq.Windows) == 0 && pq.Balance == nil && strings.TrimSpace(pq.Error) != "" {
			ui.Text(pq.Error).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Danger), s.MaxLines(2)).Tooltip(pq.Error)
		}
	})
}

func viewQuotaStatusBadge(status, errMsg string) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "rate_limited", "limited":
		viewBadge(locales.UsageQuotaStatusLimited(), s.Palette.Warning, theme.WarningSubtle)
	case "stale":
		viewBadge(locales.UsageQuotaStatusStale(), s.Palette.Warning, theme.WarningSubtle)
	case "error":
		b := ui.Box().Tooltip(errMsg).Style(
			s.NoShrink(true),
			s.Padding(theme.SpaceHalf, theme.Space2),
			s.Radius(theme.RadiusXS),
			s.Background(theme.DangerSubtle),
		)
		b.Children(func() {
			ui.Text(locales.UsageQuotaStatusError()).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(s.Palette.Danger), s.NoWrap(true))
		})
	}
}

func viewQuotaWindowRow(st *State, w gateway.UsageQuotaWindow, nowMs int64) {
	display := strings.TrimSpace(w.Display)
	displayOnly := w.UsedPercent == 0 && w.RemainingPercent == 0 && display != ""
	used, rem := quotaPercents(w)
	barCol := s.Palette.Accent
	switch {
	case used >= 95:
		barCol = s.Palette.Danger
	case used >= 85:
		barCol = s.Palette.Warning
	}
	label := strings.TrimSpace(w.Label)
	if label == "" {
		label = w.ID
	}
	resetText := formatResetLabel(w.ResetsAt, nowMs)

	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
			ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Text), s.FontWeight(500), s.NoWrap(true))
			if !displayOnly && display != "" {
				ui.Text(display).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0))
			}
			if resetText != "" {
				ui.Text(resetText).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true), s.MinWidth(0))
			}
			ui.Spacer()
			if displayOnly {
				ui.Text(display).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(s.Palette.Text), s.FontFeatures("tnum"), s.NoWrap(true))
				return
			}
			ui.Text(func() string {
				if st.QuotaShowLeft.Get() {
					return locales.UsageQuotaLeftPct(fmt.Sprintf("%.0f%%", rem))
				}
				return locales.UsageQuotaUsedPct(fmt.Sprintf("%.0f%%", used))
			}).Style(theme.Text(theme.TextXS), s.FontWeight(500), s.TextColor(barCol), s.FontFeatures("tnum"), s.NoWrap(true))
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
