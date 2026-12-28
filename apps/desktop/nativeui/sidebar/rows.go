package sidebar

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	rowHeight  = theme.ControlLG
	listRowGap = theme.Space1

	scrollGutter = theme.Space2
	contentInset = theme.Space1
)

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
		style.Width(theme.ControlSM),
		style.Height(theme.ControlSM),
		style.Padding(0),
		style.Justify(style.Center),
		style.Align(style.Center),
	)
	return b.Children(func() { theme.MutedGlyphFor(b, icon, theme.IconMD) })
}

func stopRowAction(label string) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(
		style.Width(theme.ControlSM),
		style.Height(theme.ControlSM),
		style.Padding(0),
		style.Justify(style.End),
		style.Align(style.Center),
		style.Background(style.Transparent),
		style.BorderWidth(0),
		style.Hover(style.Background(style.Transparent)),
		style.Pressed(style.Background(style.Transparent)),
	)
	return b.Children(func() {
		theme.StaticIconFor(b, "square", theme.IconLG, style.Palette.TextMuted, style.Palette.Danger).Style(style.MarginRight(-3.3))
	})
}

func borderlessAction(ts *theme.ThemeState, icon, label, key string, onClick func()) {
	borderlessButton(ts, icon, label, key, true, onClick)
}

func borderlessIconAction(ts *theme.ThemeState, icon, label, key string, onClick func()) {
	borderlessButton(ts, icon, label, key, false, onClick)
}

func borderlessButton(ts *theme.ThemeState, icon, label, key string, showLabel bool, onClick func()) {
	btn := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		style.Height(func() float32 { return statusIconSize(ts) + 4 }),
		style.Padding(0, theme.SpaceHalf),
		style.Gap(theme.Space1),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text)),
		style.NoShrink(true),
	).OnClick(onClick)
	btn.Children(func() {
		ui.Dynamic(func() {
			theme.StaticIconFor(btn, icon, statusIconSize(ts), style.Palette.TextMuted, style.Palette.Text)
		})
		if showLabel {
			ui.Text(label).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.FontWeight(theme.WeightMedium), style.NoShrink(true))
		}
	})
}

