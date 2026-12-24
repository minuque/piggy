package kit

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type NoticeTone int

const (
	NoticeDanger NoticeTone = iota
	NoticeWarning
	NoticeInfo
)

type DockNotice struct {
	Tone        NoticeTone
	Icon        string
	Title       string
	Message     string
	ActionLabel string
	ActionKey   string
	ActionBusy  bool
	OnAction    func()
}

type NoticeSource func() (DockNotice, bool)

var (
	trayMu    sync.Mutex
	trayDepth = map[*ui.Context]int{}
)

func WithTray(body func()) {
	c := ui.Current()
	trayMu.Lock()
	trayDepth[c]++
	trayMu.Unlock()
	defer func() {
		trayMu.Lock()
		trayDepth[c]--
		if trayDepth[c] <= 0 {
			delete(trayDepth, c)
		}
		trayMu.Unlock()
	}()
	body()
}

func inTray() bool {
	c := ui.Current()
	trayMu.Lock()
	n := trayDepth[c]
	trayMu.Unlock()
	return n > 0
}

func noticeToneColor(tone NoticeTone) s.Color {
	switch tone {
	case NoticeWarning:
		return s.Palette.Warning
	case NoticeInfo:
		return theme.Cyan
	default:
		return s.Palette.Danger
	}
}

func DockNoticeSlot(ts *theme.ThemeState, body func()) {
	if inTray() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(theme.Space1, theme.Space2),
		).Children(body)
		return
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.Justify(s.Center),
		s.Padding(0, 24-theme.ScrollTrack, theme.Space2, 24-theme.ScrollTrack),
		DockRevealMotion(),
	).Children(func() {
		ui.Column().Style(s.MaxWidth(ts.ChatWidthLength), s.Width(s.Fill)).Children(body)
	})
}

func dockNoticeRow(n DockNotice) {
	color := noticeToneColor(n.Tone)
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space2, theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.BorderWidth(1),
		s.BorderColor(color.Alpha(0.35)),
	).Children(func() {
		theme.StaticIcon(n.Icon, 14, color)
		ui.Text(n.Message).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0))
		SecondaryButton(n.ActionLabel).Key(n.ActionKey).Disabled(n.ActionBusy).OnClick(n.OnAction)
	})
}

func TrayNoticeRow(n DockNotice) {
	color := noticeToneColor(n.Tone)
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinHeight(theme.ControlXL),
		s.Padding(0, theme.Space3, 0, theme.Space4),
		s.Gap(theme.Space2),
		s.Align(s.Center),
	).Children(func() {
		theme.StaticIcon(n.Icon, 14, color)
		if n.Title != "" {
			ui.Text(n.Title).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(500),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.NoShrink(true),
			)
			ui.Text(n.Message).Style(
				theme.Text(theme.TextMD),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
				s.Grow(1),
				s.MinWidth(0),
			)
		} else {
			ui.Text(n.Message).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(500),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.Grow(1),
				s.MinWidth(0),
			)
		}
		if n.ActionLabel != "" {
			btn := ui.ButtonBase().Key(n.ActionKey).Label(n.ActionLabel).Disabled(n.ActionBusy).KeepFocus().
				Style(
					s.Height(theme.ControlSM),
					s.Padding(0, theme.Space2),
					s.Radius(theme.RadiusSM),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
					s.TextColor(s.Palette.TextMuted),
					s.Cursor(func() s.CursorShape {
						if n.ActionBusy {
							return s.CursorDefault
						}
						return s.CursorPointer
					}),
					s.Hover(s.Background(theme.HoverBg), s.TextColor(s.Palette.Text)),
				).OnClick(func() {
				if !n.ActionBusy && n.OnAction != nil {
					n.OnAction()
				}
			})
			btn.Children(func() {
				ui.Text(n.ActionLabel).Style(theme.Text(theme.TextSM), s.SingleLine(true))
			})
		}
	})
}

func TrayNoticeList(sources ...NoticeSource) {
	for i, source := range sources {
		idx := i
		ui.Dynamic(func() {
			n, ok := source()
			if !ok {
				return
			}
			hasPrev := func() bool {
				for j := range idx {
					if _, shown := sources[j](); shown {
						return true
					}
				}
				return false
			}
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Show(hasPrev, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.BorderSubtle))
				})
				TrayNoticeRow(n)
			})
		})
	}
}

func DockNoticeList(ts *theme.ThemeState, sources ...NoticeSource) {
	for _, source := range sources {
		ui.Dynamic(func() {
			n, ok := source()
			if !ok {
				return
			}
			DockNoticeSlot(ts, func() {
				dockNoticeRow(n)
			})
		})
	}
}
