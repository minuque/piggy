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

const (
	queuedTextMaxLines = 8
	queueVisibleRows   = 3
)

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
		editing := row.QueueEditing
		sortable := !steer && !editing && row.QueueCount > 1

		ui.Row().Group().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			col := ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Align(style.End),
				style.Gap(theme.Space2),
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
				ui.Text(label).Style(theme.Text(theme.TextSM), style.TextColor(labelColor), style.Padding(0, theme.SpaceHalf))
				bubble = ui.Column().Key("queued-bubble:"+id).Style(
					style.MaxWidth(style.Percent(85)),
					style.Padding(theme.Space2, theme.Space4),
					style.Gap(theme.Space2),
					style.Radius(theme.RadiusXL),
					style.BorderWidth(1),
					style.BorderStyle(style.Dashed),
					style.BorderColor(func() style.Color {
						if dropSide.Get() != 0 || editing {
							return style.Palette.Accent
						}
						return border
					}),
					style.Hover(style.BorderColor(hoverBorder)),
				)
				if sortable {
					theme.DragLift(bubble, theme.RadiusXL)
					bubble.Style(style.Cursor(func() style.CursorShape {
						if dragging.Get() {
							return style.CursorGrabbing
						}
						return style.CursorGrab
					})).
						Drag(queueDrag{id: id, index: row.QueueIndex}).
						OnDragging(func(on bool) {
							dragging.Set(on)
							st.queueDragging.Set(on)
						})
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
					ui.Show(func() bool { return dropSide.Get() < 0 }, func() {
						queueDropLine(style.Top(-5))
					})
					ui.Show(func() bool { return dropSide.Get() > 0 }, func() {
						queueDropLine(style.Bottom(-5))
					})
				})
				if editing {
					viewQueuedEditing(hub, id)
					return
				}
				ui.Toolbar(func() {
					if sortable && row.QueueIndex > 1 {
						theme.SmallIconButton("arrow-up", locales.QueueMoveUp()).Key("qup:" + id).OnClick(func() {
							hub.MoveQueued(id, row.QueueIndex-2)
						})
					}
					if sortable && row.QueueIndex < row.QueueCount {
						theme.SmallIconButton("arrow-down", locales.QueueMoveDown()).Key("qdown:" + id).OnClick(func() {
							p := st.activePane
							expand := row.QueueCount > queueVisibleRows && row.QueueIndex == queueVisibleRows-1 && !p.queueShowAll
							if expand {
								p.queueShowAll = true
							}
							hub.MoveQueued(id, row.QueueIndex)
							if expand {
								st.SyncRows(hub)
							}
						})
					}
					if !steer && q.Text != "" {
						viewQueuedSendNow(ts, hub, id, hub.FirstSteerableQueued() == id)
					}
					if !steer {
						theme.SmallIconButton("square-pen", locales.QueueEdit()).Key("qedit:" + id).OnClick(func() {
							hub.BeginQueueEdit(id)
						})
					}
					theme.SmallCloseButton(locales.CommonRemove()).Key("qdel:" + id).OnClick(func() {
						hub.RemoveQueued(id)
					})
				}).Label(locales.ComposerQueueActions()).Style(
					style.Padding(0),
					style.Gap(theme.SpaceHalf),
				)
			})
		})
	})
}

func (s *State) queueRows(p *SessionPane, queue []gateway.QueuedMessage, editingID string) []session.TimelineRow {
	rows := session.QueueTimelineRows(queue)
	followUps := 0
	for i, row := range rows {
		if row.Queued == nil {
			continue
		}
		rows[i].QueueEditing = editingID != "" && row.Queued.ID == editingID
		if row.Queued.Kind == "follow_up" {
			followUps++
		}
	}
	if followUps <= queueVisibleRows {
		p.queueShowAll = false
		return rows
	}
	visible := make([]session.TimelineRow, 0, len(rows)+1)
	for _, row := range rows {
		if row.Queued == nil || row.Queued.Kind == "steer" || row.QueueEditing || p.queueShowAll || row.QueueIndex <= queueVisibleRows-1 {
			visible = append(visible, row)
		}
	}
	return append(visible, session.TimelineRow{
		ID:         "queued-toggle",
		Role:       "queued-toggle",
		QueueCount: followUps,
		QueueOpen:  p.queueShowAll,
	})
}

func viewQueuedSendNow(ts *theme.ThemeState, hub *session.Hub, id string, first bool) {
	btn := ui.ButtonBase().Key("qsteer:"+id).Label(locales.QueueSendNow()).
		Style(
			style.Padding(theme.SpaceHalf, theme.Space2),
			style.Gap(theme.Space1),
			style.Radius(theme.RadiusSM),
			style.Cursor(style.CursorPointer),
			style.TextColor(style.Palette.TextMuted),
			style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
		).OnClick(func() {
		hub.SteerQueued(id)
	})
	btn.Children(func() {
		theme.MutedGlyphFor(btn, "arrow-up", 12)
		ui.Text(locales.QueueSendNow()).Style(theme.Text(theme.TextSM), style.FontWeight(500))
	})
	theme.ShortcutTooltip(ts, btn, locales.QueueSendNowTooltip, func() string {
		if !first {
			return ""
		}
		return kit.KeybindingText("ctrl+enter")
	})
}

func viewQueuedToggle(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		if row.Role != "queued-toggle" {
			return
		}
		label := func() string {
			if row.QueueOpen {
				return locales.QueueShowLess()
			}
			return locales.QueueShowAll(row.QueueCount)
		}
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Row().Style(style.MaxWidth(ts.ChatWidthLength), style.Width(style.Fill), style.Justify(style.End)).Children(func() {
				btn := ui.ButtonBase().Key("queued-toggle-btn").Label(label).
					Style(
						style.Padding(theme.SpaceHalf, theme.Space2),
						style.Gap(theme.Space1),
						style.Radius(theme.RadiusSM),
						style.Cursor(style.CursorPointer),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
					).OnClick(func() {
					st.activePane.queueShowAll = !st.activePane.queueShowAll
					st.SyncRows(hub)
				})
				btn.Children(func() {
					ui.Text(label()).Style(theme.Text(theme.TextSM), style.FontWeight(500))
					theme.StaticIcon("chevron-down", 14, style.Palette.TextMuted).Style(style.Dynamic(func() style.Attr {
						if row.QueueOpen {
							return style.Rotate(180)
						}
						return style.Rotate(0)
					}))
				})
			})
		})
	})
}

func viewQueuedEditing(hub *session.Hub, id string) {
	ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
		ui.Text(locales.QueueEditing()).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.Text))
		kit.SecondaryButton(locales.CommonCancel()).Key("qedit-cancel:"+id).Style(style.Padding(theme.SpaceHalf, theme.Space2), theme.Text(theme.TextSM)).OnClick(func() {
			hub.CancelQueueEdit()
		})
	})
}

func queueDropLine(edge style.Attr) {
	ui.Box().Style(
		style.Position(style.Absolute),
		style.Left(0),
		style.Right(0),
		style.Height(2),
		style.Radius(theme.Radius2XS),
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
	ui.Row().Style(style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
		for _, a := range files {
			ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center)).Children(func() {
				theme.StaticIcon("paperclip", 12, style.Palette.TextMuted)
				ui.Text(a.Name).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}
