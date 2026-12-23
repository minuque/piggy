package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const noticeTop float32 = 54

func toastIcon(kind string) (string, s.Color) {
	switch kind {
	case "success":
		return StateIcon("unread")
	case "waiting", "error":
		return StateIcon(kind)
	case "warning":
		return "triangle-alert", s.Palette.Warning
	case "info":
		return "info", theme.Cyan
	default:
		return "bell", s.Palette.TextMuted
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
	ExitDuration: theme.MotionBase,
	ExitEase:     ui.EaseIn,
}

func toastCardStyle(root ui.Element, fromBottom bool) {
	enterY := float32(-10)
	exitY := float32(-6)
	if fromBottom {
		enterY = 10
		exitY = 6
	}
	root.Style(
		s.MaxWidth(520),
		s.Padding(theme.Space2, theme.Space3),
		theme.PopoverSurface(),
		ui.Animate(toastTx),
		s.Enter(s.Opacity(0), s.Y(enterY), s.Scale(0.96)),
		s.Exit(s.Opacity(0), s.Y(exitY)),
	)
}

func toastCardBody(ts *theme.ThemeState, id, kind, title, desc, action string, actionButton func() ui.Element, closeButton func() ui.Element) {
	iconName, iconColor := toastIcon(kind)
	ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		theme.StaticIcon(iconName, 16, iconColor)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
			CutTip(ui.Text(title).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(500),
				s.TextColor(s.Palette.Text),
				s.MaxLines(2),
			))
			if desc != "" {
				CutTip(ui.Text(desc).Style(
					theme.Text(theme.TextMD),
					s.TextColor(s.Palette.TextMuted),
					s.MaxLines(3),
				))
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
				s.Width(theme.ControlSM),
				s.Height(theme.ControlSM),
				s.Radius(theme.RadiusMD),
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
			s.Radius(theme.RadiusLG),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(theme.ShadowTooltip),
		)
	}
}

func noticePosValue(pos *ui.Signal[string], fallback string) string {
	if pos != nil {
		if v := pos.Get(); v != "" {
			return v
		}
	}
	return fallback
}

func noticePosPeek(pos *ui.Signal[string], fallback string) string {
	if pos != nil {
		if v := pos.Peek(); v != "" {
			return v
		}
	}
	return fallback
}

func noticeIsBottom(p string) bool {
	return p == "bottom-left" || p == "bottom-center" || p == "bottom-right"
}

func noticeAlign(p string) s.Alignment {
	switch p {
	case "top-left", "bottom-left":
		return s.Start
	case "top-right", "bottom-right":
		return s.End
	default:
		return s.Center
	}
}

func noticeAnchorStyles(pos *ui.Signal[string], fallback string, topInset func() float32) []s.Attr {
	return []s.Attr{
		s.Position(s.Absolute),
		s.Top(func() s.Length {
			if noticeIsBottom(noticePosValue(pos, fallback)) {
				return s.Auto
			}
			if topInset != nil {
				return s.Px(noticeTop + topInset())
			}
			return s.Px(noticeTop)
		}),
		s.Bottom(func() s.Length {
			if noticeIsBottom(noticePosValue(pos, fallback)) {
				return s.Px(theme.Space3)
			}
			return s.Auto
		}),
		s.Left(theme.Space3),
		s.Right(theme.Space3),
		s.Align(func() s.Alignment {
			return noticeAlign(noticePosValue(pos, fallback))
		}),
		s.Gap(theme.Space2),
	}
}

func ToastViewport(ts *theme.ThemeState, pos *ui.Signal[string], topInset func() float32) {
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
		}).Style(noticeAnchorStyles(pos, "top-center", topInset)...)
	}, func(t ui.ToastParts) {
		roots[t.ID] = t.Root
		toastCardStyle(t.Root, noticeIsBottom(noticePosPeek(pos, "top-center")))

		root := t.Root
		root.Children(func() {
			var actionButton func() ui.Element
			if t.Action != "" {
				actionButton = func() ui.Element {
					return t.ActionButton().Key("toast-action:" + t.ID)
				}
			}
			toastCardBody(ts, t.ID, t.Type, t.Title, t.Description, t.Action, actionButton, nil)
		})
	})
}

func NoticeStack(ts *theme.ThemeState, items *ui.Signal[[]ui.Toast], pos *ui.Signal[string], topInset func() float32, closeLabel func() string, dismiss func(string)) {
	roots := map[string]ui.Element{}
	ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
		ui.Column().Key("notice-stack").Style(noticeAnchorStyles(pos, "top-right", topInset)...).HitTest(func(x, y float32, _ ui.Rect) bool {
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
				toastCardStyle(root, noticeIsBottom(noticePosPeek(pos, "top-right")))
				root.Style(s.Width(344))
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
