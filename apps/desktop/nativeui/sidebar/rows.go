package sidebar

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const rowHeight = 32

func stateIconAndColor(state string) (string, style.Color) {
	switch state {
	case "waiting":
		return "message-circle-question", theme.WarningSolid
	case "running":
		return "circle-dashed", theme.Cyan
	case "unread":
		return "circle-check", style.Palette.Success
	case "error":
		return "circle-alert", theme.DangerSolid
	case "draft":
		return "pen", theme.WarningSolid
	default:
		return "", style.Palette.TextMuted
	}
}

func stateLabel(state string) string {
	switch state {
	case "waiting":
		return locales.SidebarAwaiting()
	case "unread":
		return locales.SidebarStateDone()
	case "error":
		return locales.SidebarStateFailed()
	case "draft":
		return locales.SidebarStateDraft()
	default:
		return ""
	}
}

func formatElapsedShort(startedAt, nowMs int64) string {
	if startedAt <= 0 {
		return ""
	}
	sec := max(int64(0), (nowMs-startedAt)/1000)
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	m := sec / 60
	rem := sec % 60
	if m < 60 {
		return fmt.Sprintf("%dm %02ds", m, rem)
	}
	h := m / 60
	return fmt.Sprintf("%dh %02dm", h, m%60)
}

func shortAge(tsMs int64, now time.Time) string {
	if tsMs <= 0 {
		return ""
	}
	at := time.UnixMilli(tsMs)
	d := max(now.Sub(at), 0)
	switch {
	case d < time.Minute:
		return locales.AgeNow()
	case d < time.Hour:
		return locales.AgeMinutes(int(d.Minutes()))
	case d < 24*time.Hour:
		return locales.AgeHours(int(d.Hours()))
	case d < 7*24*time.Hour:
		return locales.AgeDays(int(d.Hours() / 24))
	case at.Year() == now.Year():
		return at.Format("01-02")
	default:
		return at.Format("2006-01-02")
	}
}

func rowAction(icon, label string) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(
		style.Width(24),
		style.Height(24),
		style.Padding(0),
		style.Justify(style.Center),
		style.Align(style.Center),
	)
	return b.Children(func() { theme.MutedGlyphFor(b, icon, 14) })
}

func borderlessAction(icon, label, key string, onClick func()) {
	btn := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		style.Height(18),
		style.Padding(0, 2),
		style.Gap(4),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text)),
		style.NoShrink(true),
	).OnClick(onClick)
	btn.Children(func() {
		theme.StaticIconFor(btn, icon, 12.5, style.Palette.TextMuted, style.Palette.Text)
		ui.Text(label).Style(style.FontSize(11.5), style.FontWeight(500), style.NoShrink(true))
	})
}

func attachSessionContextMenu(el ui.Element, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	el.ContextMenu(func(m *ui.Menu) {
		if item.Draft {
			m.Item(locales.SidebarDiscardDraft()).Danger().OnClick(func() {
				hub.DiscardDraft(s.ID)
			})
			return
		}
		pinText := locales.SidebarPin()
		if item.Pinned {
			pinText = locales.SidebarUnpin()
		}
		m.Item(pinText).OnClick(func() {
			st.TogglePinned(s.ID, hub)
		})
		m.Item(locales.CommonRename()).OnClick(func() {
			st.RenamingSessionID.Set(s.ID)
			st.RenameDraft.Set(item.Title)
		})
		m.Item(locales.SidebarSettle()).OnClick(func() {
			hub.ToggleArchiveSession(s.ID)
		})
		if act.ExportSession != nil {
			m.Separator()
			m.Item(locales.SidebarExportHTML()).OnClick(func() {
				act.ExportSession(s.ID, "html")
			})
			m.Item(locales.SidebarExportJSONL()).OnClick(func() {
				act.ExportSession(s.ID, "jsonl")
			})
		}
		m.Separator()
		m.Item(locales.SidebarDeleteSession()).Danger().OnClick(func() {
			st.PendingDeleteID.Set(s.ID)
		})
	})
}

