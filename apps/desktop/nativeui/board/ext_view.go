package board

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func ViewNotices(st *State, hub *session.Hub, register theme.NoticeRegister) {
	viewUnfinishedTurn(st, hub, register)
	viewExtensionsOutdated(st, hub, register)
	viewExtensionStatus(st, register)
}

func ghostButton(label string) ui.Element {
	return ui.Button(label).KeepFocus().Style(
		s.Padding(2, 6),
		s.Radius(5),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
	)
}

func noticeRoot(key, label string, register theme.NoticeRegister) ui.Element {
	root := ui.Column().Key(key).Role(ui.RoleStatus).Label(label)
	theme.NoticeCard(root)
	root.Style(s.Width(s.Fill))
	if register != nil {
		register(key, root)
	}
	return root
}

func viewExtensionsOutdated(st *State, hub *session.Hub, register theme.NoticeRegister) {
	ui.Dynamic(func() {
		o := st.Outdated.Get()
		if !o.Show {
			return
		}
		text := locales.ExtOutdatedNotice()
		if o.Busy {
			text = locales.ExtOutdatedStreaming()
		}
		root := noticeRoot("notice:ext-outdated", text, register)
		root.Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				theme.NoticeIcon("warning")
				ui.Text(text).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0))
				theme.SecondaryButton(locales.ExtReloadNow()).Key("ext-reload").Disabled(o.Busy).OnClick(func() {
					if !st.Outdated.Peek().Busy {
						hub.ReloadSession(hub.ActiveSessionID)
					}
				})
			})
		})
	})
}

func viewExtensionStatus(st *State, register theme.NoticeRegister) {
	ui.Dynamic(func() {
		bn := st.Banner.Get()
		if len(bn.Items) == 0 {
			return
		}
		if bn.Dismissed {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				ghostButton(locales.ExtBannerShow(len(bn.Items))).Key("ext-banner-show").OnClick(st.RestoreBanner)
			})
			return
		}
		viewBanner(st, bn, register)
	})
}

func viewBanner(st *State, bn Banner, register theme.NoticeRegister) {
	root := noticeRoot("ext-banner", BannerSummary(bn.Items), register)
	root.Style(s.Gap(6))
	root.Children(func() {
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
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(align)).Children(func() {
					if i == 0 {
						theme.StaticIcon("activity", 14, theme.Cyan)
					} else {
						ui.Box().Style(s.Width(14), s.NoShrink(true))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						for _, line := range lines {
							ui.Text(line).Style(
								s.FontSize(12),
								s.TextColor(s.Palette.TextMuted),
								s.SingleLine(!expanded),
								s.MinWidth(0),
							)
						}
					})
					if i > 0 {
						return
					}
					ui.Row().Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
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
