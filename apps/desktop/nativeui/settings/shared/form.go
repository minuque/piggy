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
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(26), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			if trailing != nil {
				trailing()
			}
		})
		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(10),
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
					ui.Box().Style(s.Width(s.Fill), s.Padding(0, 18)).Children(func() { ui.Divider() })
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
	ui.Row().Key(key).Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(title).Style(s.FontSize(13.5), s.FontWeight(500), s.MaxLines(1)))
				if showReset != nil && onReset != nil {
					ui.Show(showReset, func() {
						reset := ui.ButtonBase().Key(key+"-reset").Label(locales.CommonResetDefault()).Tooltip(locales.CommonResetDefault()).
							Style(
								s.Width(22),
								s.Height(22),
								s.Radius(6),
								s.Justify(s.Center),
								s.Align(s.Center),
								s.NoShrink(true),
								s.Hover(s.Background(theme.HoverBg)),
							)
						reset.Children(func() {
							theme.MutedGlyphFor(reset, "undo-2", 14)
						})
						reset.OnClick(onReset)
					})
				}
			})
			if desc != "" {
				ui.Text(desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
			}
		})
		if control != nil {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(control)
		}
	})
}

func RailColumn(key, label string) ui.Element {
	return ui.Column().Key(key).Label(label).Style(
		s.Width(220),
		s.Height(s.Fill),
		s.Padding(16, 12, 16, 0),
		s.Gap(6),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(theme.BorderSubtle),
		s.NoShrink(true),
	)
}

func RailSearchField(sig *ui.Signal[string], placeholder, key string) {
	ui.SearchField(sig).
		Placeholder(placeholder).
		Key(key).
		Label(placeholder).
		Style(
			s.Width(s.Fill),
			s.MinHeight(30),
			s.Padding(4, 26, 4, 28),
			s.Radius(8),
			s.Background(theme.SurfaceCard),
			s.FontSize(12.5),
		)
}

func RailFooter(children func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(6, 0),
		s.Gap(6),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(children)
}

func MoreMenuButton(key string, build func(m *ui.Menu)) {
	btn := ui.ButtonBase().Key(key).Label(locales.WorkspaceMore()).Tooltip(locales.WorkspaceMore()).Style(
		s.Width(28),
		s.Height(28),
		s.Radius(7),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg)),
	)
	btn.Children(func() {
		theme.StaticIconFor(btn, "ellipsis", 16, s.Palette.TextMuted, s.Palette.Text)
	})
	btn.Menu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		build(m)
	})
}
