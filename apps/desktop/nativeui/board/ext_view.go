package board

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func dockSlot(ts *theme.ThemeState, body func()) {
	kit.DockNoticeSlot(ts, body)
}

func ghostButton(label string) ui.Element {
	return ui.Button(label).KeepFocus().Style(
		s.Padding(theme.SpaceHalf, theme.Space2),
		s.Radius(theme.RadiusXS),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		theme.Text(theme.TextSM),
		s.TextColor(s.Palette.TextMuted),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
	)
}

func ViewExtensionStatus(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		bn := st.Banner.Get()
		if len(bn.Items) == 0 {
			return
		}
		dockSlot(ts, func() {
			if bn.Dismissed {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					ghostButton(locales.ExtBannerShow(len(bn.Items))).Key("ext-banner-show").OnClick(st.RestoreBanner)
				})
				return
			}
			viewBanner(st, bn)
		})
	})
}

func viewBanner(st *State, bn Banner) {
	ui.Column().Key("ext-banner").Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space2, theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusMD),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Hover(s.BorderColor(s.Palette.Border)),
	).Children(func() {
		ui.DynamicOn(st.BannerExpanded.Get, func(expanded bool) {
			multi := len(bn.Items) > 1
			expanded = expanded && multi
			rows := [][]string{{BannerSummary(bn.Items)}}
			if expanded {
				rows = rows[:0]
				for _, it := range bn.Items {
					rows = append(rows, it.Lines)
				}
			}
			for i, lines := range rows {
				if i > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.BorderSubtle))
				}
				align := s.Center
				if expanded {
					align = s.Start
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(align)).Children(func() {
					if i == 0 {
						theme.StaticIcon("activity", 14, theme.Cyan)
					} else {
						ui.Box().Style(s.Width(14), s.NoShrink(true))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
						for _, line := range lines {
							ui.Text(line).Style(
								theme.Text(theme.TextSM),
								s.TextColor(s.Palette.TextMuted),
								s.SingleLine(!expanded),
								s.MinWidth(0),
							)
						}
					})
					if i > 0 {
						return
					}
					ui.Row().Style(s.Gap(theme.SpaceHalf), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						if multi {
							label := locales.ExtBannerItems(len(bn.Items))
							if expanded {
								label = locales.ExtBannerCollapse()
							}
							ghostButton(label).Key("ext-banner-toggle").OnClick(func() {
								st.BannerExpanded.Update(func(v bool) bool { return !v })
							})
						}
						theme.SmallCloseButton(locales.ExtBannerClose()).Key("ext-banner-close").KeepFocus().OnClick(st.DismissBanner)
					})
				})
			}
		})
	})
}
