package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func toastToneIcon(kind string) (string, s.Color, s.Color) {
	switch kind {
	case "success":
		return "check", s.Palette.Success, theme.SuccessSubtle
	case "warning":
		return "triangle-alert", theme.WarningSolid, theme.WarningSolid.Alpha(0.12)
	case "error":
		return "circle-alert", theme.DangerSolid, theme.DangerSubtle
	case "info":
		return "info", theme.Cyan, theme.CyanSubtle
	default:
		return "bell", s.Palette.TextMuted, theme.HoverBg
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

func toastCardStyle(root ui.Element) {
	root.Style(
		s.MaxWidth(520),
		s.Padding(8, 10),
		s.Radius(12),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Color: toastShadow}),
		ui.Animate(toastTx),
		s.Enter(s.Opacity(0), s.Y(-10), s.Scale(0.96)),
		s.Exit(s.Opacity(0), s.Y(-6)),
	)
}

func toastCardBody(ts *theme.ThemeState, id, kind, title, desc, action string, actionButton func() ui.Element, closeButton func() ui.Element) {
	iconName, iconColor, iconBg := toastToneIcon(kind)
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
			theme.StaticIcon(iconName, 12, iconColor)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(func() float32 { return ts.FontPx(13) }),
				s.FontWeight(500),
				s.TextColor(s.Palette.Text),
				s.MaxLines(1),
			)
			if desc != "" {
				ui.Text(desc).Style(
					s.FontSize(func() float32 { return ts.FontPx(12.5) }),
					s.TextColor(s.Palette.TextMuted),
					s.MaxLines(3),
				)
			}
		})
		if action != "" && actionButton != nil {
			actionButton().Style(buttonMaterial(ui.Current(), ButtonPrimary, ButtonSmall)...).Style(s.NoShrink(true)).Children(func() {
				ui.Text(action).Style(s.MaxLines(1))
			})
		}
		if kind == "error" {
			copyText := title
			if desc != "" {
				copyText += "\n" + desc
			}
			clip := ui.Current().Clipboard()
			theme.CopyIconButtonSized(12, 0, func() { clip.SetText(copyText) }).Key("toast-copy:"+id).Style(
				s.Width(24),
				s.Height(24),
				s.Radius(8),
				s.Justify(s.Center),
				s.Align(s.Center),
				s.NoShrink(true),
				s.Hover(s.Background(theme.SelectedBg)),
			)
		}
	})
	if closeButton != nil {
		closeButton().Style(
			s.Position(s.Absolute),
			s.Top(-7),
			s.Right(-7),
			s.Width(20),
			s.Height(20),
			s.Radius(10),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: toastShadow}),
		)
	}
}

func ToastViewport(ts *theme.ThemeState, closeLabel func() string) {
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
		toastCardStyle(t.Root)

		root := t.Root
		root.Children(func() {
			var actionButton func() ui.Element
			if t.Action != "" {
				actionButton = func() ui.Element {
					return t.ActionButton().Key("toast-action:" + t.ID)
				}
			}
			closeButton := func() ui.Element {
				lbl := ""
				if closeLabel != nil {
					lbl = closeLabel()
				}
				return theme.AsCloseButton(t.CloseButton().Key("toast-close:"+t.ID).Label(lbl), 10)
			}
			toastCardBody(ts, t.ID, t.Type, t.Title, t.Description, t.Action, actionButton, closeButton)
		})
	})
}

func NoticeStack(ts *theme.ThemeState, items *ui.Signal[[]ui.Toast], closeLabel func() string, dismiss func(string)) {
	roots := map[string]ui.Element{}
	ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
		ui.Column().Key("notice-stack").Style(
			s.Position(s.Absolute),
			s.Top(54),
			s.Right(12),
			s.Width(344),
			s.Gap(8),
		).HitTest(func(x, y float32, _ ui.Rect) bool {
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
		}).Children(func() {
			ui.For(items, func(t ui.Toast) string { return t.ID }, func(t ui.Toast) {
				id := t.ID
				root := ui.Column().Key("notice:" + id).Role(ui.RoleStatus).Label(t.Title)
				roots[id] = root
				toastCardStyle(root)
				root.Style(s.Width(s.Fill))
				root.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 && dismiss != nil {
						dismiss(id)
						return true
					}
					return false
				})
				root.Children(func() {
					var actionButton func() ui.Element
					if t.Action != "" {
						actionButton = func() ui.Element {
							return ui.ButtonBase().Key("notice-action:" + id).Label(t.Action).OnClick(func() {
								if dismiss != nil {
									dismiss(id)
								}
								if t.OnAction != nil {
									t.OnAction()
								}
							})
						}
					}
					closeButton := func() ui.Element {
						lbl := ""
						if closeLabel != nil {
							lbl = closeLabel()
						}
						return theme.AsCloseButton(ui.ButtonBase().Key("notice-close:"+id).Label(lbl).OnClick(func() {
							if dismiss != nil {
								dismiss(id)
							}
						}), 10)
					}
					toastCardBody(ts, t.ID, t.Type, t.Title, t.Description, t.Action, actionButton, closeButton)
				})
			})
		})
	})
}
