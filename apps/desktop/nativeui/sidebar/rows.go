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

const (
	rowHeight  = 32
	listRowGap = 3
)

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
	case d < 365*24*time.Hour:
		return locales.AgeWeeks(int(d.Hours() / (24 * 7)))
	default:
		return locales.AgeYears(int(d.Hours() / (24 * 365)))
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

func stopRowAction(label string) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(
		style.Width(24),
		style.Height(24),
		style.Padding(0),
		style.Justify(style.Center),
		style.Align(style.Center),
		style.Background(style.Transparent),
		style.BorderWidth(0),
		style.Hover(style.Background(style.Transparent)),
		style.Pressed(style.Background(style.Transparent)),
	)
	return b.Children(func() { theme.StaticIconFor(b, "square", 12, style.Palette.TextMuted, theme.DangerSolid) })
}

func closeRowAction(label string) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(
		style.Width(24),
		style.Height(24),
		style.Padding(0),
		style.Justify(style.Center),
		style.Align(style.Center),
		style.Background(style.Transparent),
		style.BorderWidth(0),
		style.Hover(style.Background(theme.DangerSolid)),
		style.Pressed(style.Background(theme.DangerSolid)),
	)
	return b.Children(func() { theme.StillGlyphFor(b, "x", 14, style.Palette.TextMuted, style.Hex("#FFFFFF")) })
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
				theme.StyleMenu(m)
				if row.Cwd != "" {
					theme.MenuItem(m, locales.SidebarNewSessionIn(row.Label), "square-pen", func() {
						hub.OpenDraftSession(row.Cwd)
					})
					if act.TogglePinnedProject != nil {
						pinLbl, pinIcon := locales.ProjectPin(), "pin"
						if row.Pinned {
							pinLbl, pinIcon = locales.ProjectUnpin(), "pin-off"
						}
						theme.MenuItem(m, pinLbl, pinIcon, func() {
							act.TogglePinnedProject(row.Cwd)
						})
					}
					if act.OpenProjectSettings != nil {
						theme.MenuItem(m, locales.SidebarProjectSettings(row.Label), "settings", func() {
							act.OpenProjectSettings(row.Cwd)
						})
					}
					if row.EmptyWorkspace {
						m.Separator()
						theme.DangerItem(m, locales.SidebarRemoveFolder(), "folder-minus", func() {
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
	isActive := func() bool { return st.SelectedSel.Is(s.ID) }
	leftPad := float32(28)
	showProjectIcon := item.Pinned && !item.HasChildren
	if item.HasChildren || showProjectIcon {
		leftPad = 8
	}

	bg := rowBg(hovered, isActive)
	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(0, 6, 0, leftPad),
		style.Gap(7),
		style.Radius(8),
		style.Align(style.Center),
		style.Hover(style.Background(theme.HoverBg)),
	}
	row := ui.Row().Style(attrs...).OnHover(hovered.Set)
	if item.Indent > 0 || item.Draft {
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			if item.Draft {
				p.StrokeDashed(r, theme.WarningSolid.Alpha(0.42), 8, 1)
			}
			if item.Indent > 0 {
				drawTreeBranch(p, r, item.HasNextSibling)
			}
		})
	}
	attachSessionContextMenu(row, st, hub, act, item)

	row.Children(func() {
		if item.HasChildren {
			fold := ui.ButtonBase().Key("fold:"+s.ID).Label(func() string {
				if st.IsFolded(s.ID, hub) {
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
						if st.IsFolded(s.ID, hub) {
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
		if item.Indent > 0 {
			theme.StaticIconFunc("git-fork", 13, func() style.Color {
				if isActive() || hovered.Get() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			})
		}
		renameableTitle(ts, st, hub, s.ID, 26, func() {
			clippedText(item.Title,
				style.FontSize(func() float32 { return bodyFontSize(ts) }),
				style.FontWeight(style.Regular),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
			)
		})
		inset := float32(0)
		if item.Draft {
			inset = 1
		}
		ui.Show(func() bool { return st.RenamingSessionID.Get() != s.ID }, func() {
			fadeTrailing(bg, 6, inset, func() {
				viewFolderSessionTrailing(ts, st, hub, item, hovered)
			})
		})
	})
}

func viewFolderSessionTrailing(ts *theme.ThemeState, st *State, hub *session.Hub, item RowItem, hovered *ui.Signal[bool]) {
	s := item.Session
	if item.Draft {
		ui.Show(hovered.Get, func() {
			borderlessAction("x", locales.SidebarDiscardDraftShort(), "discard:"+s.ID, func() {
				hub.DiscardDraft(s.ID)
			})
		}, func() {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, "pen", theme.WarningSolid)
				ui.Text(locales.SidebarStateDraft()).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.WarningSolid), style.FontWeight(500))
			})
		})
		return
	}
	if item.Running {
		ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			statusIconView(ts, "circle-dashed", theme.Cyan)
			ui.Text(func() string {
				if el := formatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
					return el
				}
				return locales.SidebarWorking()
			}).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.Cyan), style.FontWeight(500), style.FontFeatures("tnum"), style.NoWrap(true), theme.WidthTransition())
		})
		return
	}
	showArchive := hovered.Get
	ui.Show(showArchive, func() {
		borderlessAction("check", locales.SidebarSettleShort(), "settle:"+s.ID, func() {
			hub.ToggleArchiveSession(s.ID)
		})
	}, func() {
		ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			if ic, col := stateIconAndColor(item.State); ic != "" {
				statusIconView(ts, ic, col)
			} else if item.IsFork && item.Indent == 0 {
				theme.StaticIcon("git-fork", 12, style.Palette.TextMuted)
			}
			updatedAt := s.UpdatedAt
			if updatedAt == 0 {
				updatedAt = s.CreatedAt
			}
			if age := shortAge(updatedAt, time.Now()); age != "" {
				ui.Text(age).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(style.Palette.TextMuted))
			}
		})
	})
}