func viewGroupHeader(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, row RowItem) {
	hovered := ui.NewSignal(false)
	ui.Box().Style(style.Width(style.Fill), style.Background(theme.SidebarBg)).Children(func() {
		attrs := []style.Attr{
			style.Width(style.Fill),
			style.Height(rowHeight),
			style.Padding(0, 6, 0, 8),
			style.Gap(7),
			style.Align(style.Center),
			style.Background(theme.SidebarBg),
			style.Radius(8),
		}
		if row.Project {
			attrs = append(attrs, style.Cursor(style.CursorPointer), style.Hover(style.Background(theme.HoverBg)))
		}
		hdr := ui.Row().Style(attrs...)
		if row.Project {
			hdr.Label(row.Label).OnHover(hovered.Set).OnClick(func() {
				st.ToggleCollapsed(row.Label, hub)
			})
			hdr.ContextMenu(func(m *ui.Menu) {
				if row.Cwd != "" {
					m.Item(locales.SidebarNewSessionIn(row.Label)).OnClick(func() {
						hub.OpenDraftSession(row.Cwd)
					})
					if act.TogglePinnedProject != nil {
						pinLbl := locales.ProjectPin()
						if row.Pinned {
							pinLbl = locales.ProjectUnpin()
						}
						m.Item(pinLbl).OnClick(func() {
							act.TogglePinnedProject(row.Cwd)
						})
					}
					if act.OpenProjectSettings != nil {
						m.Item(locales.SidebarProjectSettings(row.Label)).OnClick(func() {
							act.OpenProjectSettings(row.Cwd)
						})
					}
					if row.EmptyWorkspace {
						m.Separator()
						m.Item(locales.SidebarRemoveFolder()).Danger().OnClick(func() {
							st.RemoveWorkspace(row.Cwd, hub)
						})
					}
				}
			})
		}
		hdr.Children(func() {
			if !row.Project {
				theme.StaticIcon("pin", 13, style.Palette.TextMuted)
				ui.Text(fmt.Sprintf("%s (%d)", locales.SidebarPinned(), row.Count)).Style(
					style.FontSize(11.5),
					style.FontWeight(500),
					style.TextColor(style.Palette.TextMuted),
					style.MaxLines(1),
					style.Grow(1),
				)
				return
			}
			isCollapsed := func() bool {
				st.CollapsedRev.Get()
				return st.IsCollapsed(row.Label)
			}
			projectIconView(st, hub, row.Cwd, func() bool { return !isCollapsed() }, func() float32 { return dirFontSize(ts) })
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(4)).Children(func() {
				ui.Text(row.Label).Style(
					style.FontSize(func() float32 { return dirFontSize(ts) }),
					style.FontWeight(style.Regular),
					style.TextColor(func() style.Color {
						if !isCollapsed() || hovered.Get() {
							return style.Palette.Text
						}
						return style.Palette.TextMuted
					}),
					style.MaxLines(1),
				)
				ui.Show(func() bool { return isCollapsed() && row.Count > 0 }, func() {
					ui.Textf("(%d)", row.Count).Style(
						style.FontSize(func() float32 { return max(10.5, dirFontSize(ts)-1) }),
						style.TextColor(style.Palette.TextMuted),
						style.NoShrink(true),
					)
				})
			})
			if row.Pinned {
				theme.StaticIcon("pin", 11.5, style.Palette.TextMuted)
			}
			ui.Show(func() bool { return isCollapsed() && row.HiddenState != "" }, func() {
				if ic, col := stateIconAndColor(row.HiddenState); ic != "" {
					theme.StaticIcon(ic, 13, col)
				}
			})
			if row.Cwd != "" {
				ui.Show(hovered.Get, func() {
					ui.Toolbar(func() {
						rowAction("plus", locales.SidebarNewSessionIn(row.Label)).Key("new-in:" + row.Cwd).OnClick(func() {
							hub.OpenDraftSession(row.Cwd)
						})
					}).Label(locales.SidebarProjectActions()).Style(style.Padding(0), style.NoShrink(true))
				})
			}
			theme.StaticIcon("chevron-right", 13, style.Palette.TextMuted).Style(
				ui.Animate(shelfChevronTx),
				style.Dynamic(func() style.Attr {
					if !isCollapsed() {
						return style.Rotate(90)
					}
					return style.Rotate(0)
				}),
			)
		})
	})
}

func viewMoreRow(st *State, hub *session.Hub, row RowItem) {
	btn := ui.ButtonBase().Key("more:"+row.Label).Label(locales.SidebarShowMore(row.Count)).Style(
		style.Width(style.Fill),
		style.Height(28),
		style.Padding(0, 8, 0, 28),
		style.Justify(style.Start),
		style.Align(style.Center),
		style.Radius(6),
		style.Cursor(style.CursorPointer),
		style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text)),
	).OnClick(func() {
		st.ExpandFolder(row.Label, hub)
	})
	btn.Children(func() {
		ui.Text(locales.SidebarShowMore(row.Count)).Style(style.FontSize(12), style.MaxLines(1))
	})
}

