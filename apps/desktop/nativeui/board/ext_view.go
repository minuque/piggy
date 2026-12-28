package board

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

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
		if bn.Dismissed {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinHeight(theme.ControlMD),
				s.Padding(0, theme.Space3, 0, theme.Space4),
				s.Align(s.Center),
				s.Justify(s.End),
			).Children(func() {
				ghostButton(locales.ExtBannerShow(len(bn.Items))).Key("ext-banner-show").OnClick(st.RestoreBanner)
			})
			return
		}
		viewBanner(st, bn)
	})
}

func viewBanner(st *State, bn Banner) {
	ui.Column().Key("ext-banner").Style(s.Width(s.Fill)).Children(func() {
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
				padV := float32(0)
				if expanded {
					align = s.Start
					padV = theme.Space2
				}
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinHeight(theme.ControlXL),
					s.Padding(padV, theme.Space3, padV, theme.Space4),
					s.Gap(theme.Space2),
					s.Align(align),
				).Children(func() {
					if i == 0 {
						theme.StaticIcon("activity", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
					} else {
						ui.Box().Style(theme.TextIcon(theme.TextMD), s.NoShrink(true))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
						for _, line := range lines {
							ui.Text(line).Style(
								theme.Text(theme.TextMD),
								s.TextColor(s.Palette.TextMuted),
								s.LineHeight(theme.LineCompact),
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
