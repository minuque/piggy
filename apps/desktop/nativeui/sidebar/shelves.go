package sidebar

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	shelfPanelTx   = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
	shelfChevronTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}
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
		style.Padding(6, 8),
		style.Gap(4),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		hasWorking := func() bool { return len(st.WorkingSig.Get()) > 0 }
		ui.Show(hasWorking, func() {
			cp := ui.CollapsibleBase(st.WorkingExpanded)
			shelfSummaryTrigger(cp.Trigger, "shelf-working", locales.SidebarWorking(), func() int { return len(st.WorkingSig.Get()) }, st.WorkingExpanded)
			cp.Panel(func(panel ui.Element) {
				panel.Style(style.Width(style.Fill), shelfPanelMotion())
				ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
					ui.For(st.WorkingSig, func(r RowItem) string { return r.Session.ID }, func(r RowItem) {
						viewWorkingShelfRow(ts, st, hub, act, r)
					})
				})
			})
		})

		cp := ui.CollapsibleBase(st.SettledExpanded)
		shelfSummaryTrigger(cp.Trigger, "shelf-archived", locales.SidebarSettled(), func() int { return len(st.SettledSig.Get()) }, st.SettledExpanded)
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill), shelfPanelMotion())
			ui.Dynamic(func() {
				settled := st.SettledSig.Get()
				if len(settled) == 0 {
					ui.Text(locales.SidebarNoSettled()).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.Padding(4, 8))
					return
				}
				limit := min(len(settled), st.ArchivedLimit.Get())
				ui.ScrollView().Style(style.MaxHeight(220), style.Width(style.Fill)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
						for _, s := range settled[:limit] {
							viewArchivedShelfRow(ts, st, hub, act, s)
						}
						if len(settled) > limit {
							rem := len(settled) - limit
							more := ui.ButtonBase().Key("archived-load-more").Label(locales.SidebarShowMore(rem)).Style(
								style.Width(style.Fill),
								style.Height(28),
								style.Padding(0, 6, 0, 29),
								style.Justify(style.Start),
								style.Align(style.Center),
								style.Cursor(style.CursorPointer),
								style.TextColor(style.Palette.TextMuted),
								style.Hover(style.TextColor(style.Palette.Text)),
							).OnClick(func() {
								st.ArchivedLimit.Set(st.ArchivedLimit.Peek() + archivedPageStep)
							})
							more.Children(func() {
								ui.Text(locales.SidebarShowMore(rem)).Style(style.FontSize(12))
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
		style.Padding(3, 6, 3, 8),
		style.Gap(6),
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
		}).Style(style.FontSize(12), style.FontWeight(500), style.NoShrink(true))
		ui.Spacer()
		theme.StaticIconFor(tr, "chevron-right", 13, style.Palette.TextMuted, style.Palette.Text).Style(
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
		style.Padding(5, 6, 5, 8),
		style.Gap(2),
		style.Justify(style.Center),
		style.Radius(7),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(theme.HoverBg)),
		style.Background(func() style.Color {
			if isActive() {
				return theme.SelectedBg
			}
			return style.Transparent
		}),
	).OnHover(hovered.Set).OnClick(func() {
		hub.SelectSession(s.ID)
	})
	attachSessionContextMenu(card, st, hub, act, item)

	card.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(20), style.Gap(6), style.Align(style.Center)).Children(func() {
			projectIconView(st, hub, s.Cwd, nil, func() float32 { return dirFontSize(ts) })
			ui.Text(item.ProjectName).Style(
				style.FontSize(func() float32 { return dirFontSize(ts) }),
				style.FontWeight(style.Regular),
				style.TextColor(func() style.Color {
					if isActive() || hovered.Get() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
				style.MaxLines(1),
				style.Grow(1),
			)
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				statusIconView(ts, "circle-dashed", theme.Cyan)
				ui.Text(func() string {
					if el := formatElapsedShort(item.StartedAt, st.ClockSig.Get()); el != "" {
						return locales.SidebarWorking() + " " + el
					}
					return locales.SidebarWorking()
				}).Style(style.FontSize(func() float32 { return statusFontSize(ts) }), style.TextColor(theme.Cyan), style.FontWeight(500), style.FontFeatures("tnum"))
			})
		})
		ui.Text(item.Title).Style(
			style.FontSize(func() float32 { return bodyFontSize(ts) }),
			style.FontWeight(style.Regular),
			style.MaxLines(1),
			style.TextColor(func() style.Color {
				if isActive() || hovered.Get() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}),
		)
	})
}