func viewFolderSessionRow(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.ActiveSel.Is(s.ID) }
	leftPad := float32(28)
	showProjectIcon := item.Pinned && !item.HasChildren
	if item.HasChildren || showProjectIcon {
		leftPad = 8
	}

	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(0, 6, 0, leftPad),
		style.Gap(7),
		style.Radius(8),
		style.Align(style.Center),
		style.Hover(style.Background(theme.HoverBg)),
	}
	if item.Draft {
		attrs = append(attrs, style.Background(theme.WarningSubtle))
	}
	row := ui.Row().Style(attrs...).OnHover(hovered.Set)
	if item.Indent > 0 || item.Draft {
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			if item.Draft {
				p.StrokeDashed(r, theme.WarningSolid.Alpha(0.42), 8, 1)
			}
			if item.Indent > 0 {
				col := style.Palette.TextMuted.Alpha(0.4)
				x := r.X + 14.5
				midY := r.Y + r.H/2
				rad := float32(5)
				var curve ui.Path
				curve.Cap(ui.RoundCap).Join(ui.RoundJoin)
				curve.MoveTo(x, r.Y-3)
				curve.LineTo(x, midY-rad)
				curve.QuadTo(x, midY, x+rad, midY)
				curve.LineTo(x+8.5, midY)
				p.StrokePath(&curve, 1, col)
				if item.HasNextSibling {
					var cont ui.Path
					cont.Cap(ui.RoundCap)
					cont.MoveTo(x, midY-rad)
					cont.LineTo(x, r.Y+r.H)
					p.StrokePath(&cont, 1, col)
				}
			}
		})
	}
	attachSessionContextMenu(row, st, hub, act, item)

	row.Children(func() {
		if item.HasChildren {
			fold := ui.ButtonBase().Key("fold:"+s.ID).Label(func() string {
				if st.IsFolded(s.ID) {
					return locales.CommonExpand()
				}
				return locales.CommonCollapse()
			}).Style(
				style.Width(14),
				style.Height(rowHeight),
				style.Padding(0),
				style.Justify(style.Center),
				style.Align(style.Center),
				style.Cursor(style.CursorPointer),
				style.NoShrink(true),
			).OnClick(func() {
				st.ToggleFolded(s.ID, hub)
			})
			fold.Children(func() {
				theme.StaticIconFor(fold, "chevron-right", 13, style.Palette.TextMuted, style.Palette.Text).Style(
					ui.Animate(shelfChevronTx),
					style.Dynamic(func() style.Attr {
						if st.IsFolded(s.ID) {
							return style.Rotate(0)
						}
						return style.Rotate(90)
					}),
				)
			})
		}
		if showProjectIcon {
			ui.Box().Style(style.Width(13), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Children(func() {
				projectIconView(st, hub, s.Cwd, nil, func() float32 { return 13 })
			})
		}
		ui.Text(item.Title).Style(
			style.FontSize(func() float32 { return bodyFontSize(ts) }),
			style.FontWeight(style.Regular),
			style.MaxLines(1),
			style.Grow(1),
			style.TextColor(func() style.Color {
				if isActive() || hovered.Get() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}),
		)

		if item.Draft {
			ui.Show(hovered.Get, func() {
				borderlessAction("x", locales.SidebarDiscardDraftShort(), "discard:"+s.ID, func() {
					hub.DiscardDraft(s.ID)
				})
			}, func() {
				ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					theme.StaticIcon("pen", 12, theme.WarningSolid)
					ui.Text(locales.SidebarStateDraft()).Style(style.FontSize(11), style.TextColor(theme.WarningSolid), style.FontWeight(500))
				})
			})
			return
		}
		if item.Running {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				theme.StaticIcon("circle-dashed", 12, theme.Cyan)
				ui.Text(func() string {
					if el := formatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
						return el
					}
					return locales.SidebarWorking()
				}).Style(style.FontSize(11), style.TextColor(theme.Cyan), style.FontWeight(500), style.FontFeatures("tnum"), style.MinWidth(44), style.TextAlign(style.End))
			})
			return
		}
		showArchive := func() bool { return isActive() || hovered.Get() }
		ui.Show(showArchive, func() {
			borderlessAction("check", locales.SidebarSettleShort(), "settle:"+s.ID, func() {
				hub.ToggleArchiveSession(s.ID)
			})
		}, func() {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				if ic, col := stateIconAndColor(item.State); ic != "" {
					theme.StaticIcon(ic, 12.5, col)
				} else if item.IsFork && item.Indent == 0 {
					theme.StaticIcon("git-fork", 12, style.Palette.TextMuted)
				}
				if item.Pinned {
					ui.Text(item.ProjectName).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MaxLines(1), style.MaxWidth(72))
				}
				ts := s.UpdatedAt
				if ts == 0 {
					ts = s.CreatedAt
				}
				if age := shortAge(ts, time.Now()); age != "" {
					ui.Text(age).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
				}
			})
		})
	})
}

