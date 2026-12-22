package kit

import (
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
	Message     string
	ActionLabel string
	ActionKey   string
	ActionBusy  bool
	OnAction    func()
	AltLabel    string
	AltKey      string
	OnAlt       func()
}

type NoticeSource func() (DockNotice, bool)

func noticeToneColor(tone NoticeTone) s.Color {
	switch tone {
	case NoticeWarning:
		return theme.WarningSolid
	case NoticeInfo:
		return theme.Cyan
	default:
		return theme.DangerSolid
	}
}

func DockNoticeSlot(ts *theme.ThemeState, body func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Justify(s.Center),
		s.Padding(0, 24-theme.ScrollTrack, 6, 24-theme.ScrollTrack),
	).Children(func() {
		ui.Column().Style(s.MaxWidth(ts.ChatWidthLength), s.Width(s.Fill)).Children(body)
	})
}

func dockNoticeRow(n DockNotice) {
	color := noticeToneColor(n.Tone)
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(6, 6, 6, 12),
		s.Gap(8),
		s.Align(s.Center),
		s.Radius(8),
		s.BorderWidth(1),
		s.BorderColor(color.Alpha(0.35)),
	).Children(func() {
		theme.StaticIcon(n.Icon, 14, color)
		ui.Text(n.Message).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0))
		if n.AltLabel != "" {
			SecondaryButton(n.AltLabel).Key(n.AltKey).OnClick(n.OnAlt)
		}
		SecondaryButton(n.ActionLabel).Key(n.ActionKey).Disabled(n.ActionBusy).OnClick(n.OnAction)
	})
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
