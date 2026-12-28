package sidebar

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	shelfPanelTx   = &ui.Transition{Animation: ui.Animation{Duration: theme.MotionBase, Ease: ui.EaseOut}}
	shelfChevronTx = &ui.Transition{Animation: ui.Animation{Duration: theme.MotionBase, Ease: ui.EaseOut}, Pose: true}
)

func shelfPanelMotion() style.Attr {
	return style.Of(
		ui.Animate(shelfPanelTx),
		style.Enter(style.Collapse(true), style.Opacity(0)),
		style.Exit(style.Collapse(true), style.Opacity(0)),
	)
}

func viewShelves(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2, 0),
		style.Gap(theme.Space1),
	).Children(func() {
		hasWorking := func() bool { return len(st.WorkingSig.Get()) > 0 }
		ui.Show(hasWorking, func() {
			cp := ui.CollapsibleBase(st.WorkingExpanded)
			shelfSummaryTrigger(cp.Trigger, "shelf-working", locales.SidebarWorking(), func() int { return len(st.WorkingSig.Get()) }, st.WorkingExpanded)
			cp.Panel(func(panel ui.Element) {
				panel.Style(style.Width(style.Fill), shelfPanelMotion())
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceHalf)).Children(func() {
					ui.For(st.WorkingSig, func(r RowItem) string { return r.Session.ID }, func(r RowItem) {
						viewWorkingShelfRow(ts, st, hub, act, r)
					})
				})
			})
		})

		cp := ui.CollapsibleBase(st.SettledExpanded)
		shelfSummaryTrigger(cp.Trigger, "shelf-archived", locales.SidebarSettled(), func() int { return len(st.SettledSig.Get()) }, st.SettledExpanded)
		ui.Show(st.SessionDragged, func() { viewArchiveSlot(st, hub) })
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill), shelfPanelMotion())
			ui.Dynamic(func() {
				settled := st.SettledSig.Get()
				if len(settled) == 0 {
					kit.EmptyState(kit.EmptyStateSpec{
						Size:  kit.EmptyRow,
						Kind:  kit.EmptyAllDone,
						Title: locales.SidebarNoSettled(),
					})
					return
				}
				limit := min(len(settled), st.ArchivedLimit.Get())
				ui.ScrollView().Style(style.MaxHeight(220), style.Padding(0, scrollGutter, 0, 0), style.Margin(0, -scrollGutter, 0, 0)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceHalf)).Children(func() {
						for _, s := range settled[:limit] {
							viewArchivedShelfRow(ts, st, hub, act, s)
						}
						if len(settled) > limit {
							rem := len(settled) - limit
							more := ui.ButtonBase().Key("archived-load-more").Label(locales.SidebarShowMore(rem)).Style(
								style.Width(style.Fill),
								style.Height(theme.ControlMD),
								style.Padding(func() style.Edges { return style.Pad(0, theme.Space2, 0, titleIndent(ts)) }),
								style.Justify(style.Start),
								style.Align(style.Center),
								style.Cursor(style.CursorPointer),
								style.TextColor(style.Palette.TextMuted),
								style.Hover(style.TextColor(style.Palette.Text)),
							).OnClick(func() {
								st.ArchivedLimit.Set(st.ArchivedLimit.Peek() + archivedPageStep)
							})
							more.Children(func() {
								ui.Text(locales.SidebarShowMore(rem)).Style(theme.Text(theme.TextSM))
							})
						}
					})
				})
			})
		})
	})
}

func shelfSummaryTrigger(tr ui.Element, key, label string, countFn func() int, expanded *ui.Signal[bool]) {
	tr.Key(key).Label(func() string {
		if expanded.Get() {
			return label
		}
		return fmt.Sprintf("%s (%d)", label, countFn())
	}).Style(
		style.Width(style.Fill),
		style.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space2),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.TextColor(style.Palette.TextMuted),
		style.Hover(style.TextColor(style.Palette.Text)),
	)
	tr.Children(func() {
		ui.Text(func() string {
			if expanded.Get() {
				return label
			}
			return fmt.Sprintf("%s (%d)", label, countFn())
		}).Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightMedium), style.NoShrink(true))
		ui.Spacer()
		theme.StaticIconFor(tr, "chevron-right", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(
			theme.TextIcon(theme.TextSM),
			ui.Animate(shelfChevronTx),
			style.Dynamic(func() style.Attr {
				if expanded.Get() {
					return style.Rotate(90)
				}
				return style.Rotate(0)
			}),
		)
	})
}

func viewWorkingShelfRow(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	s := item.Session
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.ActiveSel.Is(s.ID) }

	card := ui.Column().Key("work-item:"+s.ID).Style(
		style.Width(style.Fill),
		style.Height(54),
		style.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space2),
		style.Gap(theme.SpaceHalf),
		style.Justify(style.Center),
		style.Radius(theme.RadiusSM),
		style.Cursor(style.CursorPointer),
		theme.SidebarHover(st.glass),
		style.Background(func() style.Color {
			if isActive() {
				return theme.SidebarRaisedBg(st.glass())
			}
			return style.Transparent
		}),
		theme.RaisedLift(isActive),
	).OnHover(hovered.Set).OnClick(func() {
		hub.SelectSession(s.ID)
	})
	attachSessionContextMenu(card, st, hub, act, item)

	card.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(20), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
			projectIconView(st, hub, s.ProjectDir(), nil, func() float32 { return dirFontSize(ts) })
			ui.Text(item.ProjectName).Style(
				style.FontSize(func() float32 { return dirFontSize(ts) }),
				style.FontWeight(theme.WeightRegular),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
				style.MaxLines(1),
				style.Grow(1),
			)
			ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, "circle-dashed", theme.Cyan)
				ui.Text(func() string {
					if el := session.FormatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
						return locales.SidebarWorking() + " " + el
					}
					return locales.SidebarWorking()
				}).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.Cyan), style.FontWeight(theme.WeightMedium), style.FontFeatures("tnum"), style.NoWrap(true), kit.WidthTransition())
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Height(22), style.Align(style.Center)).Children(func() {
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
		})
	})
}

