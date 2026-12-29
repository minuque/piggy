package kit

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"maps"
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
		Duration: theme.MotionSlow,
		Ease:     ChatEase,
	},
	Opacity:      true,
	Pose:         true,
	Position:     true,
	ExitDuration: theme.MotionBase,
	ExitEase:     ui.EaseIn,
}

var toastCardTx = &ui.Transition{Animation: toastTx.Animation, Pose: true}

func toastRowStyle(root ui.Element, fromBottom bool) {
	if reduceMotion() {
		root.Style(
			s.Width(s.Fill),
			ui.Animate(RowFadeTx),
			s.Enter(s.Opacity(0)),
			s.Exit(s.Opacity(0)),
		)
		return
	}
	enterY := float32(-10)
	exitY := float32(-6)
	if fromBottom {
		enterY = 10
		exitY = 6
	}
	root.Style(
		s.Width(s.Fill),
		ui.Animate(toastTx),
		s.Enter(s.Opacity(0), s.Y(enterY)),
		s.Exit(s.Opacity(0), s.Y(exitY)),
	)
}

func toastCardStyle() s.Attr {
	if reduceMotion() {
		return s.Of(
			s.MaxWidth(520),
			s.Padding(theme.Space2, theme.Space3),
			theme.PopoverSurface(),
		)
	}
	return s.Of(
		s.MaxWidth(520),
		s.Padding(theme.Space2, theme.Space3),
		theme.PopoverSurface(),
		ui.Animate(toastCardTx),
		s.Enter(s.Scale(0.96)),
	)
}

