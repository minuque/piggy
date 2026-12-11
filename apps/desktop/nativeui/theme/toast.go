package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toastToneIcon(kind string) (string, s.Color) {
	switch kind {
	case "success":
		return "circle-check", s.Palette.Success
	case "warning":
		return "triangle-alert", WarningSolid
	case "error":
		return "circle-alert", DangerSolid
	case "info":
		return "info", Cyan
	case "update":
		return "arrow-down-circle", s.Palette.Accent
	case "update-ready":
		return "rotate-cw", s.Palette.Accent
	default:
		return "bell", s.Palette.TextMuted
	}
}

var toastTx = &ui.Transition{
	Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: 160 * time.Millisecond,
}

func ToastViewport(ts *ThemeState, closeLabel func() string) {
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(
			s.Position(s.Absolute),
			s.Top(48),
			s.Right(12),
			s.Width(332),
			s.Padding(8, 0, 0, 8),
			s.Gap(8),
		)
	}, func(t ui.ToastParts) {
		hovered := ui.NewSignal(false)
		iconName, iconColor := toastToneIcon(t.Type)
		isPrimary := t.Type == "update" || t.Type == "update-ready"

		t.Root.Style(
			s.Width(s.Fill),
			s.Padding(10, 12),
			s.Radius(10),
			s.Background(SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: TooltipShadow}),
			ui.Animate(toastTx),
			s.Enter(s.Opacity(0), s.X(24)),
			s.Exit(s.Opacity(0), s.X(24)),
		).OnHover(hovered.Set)

		ui.Row().Style(s.Width(s.Fill), s.Gap(9), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Padding(1, 0, 0, 0), s.AlignSelf(s.Start), s.NoShrink(true)).Children(func() {
				StaticIcon(iconName, 16, iconColor)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(t.Title).Style(
					s.FontSize(func() float32 { return ts.FontPx(13) }),
					s.FontWeight(500),
					s.TextColor(s.Palette.Text),
					s.MaxLines(1),
				)
				if t.Description != "" {
					ui.Text(t.Description).Style(
						s.FontSize(func() float32 { return ts.FontPx(12.5) }),
						s.TextColor(s.Palette.TextMuted),
						s.MaxLines(3),
					)
				}
			})
			if t.Action != "" {
				actAttrs := []s.Attr{
					s.Padding(4, 10),
					s.Radius(7),
					s.Cursor(s.CursorPointer),
					s.NoShrink(true),
					s.BorderWidth(1),
				}
				textCol := s.Palette.Text
				if isPrimary {
					actAttrs = append(actAttrs,
						s.Background(s.Palette.Accent),
						s.BorderColor(s.Palette.Accent),
						s.Hover(s.Background(s.Palette.AccentHover)),
					)
					textCol = s.Palette.AccentText
				} else {
					actAttrs = append(actAttrs,
						s.Background(s.Palette.Surface),
						s.BorderColor(s.Palette.Border),
						s.Hover(s.Background(HoverBg)),
					)
				}
				t.ActionButton().Key("toast-action:"+t.ID).Style(actAttrs...).Children(func() {
					ui.Text(t.Action).Style(
						s.FontSize(func() float32 { return ts.FontPx(12) }),
						s.FontWeight(500),
						s.TextColor(textCol),
						s.MaxLines(1),
					)
				})
			}
		})

		ui.Show(hovered.Get, func() {
			lbl := ""
			if closeLabel != nil {
				lbl = closeLabel()
			}
			closeBtn := t.CloseButton().Key("toast-close:"+t.ID).Label(lbl).Style(
				s.Position(s.Absolute),
				s.Top(-7),
				s.Left(-7),
				s.Width(20),
				s.Height(20),
				s.Radius(10),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Background(SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: TooltipShadow}),
				s.Hover(s.Background(HoverBg)),
			)
			closeBtn.Children(func() {
				StaticIconFor(closeBtn, "x", 11, s.Palette.TextMuted, s.Palette.Text)
			})
		})
	})
}
