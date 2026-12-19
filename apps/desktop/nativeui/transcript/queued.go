package transcript

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const queuedTextMaxLines = 8

type queueDrag struct {
	id    string
	index int
}

func queueDropIndex(from, target int, after bool) (int, bool) {
	pos := target - 1
	if after {
		pos = target
	}
	if pos > from-1 {
		pos--
	}
	return pos, pos != from-1
}

func viewQueuedRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	dropSide := ui.NewSignal(0)
	dragging := ui.NewSignal(false)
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
		hoverBorder := style.Palette.TextMuted
		if steer {
			label = locales.QueueSteerLabel()
			labelColor = theme.Cyan
			border = theme.Cyan.Alpha(0.45)
			hoverBorder = theme.Cyan
		}
		if q.Held {
			label += " · " + locales.QueueHeldLabel()
		}
		id := q.ID
		sortable := !steer && row.QueueCount > 1

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			col := ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Align(style.End),
				style.Gap(6),
				style.Opacity(func() float32 {
					if dragging.Get() {
						return 0.4
					}
					return 1
				}),
			)
			var bubble ui.Element
			if sortable {
				col.OnDragMove(func(d queueDrag, at ui.Point) {
					if d.id == id {
						dropSide.Set(0)
						return
					}
					r := bubble.Bounds()
					after := at.Y > r.Y+r.H/2
					if _, ok := queueDropIndex(d.index, row.QueueIndex, after); !ok {
						dropSide.Set(0)
						return
					}
					if after {
						dropSide.Set(1)
					} else {
						dropSide.Set(-1)
					}
				}).OnDragOver(func(_ queueDrag, over bool) {
					if !over {
						dropSide.Set(0)
					}
				}).OnDrop(func(d queueDrag, _ ui.Point) {
					after := dropSide.Peek() > 0
					dropSide.Set(0)
					if d.id == id {
						return
					}
					if to, ok := queueDropIndex(d.index, row.QueueIndex, after); ok {
						hub.MoveQueued(d.id, to)
					}
				})
			}
			col.Children(func() {
				ui.Text(label).Style(style.FontSize(11.5), style.TextColor(labelColor), style.Padding(0, 2))
				bubble = ui.Column().Key("queued-bubble:"+id).Style(
					style.MaxWidth(style.Percent(85)),
					style.Padding(10, 14),
					style.Gap(6),
					style.Radius(12),
					style.BorderWidth(1),
					style.BorderStyle(style.Dashed),
					style.BorderColor(func() style.Color {
						if dropSide.Get() != 0 {
							return style.Palette.Accent
						}
						return border
					}),
					style.Hover(style.BorderColor(hoverBorder)),
				)
				if sortable {
					bubble.Style(style.Cursor(style.CursorGrab)).
						Drag(queueDrag{id: id, index: row.QueueIndex}).
						OnDragging(dragging.Set)
				}
				bubble.Children(func() {
					if q.Text != "" {
						ui.Text(q.Text).Style(
							style.FontSize(func() float32 { return ts.UISize.Get() }),
							style.TextColor(style.Palette.TextMuted),
							style.MaxLines(queuedTextMaxLines),
						)
					}
					viewQueuedAttachments(st, hub, id, q.Attachments)
				})
				ui.Show(func() bool { return dropSide.Get() < 0 }, func() {
					queueDropLine(style.Top(-8))
				})
				ui.Show(func() bool { return dropSide.Get() > 0 }, func() {
					queueDropLine(style.Bottom(-8))
				})
				ui.Toolbar(func() {
					if sortable {
						theme.SmallIconButton("arrow-up", locales.QueueMoveUp()).Key("qup:" + id).Disabled(row.QueueIndex <= 1).OnClick(func() {
							hub.MoveQueued(id, row.QueueIndex-2)
						})
						theme.SmallIconButton("arrow-down", locales.QueueMoveDown()).Key("qdown:" + id).Disabled(row.QueueIndex >= row.QueueCount).OnClick(func() {
							hub.MoveQueued(id, row.QueueIndex)
						})
					}
					if !steer && q.Text != "" {
						first := hub.FirstSteerableQueued() == id
						steerBtn := theme.SmallIconButton("arrow-up-to-line", locales.ComposerSteer()).Key("qsteer:" + id).OnClick(func() {
							hub.SteerQueued(id)
						})
						theme.ShortcutTooltip(ts, steerBtn, locales.ComposerSteer, func() string {
							if !first {
								return ""
							}
							return kit.KeybindingText("ctrl+enter")
						})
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

func queueDropLine(edge style.Attr) {
	ui.Box().Style(
		style.Position(style.Absolute),
		style.Left(0),
		style.Right(0),
		style.Height(2),
		style.Radius(1),
		style.Background(style.Palette.Accent),
		edge,
	).PassThrough(true)
}

func viewQueuedAttachments(st *State, hub *session.Hub, id string, atts []gateway.QueuedAttachment) {
	if len(atts) == 0 {
		return
	}
	var images []gateway.ContentPart
	var files []gateway.QueuedAttachment
	for _, a := range atts {
		if _, _, _, ok := hub.LocalImage(a.ID); ok || st.Images.Get(hub.AttachmentKey(a.ID)) != nil {
			images = append(images, gateway.ContentPart{Type: "image", Data: a.ID, MimeType: a.MimeType})
			continue
		}
		files = append(files, a)
	}
	viewImageThumbnails(st, "queued:"+id, images, locales.ImageLabel(), 72, 54, ui.Cover, true)
	if len(files) == 0 {
		return
	}
	ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
		for _, a := range files {
			ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
				theme.StaticIcon("paperclip", 12, style.Palette.TextMuted)
				ui.Text(a.Name).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}
