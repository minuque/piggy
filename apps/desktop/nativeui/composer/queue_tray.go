package composer

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func ViewQueueTray(ts *theme.ThemeState, st *State, hub *session.Hub, collapsedByBoard func() bool) {
	ui.Dynamic(func() {
		queue := st.Queue.Items.Get()
		if len(queue) == 0 {
			return
		}
		byBoard := collapsedByBoard != nil && collapsedByBoard()
		if byBoard && !st.Queue.BoardExpanded.Get() {
			viewQueueCollapsedRow(st, len(queue))
			return
		}
		editingID := st.Queue.EditingID.Get()
		expanded := st.Queue.Expanded.Get()
		entries, followCnt := buildQueuedEntries(queue, editingID)
		canCollapse := followCnt > queueVisibleLimit
		visible := entries
		hidden := 0
		if canCollapse && !expanded {
			visible = make([]queuedEntry, 0, len(entries))
			for _, e := range entries {
				if e.steer || e.editing || e.followIdx <= queueCollapsedHead {
					visible = append(visible, e)
				} else {
					hidden++
				}
			}
		}
		ui.Column().Key("queue-tray").Style(
			s.Width(s.Fill),
			s.Padding(theme.Space1, theme.Space2),
			s.Gap(theme.SpaceHalf),
		).OnDragOver(func(_ queueDrag, over bool) {
			if !over {
				st.Queue.dropID.Set("")
			}
		}).Children(func() {
			if byBoard {
				viewQueueCollapsedRow(st, len(queue))
			}
			renderRows := func() {
				for _, e := range visible {
					viewQueuedTrayRow(ts, st, hub, e, canCollapse && !expanded)
				}
			}
			if canCollapse && expanded {
				ui.ScrollView().Key("queue-tray-scroll").Style(
					s.Width(s.Fill),
					s.MaxHeight(queueListMaxHeight),
					s.Gap(theme.SpaceHalf),
				).Children(renderRows)
			} else {
				renderRows()
			}
			if canCollapse {
				viewQueueMoreToggle(st, expanded, hidden)
			}
		})
	})
}

func viewQueueCollapsedRow(st *State, count int) {
	label := locales.QueueCollapsedCount(count)
	btn := ui.ButtonBase().Key("queue-collapsed-toggle").Label(label).KeepFocus().
		Style(
			s.Width(s.Fill),
			s.Height(theme.ControlMD),
			s.Padding(0, theme.Space2),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.Radius(theme.RadiusMD),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
		st.Queue.BoardExpanded.Update(func(v bool) bool { return !v })
	})
	btn.Children(func() {
		theme.StaticIcon("corner-down-right", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		ui.Text(label).Style(
			theme.Text(theme.TextMD),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
			s.Grow(1),
			s.MinWidth(0),
		)
		kit.DisclosureChevron(btn, st.Queue.BoardExpanded.Get, theme.IconMD).Style(theme.TextIcon(theme.TextMD))
	})
}