func viewArchivedShelfRow(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, s gateway.SessionMetadata) {
	title := hub.SessionTitle(s)
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.ActiveSel.Is(s.ID) }

	row := ui.Row().Key("shelf-item:"+s.ID).Style(
		style.Width(style.Fill),
		style.Height(32),
		style.Padding(0, 6, 0, 8),
		style.Radius(7),
		style.Gap(7),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(theme.HoverBg)),
		style.Background(func() style.Color {
			if isActive() {
				return theme.SelectedBg
			}
			return style.Transparent
		}),
	).OnHover(hovered.Set)

	row.ContextMenu(func(m *ui.Menu) {
		theme.StyleMenu(m)
		m.Item(locales.SidebarRestore()).Icon(theme.MenuIcon("rotate-ccw")).OnClick(func() {
			hub.ToggleArchiveSession(s.ID)
		})
		m.Item(locales.CommonRename()).Icon(theme.MenuIcon("pen")).OnClick(func() {
			st.RenamingSessionID.Set(s.ID)
			st.RenameDraft.Set(title)
		})
		if act.ExportSession != nil {
			m.Separator()
			m.Item(locales.SidebarExportHTML()).Icon(theme.MenuIcon("download")).OnClick(func() {
				act.ExportSession(s.ID, "html")
			})
			m.Item(locales.SidebarExportJSONL()).Icon(theme.MenuIcon("download")).OnClick(func() {
				act.ExportSession(s.ID, "jsonl")
			})
		}
		m.Separator()
		m.Item(locales.SidebarDeleteSession()).Icon(theme.MenuIcon("trash-2")).Danger().OnClick(func() {
			st.PendingDeleteID.Set(s.ID)
		})
	})

	row.Children(func() {
		projectIconView(st, hub, s.Cwd, nil, func() float32 { return dirFontSize(ts) })
		ui.Text(title).Style(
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
		ui.Show(func() bool { return isActive() || hovered.Get() }, func() {
			borderlessAction("rotate-ccw", locales.SidebarRestoreShort(), "restore:"+s.ID, func() {
				hub.ToggleArchiveSession(s.ID)
			})
		}, func() {
			ts := s.UpdatedAt
			if ts == 0 {
				ts = s.CreatedAt
			}
			if age := shortAge(ts, time.Now()); age != "" {
				ui.Text(age).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
			}
		})
	})
	row.OnClick(func() {
		hub.SelectSession(s.ID)
	})
}

