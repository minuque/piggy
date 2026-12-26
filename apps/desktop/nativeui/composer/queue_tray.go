package composer

import (
	"slices"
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
		).Children(func() {
			if byBoard {
				viewQueueCollapsedRow(st, len(queue))
			}
			follows := slices.IndexFunc(visible, func(e queuedEntry) bool { return !e.steer })
			if follows < 0 {
				follows = len(visible)
			}
			for _, e := range visible[:follows] {
				viewQueuedTrayRow(ts, st, hub, e, nil)
			}
			if follows < len(visible) {
				viewQueuedFollows(ts, st, hub, visible[follows:])
			}
			if canCollapse {
				viewQueueMoreToggle(st, expanded, hidden)
			}
		})
	})
}

func viewQueuedFollows(ts *theme.ThemeState, st *State, hub *session.Hub, follows []queuedEntry) {
	list := ui.List(follows, func(e queuedEntry) string { return e.msg.ID }, func(e queuedEntry, lr ui.ListRow) {
		dragging := ui.NewSignal(false)
		if e.sortable {
			theme.DragLift(lr.Element(), theme.RadiusMD).
				OnDragging(func(on bool) {
					dragging.Set(on)
					st.Queue.Dragging.Set(on)
				}).
				Style(
					s.Cursor(func() s.CursorShape {
						if st.Queue.Dragging.Get() {
							return s.CursorGrabbing
						}
						return s.CursorGrab
					}),
					s.Opacity(func() float32 {
						if dragging.Get() {
							return 0.4
						}
						return 1
					}),
				)
		}
		viewQueuedTrayRow(ts, st, hub, e, dragging.Get)
	}).
		RowHeight(theme.ControlLG).
		RowStyle(s.Width(s.Fill)).
		KeepFocus().
		Style(
			s.Width(s.Fill),
			s.MaxHeight(queueListMaxHeight+2*theme.Space1),
			s.Padding(theme.Space1, 0),
			s.Margin(-theme.Space1, 0),
			s.Gap(theme.SpaceHalf),
		)
	list.Key("queue-follows")
	if follows[0].sortable {
		list.Reorder(func(rows []int, to int) {
			from := rows[0]
			if to > from {
				to--
			}
			hub.MoveQueued(follows[from].msg.ID, to)
		})
	}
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

func fillQueuedMenu(m *ui.Menu, st *State, hub *session.Hub, e queuedEntry) {
	kit.StyleMenu(m)
	id := e.msg.ID
	if e.steer {
		kit.DangerItem(m, locales.CommonRemove(), "trash", func() {
			hub.RemoveQueued(id)
		})
		return
	}
	kit.MenuItem(m, locales.QueueInterruptAndSend(), "zap", func() {
		hub.InterruptQueued(id)
	}).Disabled(strings.TrimSpace(e.msg.Text) == "")
}

func viewQueuedTrayRow(ts *theme.ThemeState, st *State, hub *session.Hub, e queuedEntry, dragging func() bool) {
	id := e.msg.ID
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
	)

	if !e.editing {
		row.ContextMenu(func(m *ui.Menu) {
			fillQueuedMenu(m, st, hub, e)
		})
	}

	row.Children(func() {
		ui.Box().Style(theme.TextIcon(theme.TextMD), s.NoShrink(true)).Children(func() {
			if e.sortable {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(0),
					s.Top(0),
					s.Opacity(func() float32 {
						if dragging() {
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
						if dragging() {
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
				theme.SmallIconButton("trash", locales.CommonRemove()).Key("qdel:" + id).KeepFocus().OnClick(func() {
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
				theme.SmallIconButton("trash", locales.CommonRemove()).Key("qdel:" + id).KeepFocus().OnClick(func() {
					hub.RemoveQueued(id)
				})
				if strings.TrimSpace(e.msg.Text) != "" {
					theme.SmallIconButton("zap", locales.QueueInterruptAndSend()).Key("qinterrupt:" + id).KeepFocus().OnClick(func() {
						hub.InterruptQueued(id)
					})
				}
			})
			if strings.TrimSpace(e.msg.Text) != "" {
				viewQueuedActionSlot(st, e.firstSteer, func() {
					btn := ui.ButtonBase().Key("qsteer:"+id).Label(locales.ComposerSteer()).KeepFocus().
						Style(
							s.Height(theme.ControlSM),
							s.Padding(0, theme.Space2),
							s.Gap(theme.Space1),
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
						theme.StaticIconFor(btn, "corner-down-right", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextSM))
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
