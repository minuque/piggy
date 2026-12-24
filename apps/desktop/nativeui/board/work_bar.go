package board

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func latestWorkDetail(running []session.WorkItem) string {
	for _, it := range running {
		if it.Detail != "" {
			return it.Detail
		}
	}
	if len(running) > 0 {
		return running[0].Title
	}
	return ""
}

func hasStoppableWork(running []session.WorkItem) bool {
	for _, it := range running {
		if it.CanStop {
			return true
		}
	}
	return false
}

func stopAllWork(hub *session.Hub, running []session.WorkItem) {
	for _, it := range running {
		if !it.CanStop {
			continue
		}
		switch it.Kind {
		case session.WorkSubagent:
			hub.StopSubagent(it.SessionID)
		case session.WorkTerminal:
			if hub.Hooks.StopTerminal != nil && it.TerminalID != "" {
				hub.Hooks.StopTerminal(hub.ActiveSessionID, it.TerminalID)
			}
		case session.WorkBashTask:
			if it.TaskID != "" {
				hub.StopTask(hub.ActiveSessionID, it.TaskID)
			}
		}
	}
}

func workBarIcon(it session.WorkItem) {
	switch {
	case it.Kind == session.WorkTerminal || it.Kind == session.WorkBashTask:
		theme.StaticIcon("square-terminal", 14, s.Palette.TextMuted)
	case it.Model != nil && (it.Model.Provider != "" || it.Model.ID != ""):
		theme.ModelLogo(it.Model.Provider, it.Model.ID, 14)
	case it.Kind == session.WorkDispatch:
		theme.StaticIcon("clipboard-check", 14, s.Palette.TextMuted)
	default:
		theme.StaticIcon("bot", 14, s.Palette.TextMuted)
	}
}

func viewNonSubagentWorkRow(bar *SubagentBar, hub *session.Hub, it session.WorkItem) {
	item := it
	canOpenTerm := item.Kind == session.WorkTerminal && item.TerminalID != "" && hub.Hooks.OpenTerminal != nil
	canOpenSes := item.Kind != session.WorkTerminal && item.SessionID != ""
	canOpen := canOpenTerm || canOpenSes
	cursor := s.CursorDefault
	if canOpen {
		cursor = s.CursorPointer
	}
	ui.Row().Group().Style(
		s.Width(s.Fill),
		s.MinHeight(subagentRowHeight),
		s.Padding(0, theme.Space3, 0, theme.Space4),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).Children(func() {
		btn := ui.ButtonBase().
			Key("work-row:"+item.Key).
			Label(item.Title).
			Disabled(!canOpen).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(subagentRowHeight),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Cursor(cursor),
			).
			OnClick(func() {
				if canOpenTerm {
					bar.Open.Set(false)
					hub.Hooks.OpenTerminal(hub.ActiveSessionID, item.TerminalID)
					return
				}
				if canOpenSes {
					bar.Open.Set(false)
					hub.SelectSession(item.SessionID)
				}
			})
		btn.Children(func() {
			workBarIcon(item)
			ui.Text(item.Title).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(500),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.NoShrink(true),
			)
			if item.Kind == session.WorkDispatch {
				ui.Text(locales.TaskKindDispatch()).Style(
					theme.Text(theme.TextSM),
					s.TextColor(s.Palette.TextMuted),
					s.NoShrink(true),
				)
			}
			if item.Detail != "" {
				kit.CutTip(ui.Text(item.Detail).Style(
					theme.Text(theme.TextMD),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
					s.MinWidth(0),
				))
			}
		})
		if item.CanStop && item.Kind == session.WorkTerminal && hub.Hooks.StopTerminal != nil {
			theme.SmallIconButton("square", locales.ComposerStop()).
				Key("work-stop:" + item.Key).
				OnClick(func() {
					hub.Hooks.StopTerminal(hub.ActiveSessionID, item.TerminalID)
				})
		}
	})
}
