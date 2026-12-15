package theme

import (
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toastToneIcon(kind string) (string, s.Color, s.Color) {
	switch kind {
	case "success":
		return "check", s.Palette.Success, SuccessSubtle
	case "warning":
		return "triangle-alert", WarningSolid, WarningSolid.Alpha(0.12)
	case "error":
		return "circle-alert", DangerSolid, DangerSubtle
	case "info":
		return "info", Cyan, CyanSubtle
	default:
		return "bell", s.Palette.TextMuted, HoverBg
	}
}

func ToastTimeout(base time.Duration, title, desc string) time.Duration {
	n := utf8.RuneCountInString(title) + utf8.RuneCountInString(desc)
	extra := time.Duration(max(0, n-40)) * 25 * time.Millisecond
	if extra > 4*time.Second {
		extra = 4 * time.Second
	}
	return base + extra
}

var toastTx = &ui.Transition{
	Animation: ui.Animation{
		Duration: 500 * time.Millisecond,
		Ease:     ui.CubicBezier(0.25, 0.1, 0.25, 1),
	},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: 220 * time.Millisecond,
	ExitEase:     ui.EaseIn,
}

var toastShadow = s.LightDark(s.RGBA(17, 24, 39, 0.10), s.RGBA(0, 0, 0, 0.32))

func ToastViewport(ts *ThemeState, closeLabel func() string) {
	roots := map[string]ui.Element{}
	ui.ToastViewportBase(func(v ui.Element) {
		v.HitTest(func(x, y float32, _ ui.Rect) bool {
			for id, root := range roots {
				if !root.Valid() {
					delete(roots, id)
					continue
				}
				if root.Bounds().Contains(ui.Point{X: x, Y: y}) {
					return true
				}
			}
			return false
		}).Style(
			s.Position(s.Absolute),
			s.Top(54),
			s.Left(0),
			s.Right(0),
			s.Align(s.Center),
			s.Gap(8),
		)
	}, func(t ui.ToastParts) {
		roots[t.ID] = t.Root
		iconName, iconColor, iconBg := toastToneIcon(t.Type)

		t.Root.Style(
			s.MaxWidth(520),
			s.Padding(8, 10),
			s.Radius(12),
			s.Background(SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Color: toastShadow}),
			ui.Animate(toastTx),
			s.Enter(s.Opacity(0), s.Y(-10), s.Scale(0.96)),
			s.Exit(s.Opacity(0), s.Y(-6)),
		)

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(24),
				s.Height(24),
				s.Radius(8),
				s.Background(iconBg),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
			).Children(func() {
				StaticIcon(iconName, 12, iconColor)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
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
				t.ActionButton().Key("toast-action:"+t.ID).Style(
					s.Padding(6, 9),
					s.Radius(8),
					s.Cursor(s.CursorPointer),
					s.NoShrink(true),
					s.Background(s.Transparent),
					s.BorderWidth(0),
					s.Hover(s.Background(SelectedBg)),
				).Children(func() {
					ui.Text(t.Action).Style(
						s.FontSize(func() float32 { return ts.FontPx(12.5) }),
						s.TextColor(s.Palette.Accent),
						s.MaxLines(1),
					)
				})
			}
			lbl := ""
			if closeLabel != nil {
				lbl = closeLabel()
			}
			AsCloseButton(t.CloseButton().Key("toast-close:"+t.ID).Label(lbl).Style(
				s.Width(24),
				s.Height(24),
				s.Radius(8),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
			), 11)
		})
	})
}
