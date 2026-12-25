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

func stoppableWork(running []session.WorkItem) []session.WorkItem {
	var out []session.WorkItem
	for _, it := range running {
		if it.CanStop {
			out = append(out, it)
		}
	}
	return out
}

func stopWork(hub *session.Hub, it session.WorkItem) {
	switch it.Kind {
	case session.WorkSubagent, session.WorkDispatch:
		hub.StopBackgroundSession(it.SessionID)
	case session.WorkTerminal:
		if hub.Hooks.StopTerminal != nil {
			hub.Hooks.StopTerminal(hub.ActiveSessionID, it.TerminalID)
		}
	case session.WorkBashTask:
		hub.StopTask(hub.ActiveSessionID, it.TaskID)
	}
}

func previewWork(hub *session.Hub, it session.WorkItem, trigger ui.Element) {
	if hub.Hooks.PreviewWork == nil {
		return
	}
	trigger.Focus()
	hub.Hooks.PreviewWork(it)
}

func viewWaitingWorkRow(hub *session.Hub, it session.WorkItem) {
	ui.Row().Key("work-waiting:"+it.Key).Style(
		s.Width(s.Fill),
		s.MinHeight(theme.ControlXL),
		s.Padding(0, theme.Space3, 0, theme.Space4),
		s.Gap(theme.Space2),
		s.Align(s.Center),
	).Children(func() {
		var open ui.Element
		open = ui.ButtonBase().Key("work-waiting-open:"+it.Key).Label(locales.TaskWaiting()+" "+it.Title+" "+it.Detail).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.MinHeight(theme.ControlXL),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Cursor(s.CursorPointer),
		).OnClick(func() { previewWork(hub, it, open) })
		open.Children(func() {
			theme.StaticIcon("message-circle-question", theme.IconMD, s.Palette.Warning).Style(theme.TextIcon(theme.TextMD))
			ui.Text(locales.TaskWaiting()).Style(
				theme.Text(theme.TextMD),
				styleStrongWeight(),
				s.TextColor(theme.TextStrong),
				s.NoShrink(true),
			)
			kit.CutTip(ui.Text(it.Title).Style(
				theme.Text(theme.TextMD),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.MaxWidth(subagentNameMaxWidth),
				s.NoShrink(true),
			))
			kit.CutTip(ui.Text(session.PlainLine(it.Detail)).Style(
				theme.Text(theme.TextMD),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
				s.Grow(1),
				s.MinWidth(0),
			))
		})
		if it.SessionID != "" {
			ui.ButtonBase().
				Key("work-waiting-confirm:"+it.Key).
				Label(locales.TaskGoConfirm()+" "+it.Title).
				Style(
					s.Padding(theme.SpaceHalf, theme.Space2),
					s.Radius(theme.RadiusSM),
					s.TextColor(s.Palette.TextMuted),
					s.Cursor(s.CursorPointer),
					s.NoShrink(true),
					s.Hover(s.TextColor(s.Palette.Text)),
				).
				OnClick(func() { hub.SelectSession(it.SessionID) }).
				Children(func() {
					ui.Text(locales.TaskGoConfirm()).Style(theme.Text(theme.TextSM))
				})
		}
	})
}

func workBarIcon(it session.WorkItem) {
	switch {
	case it.Kind == session.WorkTerminal || it.Kind == session.WorkBashTask:
		theme.StaticIcon("square-terminal", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
	case it.Model != nil && (it.Model.Provider != "" || it.Model.ID != ""):
		theme.ModelLogo(it.Model.Provider, it.Model.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
	case it.Kind == session.WorkDispatch:
		theme.StaticIcon("clipboard-check", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
	default:
		theme.StaticIcon("bot", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
	}
}

func viewNonSubagentWorkRow(hub *session.Hub, it session.WorkItem) {
	item := it
	ui.Row().Group().Style(
		s.Width(s.Fill),
		s.MinHeight(subagentRowHeight),
		s.Padding(0, theme.Space3, 0, theme.Space4),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).Children(func() {
		var btn ui.Element
		btn = ui.ButtonBase().
			Key("work-row:"+item.Key).
			Label(item.Title).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(subagentRowHeight),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Cursor(s.CursorPointer),
			).
			OnClick(func() { previewWork(hub, item, btn) })
		btn.Children(func() {
			workBarIcon(item)
			ui.Text(item.Title).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(theme.WeightMedium),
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
		if item.CanStop {
			kit.StatusAction("circle-dashed", theme.Cyan, "square", locales.ComposerStop(), s.Palette.Danger).
				Key("work-stop:" + item.Key).
				OnClick(func() { stopWork(hub, item) })
		} else {
			theme.StaticIcon("circle-dashed", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
		}
	})
}