func toastCardBody(ts *theme.ThemeState, id, kind, title, desc, action string, actionButton func() ui.Element, closeButton func() ui.Element) {
	iconName, iconColor := toastIcon(kind)
	ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Baseline)).Children(func() {
			theme.OnTextLine(theme.StaticIcon(iconName, theme.IconMD, iconColor), theme.TextMD)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
				CutTip(ui.Text(title).Style(
					theme.Text(theme.TextMD),
					s.FontWeight(theme.WeightMedium),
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
			theme.CopyIconButtonSized(theme.IconMD, 0, func() { clip.SetText(copyText) }).Key("toast-copy:"+id).Style(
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

func noticeIsCenter(p string) bool { return noticeAlign(p) == s.Center }

func centerLead(pos *ui.Signal[string], fallback string, lead func() float32, inWindow bool) func() float32 {
	return func() float32 {
		if inWindow || lead == nil || !noticeIsCenter(noticePosValue(pos, fallback)) {
			return 0
		}
		return lead()
	}
}

type toastOrigins struct {
	live map[string]int
}

func (o *toastOrigins) inWindow(id string) bool {
	if !modalOpen() && o.live[id] == 0 {
		return false
	}
	o.live[id]++
	ui.OnCleanup(func() {
		o.live[id]--
		if o.live[id] == 0 {
			delete(o.live, id)
		}
	})
	return true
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

func ToastViewport(ts *theme.ThemeState, pos *ui.Signal[string], topInset, lead func() float32) {
	origins := toastOrigins{live: map[string]int{}}
	ui.ToastViewportBase(func(v ui.Element) {
		v.PassThrough(true).Style(noticeAnchorStyles(pos, "top-center", topInset)...)
	}, func(t ui.ToastParts) {
		toastRowStyle(t.Root, noticeIsBottom(noticePosPeek(pos, "top-center")))
		inset := centerLead(pos, "top-center", lead, origins.inWindow(t.ID))
		t.Root.PassThrough(true).Style(
			s.PaddingLeft(inset),
			s.Align(func() s.Alignment { return noticeAlign(noticePosValue(pos, "top-center")) }),
		)

		ui.Column().Style(toastCardStyle()).Children(func() {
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

const (
	noticeWidth     float32 = 344
	noticePeek      float32 = theme.Space2
	noticeScaleStep float32 = 0.05
	noticeShown             = 3
)

var noticeTx = &ui.Transition{
	Animation: ui.Animation{
		Duration: theme.MotionSlow,
		Ease:     ChatEase,
	},
	Opacity:      true,
	Pose:         true,
	ExitDuration: theme.MotionBase,
	ExitEase:     ui.EaseIn,
}

type noticePlace struct {
	depth  int
	y      float32
	height float32
}

func placeNotices(items []ui.Toast, heights map[string]float32, expanded bool) (map[string]noticePlace, float32) {
	places := make(map[string]noticePlace, len(items))
	if len(items) == 0 {
		return places, 0
	}
	front := heights[items[len(items)-1].ID]
	if !expanded {
		for i, t := range items {
			depth := len(items) - 1 - i
			places[t.ID] = noticePlace{depth: depth, y: noticePeek * float32(min(depth, noticeShown-1)), height: front}
		}
		return places, front + noticePeek*float32(min(len(items), noticeShown)-1)
	}
	var y float32
	for i := len(items) - 1; i >= 0; i-- {
		h := heights[items[i].ID]
		places[items[i].ID] = noticePlace{depth: len(items) - 1 - i, y: y, height: h}
		y += h + theme.Space2
	}
	return places, y - theme.Space2
}

func NoticeStack(ts *theme.ThemeState, items *ui.Signal[[]ui.Toast], pos *ui.Signal[string], topInset, lead func() float32, closeLabel func() string, dismiss func(string)) {
	ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
		inset := centerLead(pos, "top-right", lead, false)
		ui.Column().Key("notice-stack").Style(noticeAnchorStyles(pos, "top-right", topInset)...).Style(
			s.PaddingLeft(inset),
		).PassThrough(true).Children(func() {
			hovered := ui.NewSignal(false)
			heights := ui.NewSignalFunc[map[string]float32](nil, nil)
			stack := ui.Box().OnHover(hovered.Set)
			expanded := func() bool { return hovered.Get() || stack.FocusWithin() }
			fromBottom := func() bool { return noticeIsBottom(noticePosValue(pos, "top-right")) }
			stack.Style(
				s.Width(noticeWidth),
				s.MaxWidth(s.Fill),
				s.Height(func() float32 {
					_, total := placeNotices(items.Get(), heights.Get(), expanded())
					return total
				}),
			)
			stack.Children(func() {
				ui.For(items, func(t ui.Toast) string { return t.ID }, func(t ui.Toast) {
					viewStackedNotice(ts, t, items, heights, expanded, fromBottom, closeLabel, dismiss)
				})
			})
		})
	})
}

func viewStackedNotice(ts *theme.ThemeState, t ui.Toast, items *ui.Signal[[]ui.Toast], heights *ui.Signal[map[string]float32], expanded, fromBottom func() bool, closeLabel func() string, dismiss func(string)) {
	id := t.ID
	var last noticePlace
	place := func() noticePlace {
		places, _ := placeNotices(items.Get(), heights.Get(), expanded())
		if p, ok := places[id]; ok {
			last = p
		}
		return last
	}
	covered := func() bool { return place().depth > 0 && !expanded() }
	edge := func(active func() bool) func() s.Length {
		return func() s.Length {
			if active() {
				return s.Px(0)
			}
			return s.Auto
		}
	}
	noticeAnim := noticeTx
	noticeEnter := s.Enter(s.Opacity(0), s.Scale(0.96))
	noticeExit := s.Exit(s.Opacity(0), s.Scale(0.96))
	if reduceMotion() {
		noticeAnim = RowFadeTx
		noticeEnter = s.Enter(s.Opacity(0))
		noticeExit = s.Exit(s.Opacity(0))
	}
	root := ui.Column().Key("notice:" + id).Role(ui.RoleStatus).Label(t.Title)
	root.Style(
		theme.PopoverSurface(),
		s.Position(s.Absolute),
		s.Left(0),
		s.Right(0),
		s.Top(edge(func() bool { return !fromBottom() })),
		s.Bottom(edge(fromBottom)),
		s.Height(func() s.Length {
			if p := place(); covered() && p.height > 0 {
				return s.Px(p.height)
			}
			return s.Auto
		}),
		s.Dynamic(func() s.Attr {
			p := place()
			y, originY := p.y, float32(1)
			if fromBottom() {
				y, originY = -y, 0
			}
			scale, opacity := float32(1), float32(1)
			if covered() {
				scale -= noticeScaleStep * float32(min(p.depth, noticeShown-1))
				if p.depth >= noticeShown {
					opacity = 0
				}
			}
			return s.Of(s.Origin(0.5, originY), s.Y(y), s.Scale(scale), s.Opacity(opacity))
		}),
		ui.Animate(noticeAnim),
		noticeEnter,
		noticeExit,
	)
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
		content := ui.Column().Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Padding(theme.Space2, theme.Space3),
			s.Opacity(func() float32 {
				if covered() {
					return 0
				}
				return 1
			}),
			ui.Animate(noticeTx),
		)
		content.Children(func() {
			toastCardBody(ts, t.ID, t.Type, t.Title, t.Description, t.Action, actionButton, closeButton)
		})
		size := content.Size()
		ui.Effect(func() {
			h := size.Get().Height
			if h <= 0 {
				return
			}
			h += 2
			if heights.Peek()[id] == h {
				return
			}
			next := maps.Clone(heights.Peek())
			if next == nil {
				next = map[string]float32{}
			}
			next[id] = h
			heights.Set(next)
		})
	})
}