func viewInboxSessionCard(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.ActiveSel.Is(s.ID) }

	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(54),
		style.Padding(5, 6, 5, 8),
		style.Gap(2),
		style.Justify(style.Center),
		style.Radius(8),
		style.Hover(style.Background(theme.HoverBg)),
	}
	if item.Draft {
		attrs = append(attrs, style.Background(theme.WarningSubtle))
	}
	card := ui.Column().Style(attrs...).OnHover(hovered.Set)
	if item.Draft {
		card.Draw(func(p *ui.Painter, r ui.Rect) {
			p.StrokeDashed(r, theme.WarningSolid.Alpha(0.42), 8, 1)
		})
	}
	attachSessionContextMenu(card, st, hub, act, item)

	card.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(20), style.Gap(6), style.Align(style.Center)).Children(func() {
			projectIconView(st, hub, s.Cwd, nil, func() float32 { return dirFontSize(ts) })
			if item.Pinned {
				pinHover := ui.NewSignal(false)
				pinBtn := ui.ButtonBase().Key("unpin:"+s.ID).Label(locales.SidebarUnpin()).Tooltip(locales.SidebarUnpin()).Style(
					style.Height(20),
					style.Padding(0),
					style.Align(style.Center),
					style.Cursor(style.CursorPointer),
					style.NoShrink(true),
				).OnHover(pinHover.Set).OnClick(func() {
					st.TogglePinned(s.ID, hub)
				})
				pinBtn.Children(func() {
					ui.Show(pinHover.Get, func() {
						theme.StaticIcon("pin-off", 12, style.Palette.Text)
					}, func() {
						theme.StaticIcon("pin", 12, style.Palette.TextMuted)
					})
				})
			}
			ui.Text(item.ProjectName).Style(
				style.FontSize(func() float32 { return dirFontSize(ts) }),
				style.FontWeight(style.Regular),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
				style.SingleLine(true),
				style.MinWidth(0),
				style.Grow(1),
			)
			ui.Row().Style(style.Height(20), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				viewInboxStateSlot(st, hub, item, hovered, isActive)
			})
		})

		ui.Row().Style(style.Width(style.Fill), style.Height(22), style.Gap(6), style.Align(style.Center)).Children(func() {
			ui.Text(item.Title).Style(
				style.FontSize(func() float32 { return bodyFontSize(ts) }),
				style.FontWeight(style.Regular),
				style.SingleLine(true),
				style.MinWidth(0),
				style.Grow(1),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
			)
			if item.IsFork {
				theme.StaticIcon("git-fork", 12, style.Palette.TextMuted)
			}
		})
	})
}

func viewInboxStateSlot(st *State, hub *session.Hub, item RowItem, hovered *ui.Signal[bool], isActive func() bool) {
	s := item.Session
	if item.Draft {
		ui.Show(hovered.Get, func() {
			borderlessAction("x", locales.SidebarDiscardDraftShort(), "discard:"+s.ID, func() {
				hub.DiscardDraft(s.ID)
			})
		}, func() {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				theme.StaticIcon("pen", 12, theme.WarningSolid)
				ui.Text(locales.SidebarStateDraft()).Style(style.FontSize(11), style.TextColor(theme.WarningSolid), style.FontWeight(500))
			})
		})
		return
	}
	if item.Running {
		ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			theme.StaticIcon("circle-dashed", 12, theme.Cyan)
			ui.Text(func() string {
				if el := formatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
					return locales.SidebarWorking() + " " + el
				}
				return locales.SidebarWorking()
			}).Style(style.FontSize(11), style.TextColor(theme.Cyan), style.FontWeight(500), style.FontFeatures("tnum"))
		})
		return
	}
	showArchive := func() bool { return isActive() || hovered.Get() }
	ui.Show(showArchive, func() {
		borderlessAction("check", locales.SidebarSettleShort(), "settle:"+s.ID, func() {
			hub.ToggleArchiveSession(s.ID)
		})
	}, func() {
		if ic, col := stateIconAndColor(item.State); ic != "" {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				theme.StaticIcon(ic, 12, col)
				if lbl := stateLabel(item.State); lbl != "" {
					ui.Text(lbl).Style(style.FontSize(11), style.TextColor(col), style.FontWeight(500))
				}
			})
			return
		}
		ts := s.UpdatedAt
		if ts == 0 {
			ts = s.CreatedAt
		}
		if age := shortAge(ts, time.Now()); age != "" {
			ui.Text(age).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
		}
	})
}
