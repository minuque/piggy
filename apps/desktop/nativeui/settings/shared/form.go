package shared

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func Group(title string, trailing func(), rows []func(), empty string) {
	GroupWithEmpty(title, trailing, rows, func() {
		kit.EmptyState(kit.EmptyStateSpec{
			Size:  kit.EmptyRow,
			Kind:  kit.EmptyFirstUse,
			Title: empty,
		})
	})
}

func GroupWithEmpty(title string, trailing func(), rows []func(), emptyFn func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		if title != "" || trailing != nil {
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(theme.ControlMD), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted))
				ui.Spacer()
				if trailing != nil {
					trailing()
				}
			})
		}
		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(theme.RadiusLG),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			if len(rows) == 0 {
				if emptyFn != nil {
					emptyFn()
				}
				return
			}
			for i, r := range rows {
				if i > 0 {
					ui.Divider()
				}
				r()
			}
		})
	})
}

func Row(key, title, desc string, control func()) {
	RowWithReset(key, title, desc, nil, nil, control)
}

func RowWithReset(key, title, desc string, showReset func() bool, onReset func(), control func()) {
	row := ui.Row().Key(key).Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space4), s.Align(s.Center))
	Revealable(row, key)
	row.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.MaxLines(1)))
				if showReset != nil && onReset != nil {
					ui.Show(showReset, func() {
						reset := kit.SquareButton(locales.CommonResetDefault(), theme.ControlSM).Key(key + "-reset")
						reset.Children(func() {
							theme.MutedGlyphFor(reset, "undo-2", theme.IconLG)
						})
						reset.OnClick(onReset)
					})
				}
			})
			if desc != "" {
				ui.Text(desc).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
		})
		if control != nil {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(control)
		}
	})
}

func RailColumn(key, label string) ui.Element {
	return ui.Column().Key(key).Label(label).Style(
		s.Width(220),
		s.Height(s.Fill),
		s.Padding(paneInsetY, theme.Space3, paneInsetY, 0),
		s.Gap(theme.Space2),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(theme.BorderSubtle),
		s.NoShrink(true),
	)
}

func RailScroll(key string, children func()) {
	ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Margin(0, -theme.Space2, 0, 0)).Children(func() {
		ui.ScrollView().Key(key).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, theme.Space2, 0, 0)).Children(children)
	})
}

func RailFooter(children func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, 0),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(children)
}

func RailAddButton(key, label string, active func() bool, onClick func()) {
	RailFooter(func() {
		btn := kit.SecondaryButton("").Key(key).Label(label).Style(
			s.Grow(1),
			s.Background(func() s.Color {
				if active() {
					return theme.SelectedBg
				}
				return theme.FieldBg
			}),
		).OnClick(onClick)
		btn.Children(func() {
			theme.StaticIcon("plus", theme.IconMD, s.Palette.Text).Style(theme.ListIcon())
			ui.Text(label).Style(s.SingleLine(true))
		})
	})
}

func MoreMenuButton(key string, build func(m *ui.Menu)) {
	btn := kit.SquareButton(locales.WorkspaceMore(), theme.ControlMD).Key(key)
	btn.Children(func() {
		theme.MutedGlyphFor(btn, "more-horizontal", theme.IconLG)
	})
	btn.Menu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		build(m)
	})
}