func viewInboxSessionCard(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.SelectedSel.Is(s.ID) }

	bg := rowBg(hovered, isActive)
	rightInset := float32(0)
	if item.Draft {
		rightInset = 1
	}
	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(54),
		style.Padding(5, 6, 5, 8),
		style.Gap(2),
		style.Justify(style.Center),
		style.Radius(8),
		style.Hover(style.Background(theme.HoverBg)),
	}
	card := ui.Column().Style(attrs...).OnHover(hovered.Set)
	card.Draw(func(p *ui.Painter, r ui.Rect) {
		if item.Draft {
			p.StrokeDashed(r, theme.WarningSolid.Alpha(0.42), 8, 1)
			return
		}
		if hovered.Get() || isActive() {
			p.Border(r, theme.InboxCardLine, 1, 8)
		}
	})
	ui.Effect(func() {
		hovered.Get()
		isActive()
		card.Repaint()
	})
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
			clippedText(item.ProjectName,
				style.FontSize(func() float32 { return dirFontSize(ts) }),
				style.FontWeight(style.Regular),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
			)
			fadeTrailing(bg, rightInset, 0, func() {
				viewInboxStateSlot(ts, st, hub, item, hovered, isActive)
			})
		})

		ui.Row().Style(style.Width(style.Fill), style.Height(22), style.Gap(6), style.Align(style.Center)).Children(func() {
			renameableTitle(ts, st, hub, s.ID, 22, func() {
				clippedText(item.Title,
					style.FontSize(func() float32 { return bodyFontSize(ts) }),
					style.FontWeight(style.Regular),
					style.TextColor(func() style.Color {
						if isActive() || hovered.Get() {
							return style.Palette.Text
						}
						return style.Palette.TextMuted
					}),
				)
			})
			ui.Show(func() bool { return st.RenamingSessionID.Get() != s.ID }, func() {
				fadeTrailing(bg, rightInset, 0, func() {
					ui.Row().Style(style.Gap(2), style.Align(style.Center), style.NoShrink(true)).Children(func() {
						viewInboxBadges(st, hub, act, s.ID)
					})
				})
			})
		})
	})
}

func viewInboxStateSlot(ts *theme.ThemeState, st *State, hub *session.Hub, item RowItem, hovered *ui.Signal[bool], isActive func() bool) {
	s := item.Session
	if item.Draft {
		ui.Show(hovered.Get, func() {
			borderlessAction("x", locales.SidebarDiscardDraftShort(), "discard:"+s.ID, func() {
				hub.DiscardDraft(s.ID)
			})
		}, func() {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, "pen", theme.WarningSolid)
				ui.Text(locales.SidebarStateDraft()).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.WarningSolid), style.FontWeight(500))
			})
		})
		return
	}
	if item.Running {
		ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			statusIconView(ts, "circle-dashed", theme.Cyan)
			ui.Text(func() string {
				if el := formatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
					return locales.SidebarWorking() + " " + el
				}
				return locales.SidebarWorking()
			}).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.Cyan), style.FontWeight(500), style.FontFeatures("tnum"), style.NoWrap(true), theme.WidthTransition())
		})
		return
	}
	showArchive := hovered.Get
	ui.Show(showArchive, func() {
		borderlessAction("check", locales.SidebarSettleShort(), "settle:"+s.ID, func() {
			hub.ToggleArchiveSession(s.ID)
		})
	}, func() {
		if ic, col := stateIconAndColor(item.State); ic != "" {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, ic, col)
				if lbl := stateLabel(item.State); lbl != "" {
					ui.Text(lbl).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(col), style.FontWeight(500))
				}
			})
			return
		}
		updatedAt := s.UpdatedAt
		if updatedAt == 0 {
			updatedAt = s.CreatedAt
		}
		if age := shortAge(updatedAt, time.Now()); age != "" {
			ui.Text(age).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
		}
	})
}