func viewArchivedShelfRow(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, s gateway.SessionMetadata) {
	title := hub.SessionTitle(s)
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.ActiveSel.Is(s.ID) }

	row := ui.Row().Key("shelf-item:"+s.ID).Style(
		style.Width(style.Fill),
		style.Height(theme.ControlLG),
		style.Padding(0, theme.Space2, 0, theme.Space2),
		style.Radius(theme.RadiusSM),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		theme.SidebarHover(st.glass),
		style.Background(func() style.Color {
			if isActive() {
				return theme.SidebarRaisedBg(st.glass())
			}
			return style.Transparent
		}),
		theme.RaisedLift(isActive),
	).OnHover(hovered.Set)

	row.ContextMenu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		kit.MenuItem(m, locales.SidebarRestore(), "rotate-ccw", func() {
			hub.ToggleArchiveSession(s.ID)
		})
		kit.MenuItem(m, locales.CommonRename(), "pencil", func() {
			st.StartRename(s.ID, title)
		})
		kit.MenuItem(m, locales.SidebarCopySessionID(), "copy", func() {
			copySessionID(hub, s.ID)
		})
		if act.ExportSession != nil {
			m.Separator()
			kit.MenuItem(m, locales.SidebarExportHTML(), "download", func() {
				act.ExportSession(s.ID, "html")
			})
			kit.MenuItem(m, locales.SidebarExportJSONL(), "download", func() {
				act.ExportSession(s.ID, "jsonl")
			})
		}
		m.Separator()
		kit.DangerItem(m, locales.SidebarDeleteSession(), "trash", func() {
			st.RequestDeleteSession(s.ID)
		}).Disabled(sessionDeleteDisabled(hub, s.ID))
	})

	row.Children(func() {
		projectIconView(st, hub, s.ProjectDir(), nil, func() float32 { return dirFontSize(ts) })
		renameableTitle(ts, st, hub, s.ID, 26, func() {
			clippedTitle(st, s.ID, title,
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
		ui.Show(func() bool { return isActive() || hovered.Get() }, func() {
			borderlessAction(ts, "rotate-ccw", locales.SidebarRestoreShort(), "restore:"+s.ID, func() {
				hub.ToggleArchiveSession(s.ID)
			})
		}, func() {
			at := s.UpdatedAt
			if at == 0 {
				at = s.CreatedAt
			}
			if age := shortAge(at, time.Now()); age != "" {
				ui.Text(age).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoShrink(true))
			}
		})
	})
	row.OnClick(func() {
		hub.SelectSession(s.ID)
	})
}

func viewFooter(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Row().Style(
		style.Padding(theme.Space2, 0, 0, 0),
		style.Gap(theme.Space2),
		style.Align(style.Center),
	).Children(func() {
		ui.Toolbar(func() {
			settings := theme.IconButton("settings", locales.SettingsTitle()).Key("open-settings").OnClick(func() {
				if act.OpenSettings != nil {
					act.OpenSettings()
				}
			})
			theme.ShortcutTooltip(ts, settings, locales.SettingsTitle, kit.KeybindingHint(hub.KeyFor, "piggy.settings.toggle"))
			usageBtn := ui.Button("").Key("open-usage").Label(locales.UsageTitle()).Tooltip(locales.UsageTitle()).Style(
				style.Padding(theme.IconButtonPad),
				style.Background(style.Transparent),
				style.BorderWidth(0),
				style.Cursor(style.CursorPointer),
				style.Hover(style.Background(theme.HoverBg)),
				style.Pressed(style.Background(style.Palette.SurfacePressed)),
			).OnClick(func() {
				if act.OpenUsage != nil {
					act.OpenUsage()
				}
			})
			usageBtn.Children(func() {
				theme.StaticIconFor(usageBtn, "bar-chart-2", theme.IconXL, style.Palette.TextMuted, style.Palette.Text)
			})
			theme.ShortcutTooltip(ts, usageBtn, locales.UsageTitle, kit.KeybindingHint(hub.KeyFor, "piggy.usage.toggle"))
			if act.HasPickDirectory && act.PickAndCreate != nil {
				theme.IconButton("folder-plus", locales.SidebarPickFolder()).Key("pick-dir").OnClick(func() {
					act.PickAndCreate()
				})
			}
		}).Label(locales.SidebarActions()).Style(style.Padding(0), style.NoShrink(true))
		ui.Spacer()
		ui.Show(func() bool {
			return act.Update != nil && act.ApplyUpdate != nil && act.Update().Latest != ""
		}, func() { viewUpdateButton(act) })
	})
}

func viewUpdateButton(act Actions) {
	label := func() string { return locales.AboutUpdateAvailable(act.Update().Latest) }
	ui.ButtonBase().Key("update-apply").Label(label).Tooltip(label).Style(
		style.Padding(theme.Space1, theme.Space3),
		style.Radius(theme.RadiusFull),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Background(theme.AccentSubtle),
		style.Hover(style.Background(style.Palette.Accent.Alpha(0.2))),
		style.Pressed(style.Background(style.Palette.Accent.Alpha(0.28))),
	).OnClick(act.ApplyUpdate).Children(func() {
		ui.Text(func() string { return locales.SidebarUpdateTo(act.Update().Latest) }).Style(
			theme.Text(theme.TextSM),
			style.FontWeight(theme.WeightMedium),
			style.TextColor(theme.AccentInk),
			style.SingleLine(true),
		)
	})
}
