package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const queuedTextMaxLines = 8

func viewQueuedRow(ts *theme.ThemeState, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		q := row.Queued
		if q == nil {
			return
		}
		steer := q.Kind == "steer"
		label := locales.QueueFollowUpLabel(row.QueueIndex)
		labelColor := style.Palette.TextMuted
		border := theme.TooltipBorder
		if steer {
			label = locales.QueueSteerLabel()
			labelColor = theme.Cyan
			border = theme.Cyan.Alpha(0.45)
		}
		if q.Held {
			label += " · " + locales.QueueHeldLabel()
		}
		id := q.ID

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Align(style.End),
				style.Gap(6),
			).Children(func() {
				ui.Text(label).Style(style.FontSize(11.5), style.TextColor(labelColor), style.Padding(0, 2))
				ui.Column().Key("queued-bubble:"+id).Style(
					style.MaxWidth(style.Percent(85)),
					style.Padding(10, 14),
					style.Gap(6),
					style.Radius(12),
					style.BorderWidth(1),
					style.BorderStyle(style.Dashed),
					style.BorderColor(border),
				).Children(func() {
					if q.Text != "" {
						ui.Text(q.Text).Style(
							style.FontSize(func() float32 { return ts.UISize.Get() }),
							style.TextColor(style.Palette.TextMuted),
							style.MaxLines(queuedTextMaxLines),
						)
					}
					if len(q.Attachments) > 0 {
						ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
							for _, a := range q.Attachments {
								ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
									theme.StaticIcon("paperclip", 12, style.Palette.TextMuted)
									ui.Text(a.Name).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
								})
							}
						})
					}
				})
				ui.Toolbar(func() {
					if !steer {
						if row.QueueIndex > 1 {
							theme.SmallIconButton("arrow-up", locales.QueueMoveUp()).Key("qup:" + id).OnClick(func() {
								hub.MoveQueued(id, row.QueueIndex-2)
							})
						}
						if row.QueueIndex < row.QueueCount {
							theme.SmallIconButton("arrow-down", locales.QueueMoveDown()).Key("qdown:" + id).OnClick(func() {
								hub.MoveQueued(id, row.QueueIndex)
							})
						}
						if q.Text != "" {
							steerLabel := locales.ComposerSteer()
							if hub.FirstSteerableQueued() == id {
								steerLabel += " · " + kit.KeybindingText("ctrl+enter")
							}
							theme.SmallIconButton("arrow-up-to-line", steerLabel).Key("qsteer:" + id).OnClick(func() {
								hub.SteerQueued(id)
							})
						}
					}
					theme.SmallIconButton("square-pen", locales.QueuePullBack()).Key("qpull:" + id).OnClick(func() {
						hub.PullQueued(id)
					})
					theme.SmallCloseButton(locales.CommonRemove()).Key("qdel:" + id).OnClick(func() {
						hub.RemoveQueued(id)
					})
				}).Label(locales.ComposerQueueActions()).Style(style.Padding(0), style.Gap(2))
			})
		})
	})
}
