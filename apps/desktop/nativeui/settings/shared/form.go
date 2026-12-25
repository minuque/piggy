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
		ui.Row().Style(s.Width(s.Fill), s.MinHeight(theme.ControlMD), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			ui.Spacer()
			if trailing != nil {
				trailing()
			}
		})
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
					ui.Box().Style(s.Width(s.Fill), s.Padding(0, theme.Space4)).Children(func() { ui.Divider() })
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
	ui.Row().Key(key).Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space4), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.MaxLines(1)))
				if showReset != nil && onReset != nil {
					ui.Show(showReset, func() {
						reset := ui.ButtonBase().Key(key+"-reset").Label(locales.CommonResetDefault()).Tooltip(locales.CommonResetDefault()).
							Style(
								s.Width(theme.ControlSM),
								s.Height(theme.ControlSM),
								s.Radius(theme.RadiusSM),
								s.Justify(s.Center),
								s.Align(s.Center),
								s.NoShrink(true),
								s.Hover(s.Background(theme.HoverBg)),
							)
						reset.Children(func() {
							theme.MutedGlyphFor(reset, "undo-2", theme.IconMD)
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
		s.Padding(theme.Space4, theme.Space3, theme.Space4, 0),
		s.Gap(theme.Space2),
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
			s.MinHeight(theme.ControlLG),
			s.Padding(theme.Space1, theme.Space7, theme.Space1, theme.Space7),
			s.Radius(theme.RadiusMD),
			s.Background(theme.SurfaceCard),
			theme.Text(theme.TextMD),
		)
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

func MoreMenuButton(key string, build func(m *ui.Menu)) {
	btn := ui.ButtonBase().Key(key).Label(locales.WorkspaceMore()).Tooltip(locales.WorkspaceMore()).Style(
		s.Width(theme.ControlMD),
		s.Height(theme.ControlMD),
		s.Radius(theme.RadiusSM),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Hover(s.Background(theme.HoverBg)),
	)
	btn.Children(func() {
		theme.StaticIconFor(btn, "ellipsis", theme.IconLG, s.Palette.TextMuted, s.Palette.Text)
	})
	btn.Menu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		build(m)
	})
}