func viewFooter(st *State, hub *session.Hub, act Actions) {
	ui.Row().Style(
		style.Padding(6),
		style.Gap(8),
		style.Align(style.Center),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		displayName := func() string {
			name := strings.TrimSpace(st.UserNameSig.Get())
			if name == "" {
				return "Piggy"
			}
			return name
		}
		statusText := func() string {
			if st.ConnectedSig.Get() {
				return locales.SidebarSessionCount(st.RootCountSig.Get())
			}
			if st.ConnectingSig.Get() {
				return locales.SidebarConnecting()
			}
			return locales.SidebarDisconnected()
		}
		dotColor := func() style.Color {
			if st.ConnectedSig.Get() {
				return style.Palette.Success
			}
			if st.ConnectingSig.Get() {
				return theme.Cyan
			}
			if st.ConnErrorSig.Get() != "" {
				return theme.DangerSolid
			}
			return style.Palette.TextMuted
		}

		var profileBtn ui.Element
		profileLabel := func() string { return displayName() + " · " + statusText() }
		ui.Toolbar(func() {
			profileBtn = ui.Button("").Key("profile-menu").Label(profileLabel).Tooltip(profileLabel).OnClick(func() {
				st.ProfileMenuOpen.Set(!st.ProfileMenuOpen.Peek())
			})
			profileBtn.Children(func() {
				ui.Box().Style(style.Width(24), style.Height(24)).Children(func() {
					ui.Row().Style(
						style.Width(24),
						style.Height(24),
						style.Radius(12),
						style.Background(theme.SelectedBg),
						style.Justify(style.Center),
						style.Align(style.Center),
					).Children(func() {
						ui.Text(func() string {
							return userInitial(displayName())
						}).Style(style.FontSize(11), style.FontWeight(700), style.TextColor(style.Palette.Accent))
					})
					ui.Box().Style(
						style.Position(style.Absolute),
						style.Right(-1),
						style.Bottom(-1),
						style.Width(9),
						style.Height(9),
						style.Radius(5),
						style.Background(dotColor),
						style.BorderWidth(2),
						style.BorderColor(theme.SidebarBg),
					)
				})
			})
		}).Label(locales.SidebarAccount()).Style(style.Padding(0), style.NoShrink(true))
		ui.Spacer()

		ui.Popover(profileBtn, st.ProfileMenuOpen, func(panel ui.Element) {
			panel.Style(style.Radius(12))
			ui.Column().Style(style.Width(200), style.Gap(4)).Children(func() {
				ui.Text(locales.SidebarThemeHeading()).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.Padding(2, 6))
				for _, item := range []struct {
					label string
					val   string
					ov    int
				}{
					{locales.ThemeSystem(), "auto", 0},
					{locales.ThemeLight(), "light", 1},
					{locales.ThemeDark(), "dark", 2},
				} {
					it := item
					ui.Button(it.label).Key("prof-theme:"+it.val).Style(style.Width(style.Fill), style.Padding(4, 8), style.Radius(8)).OnClick(func() {
						if act.SetTheme != nil {
							act.SetTheme(it.val, it.ov)
						}
						st.ProfileMenuOpen.Set(false)
					})
				}
				ui.Show(func() bool {
					return !st.ConnectedSig.Get() && !st.ConnectingSig.Get() && act.Reconnect != nil
				}, func() {
					ui.Button(locales.SidebarReconnect()).Key("prof-reconnect").Style(style.Width(style.Fill), style.Padding(4, 8), style.Radius(8)).OnClick(func() {
						st.ProfileMenuOpen.Set(false)
						act.Reconnect()
					})
				})
			})
		})

		showUpdate := func() bool {
			if act.Update == nil || act.ApplyUpdate == nil {
				return false
			}
			p := act.Update().Phase
			return p == "available" || p == "downloading" || p == "ready"
		}
		ui.DynamicOn(showUpdate, func(withUpdate bool) {
			ui.Toolbar(func() {
				if withUpdate {
					viewUpdateButton(act)
				}
				if act.HasPickDirectory && act.PickAndCreate != nil {
					theme.IconButton("folder-plus", locales.SidebarPickFolder()).Key("pick-dir").OnClick(func() {
						act.PickAndCreate()
					})
				}
				theme.IconButton("settings", locales.SettingsTitle()).Key("open-settings").OnClick(func() {
					if act.OpenSettings != nil {
						act.OpenSettings()
					}
				})
			}).Label(locales.SidebarActions()).Style(style.Padding(0), style.NoShrink(true))
		})
	})
}

func userInitial(name string) string {
	for _, r := range strings.TrimSpace(name) {
		return strings.ToUpper(string(r))
	}
	return "P"
}

func viewUpdateButton(act Actions) {
	theme.ProgressIconButton(func() string {
		if act.Update().Phase == "ready" {
			return "rotate-cw"
		}
		return "arrow-down"
	}, func() string {
		up := act.Update()
		switch up.Phase {
		case "ready":
			return locales.SidebarUpdateInstall(up.Latest)
		case "downloading":
			return locales.SidebarUpdateDownloading(fmt.Sprintf("%d", int(up.Progress*100)))
		}
		return locales.SidebarUpdateDownload(up.Latest)
	}, func() float64 {
		if up := act.Update(); up.Phase == "downloading" {
			return up.Progress
		}
		return -1
	}).Key("update-apply").OnClick(act.ApplyUpdate)
}