func viewGroupHeader(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, row RowItem) {
	hovered := ui.NewSignal(false)
	ui.Box().Style(style.Width(style.Fill)).Children(func() {
		attrs := []style.Attr{
			style.Width(style.Fill),
			style.Height(rowHeight),
			style.Padding(0, theme.Space2, 0, theme.Space2),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.Radius(theme.RadiusMD),
		}
		if row.Project {
			attrs = append(attrs, style.Cursor(style.CursorPointer), theme.SidebarHover(st.glass))
		}
		hdr := ui.Row().Style(attrs...)
		if row.Project {
			hdr.Label(row.Label).OnHover(hovered.Set).OnClick(func() {
				st.ToggleCollapsed(row.Label, hub)
			})
			hdr.ContextMenu(func(m *ui.Menu) {
				kit.StyleMenu(m)
				if row.Cwd != "" {
					kit.MenuItem(m, locales.CreateSession(), "square-pen", func() {
						hub.OpenDraftSession(row.Cwd)
					})
					if act.TogglePinnedProject != nil {
						pinLbl, pinIcon := locales.ProjectPin(), "pin"
						if row.Pinned {
							pinLbl, pinIcon = locales.ProjectUnpin(), "pin-off"
						}
						kit.MenuItem(m, pinLbl, pinIcon, func() {
							act.TogglePinnedProject(row.Cwd)
						})
					}
					if act.OpenProjectSettings != nil {
						kit.MenuItem(m, locales.ProjectSettings(), "settings", func() {
							act.OpenProjectSettings(row.Cwd)
						})
					}
					if row.EmptyWorkspace {
						m.Separator()
						kit.DangerItem(m, locales.SidebarRemoveFolder(), "folder-minus", func() {
							st.RemoveWorkspace(row.Cwd, hub)
						})
					}
				}
			})
		}
		hdr.Children(func() {
			if !row.Project {
				theme.StaticIcon("pin", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
				ui.Text(fmt.Sprintf("%s (%d)", locales.SidebarPinned(), row.Count)).Style(
					theme.Text(theme.TextSM),
					style.FontWeight(theme.WeightMedium),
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
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.Space1)).Children(func() {
				kit.CutTip(ui.Text(row.Label).Style(
					style.FontSize(func() float32 { return dirFontSize(ts) }),
					style.FontWeight(theme.WeightMedium),
					style.TextColor(func() style.Color {
						if !isCollapsed() || hovered.Get() {
							return style.Palette.Text
						}
						return style.Palette.TextMuted
					}),
					style.MaxLines(1),
					style.MinWidth(0),
				))
				ui.Show(func() bool { return isCollapsed() && row.Count > 0 }, func() {
					ui.Textf("(%d)", row.Count).Style(
						style.FontSize(func() float32 { return max(10.5, dirFontSize(ts)-1) }),
						style.TextColor(style.Palette.TextMuted),
						style.NoShrink(true),
					)
				})
			})
			if row.Pinned {
				theme.StaticIcon("pin", theme.IconMD, style.Palette.TextMuted).Style(theme.InlineIcon(func() float32 { return dirFontSize(ts) }))
			}
			ui.Show(func() bool { return isCollapsed() && row.HiddenState != "" }, func() {
				if ic, col := kit.StateIcon(row.HiddenState); ic != "" {
					theme.StaticIcon(ic, theme.IconMD, col).Style(theme.InlineIcon(func() float32 { return dirFontSize(ts) }))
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
			theme.StaticIcon("chevron-right", theme.IconMD, style.Palette.TextMuted).Style(
				theme.InlineIcon(func() float32 { return dirFontSize(ts) }),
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

func viewMoreRow(ts *theme.ThemeState, st *State, hub *session.Hub, row RowItem) {
	btn := ui.ButtonBase().Key("more:"+row.Label).Label(locales.SidebarShowMore(row.Count)).Style(
		style.Width(style.Fill),
		style.Height(theme.ControlMD),
		style.Padding(func() style.Edges { return style.Pad(0, theme.Space2, 0, titleIndent(ts)) }),
		style.Justify(style.Start),
		style.Align(style.Center),
		style.Radius(theme.RadiusSM),
		style.Cursor(style.CursorPointer),
		style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text)),
	).OnClick(func() {
		st.ExpandFolder(row.Label, hub)
	})
	btn.Children(func() {
		ui.Text(locales.SidebarShowMore(row.Count)).Style(theme.Text(theme.TextSM), style.MaxLines(1))
	})
}

func viewFolderSessionRow(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.SelectedSel.Is(s.ID) }
	showProjectIcon := item.Pinned && !item.HasChildren
	leftPad := func() float32 {
		if item.HasChildren || showProjectIcon {
			return theme.Space2
		}
		return titleIndent(ts)
	}

	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(func() style.Edges { return style.Pad(0, theme.Space2, 0, leftPad()) }),
		style.Gap(theme.Space2),
		style.Radius(theme.RadiusMD),
		style.Align(style.Center),
		theme.SidebarHover(st.glass),
		theme.RaisedLift(isActive),
	}
	row := ui.Row().Style(attrs...).OnHover(hovered.Set)
	if item.Indent > 0 || item.Draft || item.UnsentDraft {
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			if item.Draft || item.UnsentDraft {
				p.StrokeDashed(r, theme.Line(style.Palette.Warning), 8, 1)
			}
			if item.Indent > 0 {
				drawTreeBranch(p, r, leadIconSize(ts), !st.treeTails.Get()[item.Key()])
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
				style.Width(func() float32 { return leadIconSize(ts) }),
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
				theme.StaticIconFor(fold, "chevron-right", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(
					theme.InlineIcon(func() float32 { return dirFontSize(ts) }),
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
			projectIconView(st, hub, s.ProjectDir(), nil, func() float32 { return dirFontSize(ts) })
		}
		if item.Indent > 0 {
			theme.GlyphFunc(func() string { return "split" }, theme.IconMD, func() style.Color {
				if isActive() || hovered.Get() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}).Style(theme.InlineIcon(func() float32 { return bodyFontSize(ts) }))
		}
		renameableTitle(ts, st, hub, s.ID, 26, func() {
			clippedTitle(st, s.ID, item.Title,
				style.FontSize(func() float32 { return bodyFontSize(ts) }),
				style.FontWeight(theme.WeightRegular),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
			)
		})
		ui.Show(func() bool { return st.RenamingSessionID.Get() != s.ID }, func() {
			trailing(func() {
				viewFolderSessionTrailing(ts, st, hub, item, hovered)
			})
		})
	})
}

func viewFolderSessionTrailing(ts *theme.ThemeState, st *State, hub *session.Hub, item RowItem, hovered *ui.Signal[bool]) {
	s := item.Session
	if item.Draft {
		ui.Show(hovered.Get, func() {
			borderlessAction(ts, "x", locales.SidebarDiscardDraftShort(), "discard:"+s.ID, func() {
				hub.DiscardDraft(s.ID)
			})
		}, func() {
			ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, "pen", style.Palette.Warning)
				ui.Text(locales.SidebarStateDraft()).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(style.Palette.Warning), style.FontWeight(theme.WeightMedium))
			})
		})
		return
	}
	if item.Running {
		ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			statusIconView(ts, "circle-dashed", theme.Cyan)
			ui.Text(func() string {
				if el := session.FormatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
					return el
				}
				return locales.SidebarWorking()
			}).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.Cyan), style.FontWeight(theme.WeightMedium), style.FontFeatures("tnum"), style.NoWrap(true), kit.WidthTransition())
		})
		return
	}
	showArchive := hovered.Get
	ui.Show(showArchive, func() {
		viewHoverActions(ts, hub, item)
	}, func() {
		ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			if ic, col := kit.StateIcon(item.State); ic != "" {
				statusIconView(ts, ic, col)
			} else if item.IsFork && item.Indent == 0 {
				theme.Glyph("split", theme.IconMD, style.Palette.TextMuted).Style(theme.InlineIcon(func() float32 { return statusFontSize(ts) }))
			}
			updatedAt := s.UpdatedAt
			if updatedAt == 0 {
				updatedAt = s.CreatedAt
			}
			if age := shortAge(updatedAt, time.Now()); age != "" {
				ui.Text(age).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoShrink(true))
			}
		})
	})
}