func viewQueueMoreToggle(st *State, expanded bool, hidden int) {
	label := locales.QueueMoreCount(hidden)
	angle := float32(0)
	if expanded {
		label = locales.QueueShowLess()
		angle = 180
	}
	btn := ui.ButtonBase().Key("queue-more-toggle").Label(label).KeepFocus().
		Style(
			s.Width(s.Fill),
			s.Height(theme.ControlMD),
			s.Padding(0, theme.Space2),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Radius(theme.RadiusMD),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() {
		st.Queue.Expanded.Update(func(v bool) bool { return !v })
	})
	btn.Children(func() {
		theme.StaticIcon("chevron-down", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM), s.Rotate(angle))
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
}

func fillQueuedMenu(m *ui.Menu, st *State, hub *session.Hub, e queuedEntry, autoExpandDown bool) {
	kit.StyleMenu(m)
	id := e.msg.ID
	if e.steer {
		kit.DangerItem(m, locales.CommonRemove(), "x", func() {
			hub.RemoveQueued(id)
		})
		return
	}
	kit.MenuItem(m, locales.QueueInterruptAndSend(), "zap", func() {
		hub.InterruptQueued(id)
	}).Disabled(strings.TrimSpace(e.msg.Text) == "")
	kit.MenuItem(m, locales.QueueMoveUp(), "arrow-up", func() {
		hub.MoveQueued(id, e.followIdx-2)
	}).Disabled(!e.sortable || e.followIdx <= 1)
	kit.MenuItem(m, locales.QueueMoveDown(), "arrow-down", func() {
		if autoExpandDown && e.followIdx == queueCollapsedHead {
			st.Queue.Expanded.Set(true)
		}
		hub.MoveQueued(id, e.followIdx)
	}).Disabled(!e.sortable || e.followIdx >= e.followCnt)
}

func viewQueuedTrayRow(ts *theme.ThemeState, st *State, hub *session.Hub, e queuedEntry, autoExpandDown bool) {
	id := e.msg.ID
	dragging := ui.NewSignal(false)
	leadColor := s.Palette.TextMuted
	if e.steer {
		leadColor = theme.Cyan
	}
	rowText := e.msg.Text
	if rowText == "" && len(e.msg.Attachments) > 0 {
		rowText = e.msg.Attachments[0].Name
	}
	rowText = strings.Join(strings.Fields(rowText), " ")

	row := ui.Row().Key("queued-row:"+id).Group().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(theme.ControlLG),
		s.Padding(0, theme.Space1, 0, theme.Space2),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.Background(func() s.Color {
			if e.editing {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
		s.Dynamic(func() s.Attr {
			if e.editing || st.Queue.Dragging.Get() {
				return s.Attr{}
			}
			return s.Hover(s.Background(theme.HoverBg))
		}),
		s.Opacity(func() float32 {
			if dragging.Get() {
				return 0.4
			}
			return 1
		}),
	)

	if !e.editing {
		row.ContextMenu(func(m *ui.Menu) {
			fillQueuedMenu(m, st, hub, e, autoExpandDown)
		})
	}

	if e.sortable {
		theme.DragLift(row, theme.RadiusMD)
		row.Style(s.Cursor(func() s.CursorShape {
			if st.Queue.Dragging.Get() {
				return s.CursorGrabbing
			}
			return s.CursorGrab
		})).
			Drag(queueDrag{id: id, index: e.followIdx}).
			OnDragging(func(on bool) {
				dragging.Set(on)
				st.Queue.Dragging.Set(on)
				if !on {
					st.Queue.dropID.Set("")
				}
			}).
			OnDragMove(func(d queueDrag, at ui.Point) {
				if d.id == id {
					if st.Queue.dropID.Peek() == id {
						st.Queue.dropID.Set("")
					}
					return
				}
				r := row.Bounds()
				after := at.Y > r.Y+r.H/2
				if _, ok := queueDropIndex(d.index, e.followIdx, after); !ok {
					if st.Queue.dropID.Peek() == id {
						st.Queue.dropID.Set("")
					}
					return
				}
				st.Queue.dropID.Set(id)
				st.Queue.dropAfter.Set(after)
			}).
			OnDragOver(func(_ queueDrag, over bool) {
				if !over && st.Queue.dropID.Peek() == id {
					st.Queue.dropID.Set("")
				}
			}).
			OnDrop(func(d queueDrag, _ ui.Point) {
				after := st.Queue.dropAfter.Peek()
				st.Queue.dropID.Set("")
				if d.id == id {
					return
				}
				if to, ok := queueDropIndex(d.index, e.followIdx, after); ok {
					hub.MoveQueued(d.id, to)
				}
			})
	}

	row.Children(func() {
		ui.Show(func() bool { return st.Queue.dropID.Get() == id && !st.Queue.dropAfter.Get() }, func() {
			queueDropLine(s.Top(-theme.SpaceHalf))
		})
		ui.Show(func() bool { return st.Queue.dropID.Get() == id && st.Queue.dropAfter.Get() }, func() {
			queueDropLine(s.Bottom(-theme.SpaceHalf))
		})

		ui.Box().Style(theme.TextIcon(theme.TextMD), s.NoShrink(true)).Children(func() {
			if e.sortable {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(0),
					s.Top(0),
					s.Opacity(func() float32 {
						if dragging.Get() {
							return 0
						}
						return 1
					}),
					s.GroupHover(s.Opacity(0)),
				).Children(func() {
					theme.StaticIcon("corner-down-right", theme.IconMD, leadColor).Style(theme.TextIcon(theme.TextMD))
				})
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(0),
					s.Top(0),
					s.Opacity(func() float32 {
						if dragging.Get() {
							return 1
						}
						return 0
					}),
					s.GroupHover(s.Opacity(1)),
				).Children(func() {
					theme.StaticIcon("grip-vertical", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				})
			} else {
				theme.StaticIcon("corner-down-right", theme.IconMD, leadColor).Style(theme.TextIcon(theme.TextMD))
			}
		})

		ui.Text(rowText).Style(
			theme.Text(theme.TextMD),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
			s.Grow(1),
			s.MinWidth(0),
		)

		if len(e.msg.Attachments) > 0 {
			imgs, files := attachmentCounts(e.msg.Attachments)
			ui.Row().Label(locales.ComposerStashAttachments(len(e.msg.Attachments))).Style(
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.NoShrink(true),
			).Children(func() {
				if imgs > 0 {
					ui.Row().Style(s.Gap(theme.SpaceHalf), s.Align(s.Center)).Children(func() {
						theme.StaticIcon("image", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
						ui.Text(strconv.Itoa(imgs)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"))
					})
				}
				if files > 0 {
					ui.Row().Style(s.Gap(theme.SpaceHalf), s.Align(s.Center)).Children(func() {
						theme.StaticIcon("file-text", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
						ui.Text(strconv.Itoa(files)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"))
					})
				}
			})
		}

		if e.editing {
			ui.Text(locales.QueueEditingBadge()).Style(
				theme.Text(theme.TextSM),
				s.TextColor(s.Palette.TextMuted),
				s.Padding(0, theme.Space2),
				s.NoShrink(true),
			)
			return
		}

		if e.steer {
			ui.Text(locales.QueueSteerWaiting()).Style(
				theme.Text(theme.TextSM),
				s.TextColor(s.Palette.TextMuted),
				s.Padding(0, theme.Space1),
				s.NoShrink(true),
			)
			viewQueuedActionSlot(st, false, func() {
				theme.SmallIconButton("x", locales.CommonRemove()).Key("qdel:" + id).KeepFocus().OnClick(func() {
					hub.RemoveQueued(id)
				})
			})
			return
		}

		if e.msg.Held {
			ui.Text(locales.QueueHeldLabel()).Style(
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.TextMuted),
				s.Padding(0, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.Background(s.Palette.SurfaceHover),
				s.NoShrink(true),
			)
		}

		ui.Toolbar(func() {
			viewQueuedActionSlot(st, false, func() {
				theme.SmallIconButton("pencil", locales.QueueEdit()).Key("qedit:" + id).KeepFocus().OnClick(func() {
					hub.BeginQueueEdit(id)
				})
				theme.SmallIconButton("minus", locales.CommonRemove()).Key("qdel:" + id).KeepFocus().OnClick(func() {
					hub.RemoveQueued(id)
				})
				more := ui.ButtonBase().Key("qmore:"+id).Label(locales.QueueMoreActions()).Tooltip(locales.QueueMoreActions()).KeepFocus().
					Style(
						s.Width(theme.ControlSM),
						s.Height(theme.ControlSM),
						s.Radius(theme.RadiusSM),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.NoShrink(true),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(theme.HoverBg)),
					)
				more.Children(func() {
					theme.StaticIconFor(more, "ellipsis", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
				})
				more.Menu(func(m *ui.Menu) {
					fillQueuedMenu(m, st, hub, e, autoExpandDown)
				})
			})
			if strings.TrimSpace(e.msg.Text) != "" {
				viewQueuedActionSlot(st, e.firstSteer, func() {
					btn := ui.ButtonBase().Key("qsteer:"+id).Label(locales.ComposerSteer()).KeepFocus().
						Style(
							s.Height(theme.ControlSM),
							s.Padding(0, theme.Space2),
							s.Radius(theme.RadiusSM),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.NoShrink(true),
							s.Cursor(s.CursorPointer),
							s.TextColor(s.Palette.TextMuted),
							s.Hover(s.Background(s.Palette.Text.Alpha(0.10)), s.TextColor(s.Palette.Text)),
						).OnClick(func() {
						hub.SteerQueued(id)
					})
					btn.Children(func() {
						ui.Text(locales.ComposerSteer()).Style(theme.Text(theme.TextSM), s.SingleLine(true))
					})
					if e.firstSteer {
						theme.ShortcutTooltip(ts, btn, locales.ComposerSteer, func() string {
							return kit.KeybindingText("ctrl+enter")
						})
					}
				})
			}
		}).Label(locales.ComposerQueueActions()).Style(
			s.Padding(0),
			s.Gap(theme.SpaceHalf),
			s.NoShrink(true),
		)
	})
}

func viewQueuedActionSlot(st *State, pinned bool, content func()) {
	attrs := []s.Attr{
		s.Gap(theme.SpaceHalf),
		s.Align(s.Center),
		s.NoShrink(true),
	}
	if pinned {
		attrs = append(attrs, s.Opacity(func() float32 {
			if st.Queue.Dragging.Get() {
				return 0
			}
			return 1
		}))
	} else {
		attrs = append(attrs,
			s.Opacity(0),
			s.Dynamic(func() s.Attr {
				if st.Queue.Dragging.Get() {
					return s.Attr{}
				}
				return s.Of(s.GroupHover(s.Opacity(1)), s.FocusWithin(s.Opacity(1)))
			}),
		)
	}
	ui.Row().Style(attrs...).Children(content)
}

func queueDropLine(edge s.Attr) {
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Left(0),
		s.Right(0),
		s.Height(2),
		s.Radius(theme.Radius2XS),
		s.Background(s.Palette.Accent),
		edge,
	).PassThrough(true)
}
