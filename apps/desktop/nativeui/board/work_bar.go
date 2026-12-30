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

func previewWork(hub *session.Hub, it session.WorkItem, trigger ui.Element) {
	if hub.Hooks.PreviewWork == nil {
		return
	}
	trigger.Focus()
	hub.Hooks.PreviewWork(it)
}

func workBarIcon(it session.WorkItem) {
	switch {
	case it.Kind == session.WorkTerminal || it.Kind == session.WorkBashTask:
		theme.StaticIcon("square-terminal", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
	case it.Model != nil && (it.Model.Provider != "" || it.Model.ID != ""):
		theme.ModelLogo(it.Model.Provider, it.Model.ID, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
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
			kit.CutTip(ui.Text(item.Title).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(theme.WeightMedium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
				s.MaxWidth(subagentNameMaxWidth),
				s.NoShrink(true),
			))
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
				OnClick(func() { hub.RequestStop(hub.ActiveSessionID, item) })
		} else {
			kit.Spinner(theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
		}
	})
}