func viewInboxSessionCard(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.SelectedSel.Is(s.ID) }

	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(54),
		style.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space2),
		style.Gap(theme.SpaceHalf),
		style.Justify(style.Center),
		style.Radius(theme.RadiusMD),
		theme.SidebarHover(st.glass),
		theme.RaisedLift(isActive),
	}
	card := ui.Column().Style(attrs...).OnHover(hovered.Set)
	if item.Draft || item.UnsentDraft {
		card.Draw(func(p *ui.Painter, r ui.Rect) {
			p.StrokeDashed(r, theme.Line(style.Palette.Warning), 8, 1)
		})
	}
	attachSessionContextMenu(card, st, hub, act, item)

	card.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(20), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			projectIconView(st, hub, s.ProjectDir(), nil, func() float32 { return dirFontSize(ts) })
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
						theme.StaticIcon("pin-off", theme.IconMD, style.Palette.Text).Style(theme.InlineIcon(func() float32 { return dirFontSize(ts) }))
					}, func() {
						theme.StaticIcon("pin", theme.IconMD, style.Palette.TextMuted).Style(theme.InlineIcon(func() float32 { return dirFontSize(ts) }))
					})
				})
			}
			clippedText(item.ProjectName,
				style.FontSize(func() float32 { return dirFontSize(ts) }),
				style.FontWeight(theme.WeightRegular),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
			)
			trailing(func() {
				viewInboxStateSlot(ts, st, hub, item, hovered, isActive)
			})
		})

		ui.Row().Style(style.Width(style.Fill), style.Height(22), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			renameableTitle(ts, st, hub, s.ID, 22, func() {
				clippedTitle(st, s.ID, item.Title,
					style.FontSize(func() float32 { return bodyFontSize(ts) }),
					style.FontWeight(theme.WeightRegular),
					style.TextColor(func() style.Color {
						if isActive() || hovered.Get() {
							return style.Palette.Text
						}
						return style.Palette.TextMuted
					}),
				)
			})
			ui.Show(func() bool { return st.RenamingSessionID.Get() != s.ID }, func() {
				trailing(func() {
					ui.Row().Style(style.Gap(theme.SpaceHalf), style.Align(style.Center), style.NoShrink(true)).Children(func() {
						viewInboxBadges(st, hub, act, s.ID)
					})
				})
			})
		})
	})
}

func viewHoverActions(ts *theme.ThemeState, hub *session.Hub, item RowItem) {
	s := item.Session
	ui.Row().Style(style.Gap(theme.SpaceHalf), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		if item.UnsentDraft {
			borderlessIconAction(ts, "x", locales.SidebarDiscardDraft(), "discard:"+s.ID, func() {
				hub.DiscardDraft(s.ID)
			})
		}
		borderlessAction(ts, "check", locales.SidebarSettleShort(), "settle:"+s.ID, func() {
			hub.ToggleArchiveSession(s.ID)
		})
	})
}

func viewInboxStateSlot(ts *theme.ThemeState, st *State, hub *session.Hub, item RowItem, hovered *ui.Signal[bool], isActive func() bool) {
	s := item.Session
	if item.Draft {
		ui.Show(hovered.Get, func() {
			borderlessAction(ts, "x", locales.SidebarDiscardDraftShort(), "discard:"+s.ID, func() {
				hub.DiscardDraft(s.ID)
			})
		}, func() {
			ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, "pen", style.Palette.Warning)
				ui.Text(locales.SidebarStateDraft()).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(style.Palette.Warning), style.FontWeight(theme.WeightMedium))
			})
		})
		return
	}
	if item.Running {
		ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			statusIconView(ts, "circle-dashed", theme.Cyan)
			ui.Text(func() string {
				if el := session.FormatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
					return locales.SidebarWorking() + " " + el
				}
				return locales.SidebarWorking()
			}).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.Cyan), style.FontWeight(theme.WeightMedium), style.FontFeatures("tnum"), style.NoWrap(true), kit.WidthTransition())
		})
		return
	}
	showArchive := hovered.Get
	ui.Show(showArchive, func() {
		viewHoverActions(ts, hub, item)
	}, func() {
		if ic, col := kit.StateIcon(item.State); ic != "" {
			ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, ic, col)
				if lbl := stateLabel(item.State); lbl != "" {
					ui.Text(lbl).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(col), style.FontWeight(theme.WeightMedium))
				}
			})
			return
		}
		updatedAt := s.UpdatedAt
		if updatedAt == 0 {
			updatedAt = s.CreatedAt
		}
		if age := shortAge(updatedAt, time.Now()); age != "" {
			ui.Text(age).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoShrink(true))
		}
	})
}
