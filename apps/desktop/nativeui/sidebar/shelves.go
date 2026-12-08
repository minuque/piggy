package sidebar

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewShelves(st *State, hub *session.Hub) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Padding(4, 8),
		style.Gap(3),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		ui.Show(func() bool { return len(st.WorkingSig.Get()) > 0 }, func() {
			cp := ui.CollapsibleBase(st.WorkingExpanded)
			shelfTrigger(cp.Trigger, locales.SidebarWorking(), func() int { return len(st.WorkingSig.Get()) }, st.WorkingExpanded, theme.Cyan)
			cp.Panel(func(panel ui.Element) {
				panel.Style(style.Width(style.Fill))
				ui.Column().Style(style.Width(style.Fill), style.Gap(3)).Children(func() {
					ui.For(st.WorkingSig, func(s gateway.SessionMetadata) string { return s.ID }, func(s gateway.SessionMetadata) {
						viewShelfSessionRow(st, hub, s, false)
					})
				})
			})
		})

		cp := ui.CollapsibleBase(st.SettledExpanded)
		shelfTrigger(cp.Trigger, locales.SidebarSettled(), func() int { return len(st.SettledSig.Get()) }, st.SettledExpanded, style.Palette.TextMuted.Alpha(0.5))
		cp.Panel(func(panel ui.Element) {
			panel.Style(style.Width(style.Fill))
			ui.Dynamic(func() {
				settled := st.SettledSig.Get()
				if len(settled) == 0 {
					ui.Text(locales.SidebarNoSettled()).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.Padding(6, 10))
					return
				}
				limit := min(len(settled), 10)
				ui.Column().Style(style.Width(style.Fill), style.Gap(3)).Children(func() {
					for _, s := range settled[:limit] {
						viewShelfSessionRow(st, hub, s, true)
					}
					if len(settled) > limit {
						ui.Text(locales.SidebarSettledMore(len(settled)-limit)).
							Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.Padding(6, 10))
					}
				})
			})
		})
	})
}

func shelfTrigger(tr ui.Element, label string, countFn func() int, expanded *ui.Signal[bool], dot style.Color) {
	tr.Label(func() string { return fmt.Sprintf("%s %d", label, countFn()) }).
		Style(
			style.Width(style.Fill),
			style.Height(rowHeight),
			style.Padding(0, 6, 0, 10),
			style.Gap(8),
			style.Radius(8),
			style.Align(style.Center),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
		)
	tr.Children(func() {
		ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(dot))
		ui.Text(label).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted), style.Grow(1))
		ui.Text(func() string { return fmt.Sprintf("%d", countFn()) }).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Width(24), style.Height(24), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
			theme.GlyphForFunc(tr, func() string {
				if expanded.Get() {
					return "chevron-down"
				}
				return "chevron-right"
			}, 15, func() style.Color { return style.Palette.TextMuted })
		})
	})
}

func viewShelfSessionRow(st *State, hub *session.Hub, s gateway.SessionMetadata, settled bool) {
	title := hub.SessionTitle(s)
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.ActiveSel.Is(s.ID) }

	row := ui.Row().Key("shelf-item:"+s.ID).Style(
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(0, 6, 0, 10),
		style.Radius(8),
		style.Gap(8),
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
		if settled {
			m.Item(locales.SidebarRestore()).OnClick(func() {
				hub.ToggleArchiveSession(s.ID)
			})
		} else {
			m.Item(locales.SidebarSettle()).OnClick(func() {
				hub.ToggleArchiveSession(s.ID)
			})
		}
		m.Item(locales.CommonRename()).OnClick(func() {
			st.RenamingSessionID.Set(s.ID)
			st.RenameDraft.Set(title)
		})
		m.Separator()
		m.Item(locales.SidebarDeleteSession()).Danger().OnClick(func() {
			st.PendingDeleteID.Set(s.ID)
		})
	})

	row.Children(func() {
		dot := style.Palette.TextMuted
		if !settled && hub.IsSessionRunning(s.ID) {
			dot = theme.Cyan
		}
		ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(dot))
		ui.Text(title).Style(
			style.FontSize(13),
			style.MaxLines(1),
			style.Grow(1),
			style.TextColor(func() style.Color {
				if isActive() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}),
			style.FontWeight(func() style.Weight {
				if isActive() {
					return style.Semibold
				}
				return style.Regular
			}),
		)
		if settled {
			ui.Show(func() bool { return isActive() || hovered.Get() }, func() {
				ui.Toolbar(func() {
					rowAction("rotate-cw", locales.SidebarRestore()).Key("restore:" + s.ID).OnClick(func() {
						hub.ToggleArchiveSession(s.ID)
					})
				}).Label(locales.SidebarSessionActions()).Style(style.Padding(0), style.NoShrink(true))
			})
		}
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
							avatarText := ProjectMonogram(displayName())
							if r := []rune(avatarText); len(r) > 1 {
								return string(r[:1])
							}
							return avatarText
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
			ui.Column().Style(style.Width(200), style.Padding(8), style.Gap(4)).Children(func() {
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
					ui.Button(it.label).Key("prof-theme:"+it.val).Style(style.Width(style.Fill), style.Padding(4, 8)).OnClick(func() {
						if act.SetTheme != nil {
							act.SetTheme(it.val, it.ov)
						}
						st.ProfileMenuOpen.Set(false)
					})
				}
				ui.Show(func() bool {
					return !st.ConnectedSig.Get() && !st.ConnectingSig.Get() && act.Reconnect != nil
				}, func() {
					ui.Button(locales.SidebarReconnect()).Key("prof-reconnect").Style(style.Width(style.Fill), style.Padding(4, 8)).OnClick(func() {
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

func ViewSearchModal(st *State, hub *session.Hub) {
	ui.Show(st.SearchModalOpen, func() {
		resultsMemo := ui.NewMemoFunc(func() []gateway.SessionMetadata {
			st.SessionsRev.Get()
			return SearchableSessions(hub, st.SearchModalQuery.Get())
		}, nil)

		ui.Shortcut(0, ui.KeyEscape, func() {
			st.SearchModalOpen.Set(false)
		})
		ui.Shortcut(0, ui.KeyDown, func() {
			results := resultsMemo.Peek()
			if len(results) > 0 {
				st.SearchSelectedIdx.Set((st.SearchSelectedIdx.Peek() + 1) % len(results))
			}
		})
		ui.Shortcut(0, ui.KeyUp, func() {
			results := resultsMemo.Peek()
			if len(results) > 0 {
				st.SearchSelectedIdx.Set((st.SearchSelectedIdx.Peek() - 1 + len(results)) % len(results))
			}
		})

		overlay := ui.Column().Key("search-overlay").Style(
			style.Position(style.Absolute),
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(style.RGBA(0, 0, 0, 0.35)),
			style.Align(style.Center),
			style.Justify(style.Start),
			style.Padding(72, 24),
			style.ZIndex(40),
		)
		overlay.Children(func() {
			panel := ui.Column().Key("search-dialog").Style(
				style.Width(520),
				style.MaxHeight(460),
				style.Padding(12, 14),
				style.Gap(8),
				style.Radius(12),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
			)
			panel.Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.TextInput(st.SearchModalQuery).
						Placeholder(locales.SearchPlaceholder()).
						OnChange(func() {
							st.SearchSelectedIdx.Set(0)
						}).
						OnSubmit(func() {
							results := resultsMemo.Peek()
							if len(results) > 0 {
								idx := min(max(st.SearchSelectedIdx.Peek(), 0), len(results)-1)
								st.OpenFromSearch(results[idx].ID, hub)
							}
						}).
						Key("search-modal-input").
						Label(locales.SearchDialogLabel()).
						Style(style.Grow(1)).
						AutoFocus()
					ui.Toolbar(func() {
						theme.IconButton("x", locales.CommonClose()).Key("close-search-modal").OnClick(func() {
							st.SearchModalOpen.Set(false)
						})
					}).Label(locales.CommonSearch()).Style(style.Padding(0), style.NoShrink(true))
				})

				ui.Show(func() bool { return len(resultsMemo.Get()) == 0 }, func() {
					ui.Text(func() string {
						q := strings.TrimSpace(st.SearchModalQuery.Get())
						if q != "" {
							return locales.SearchNoMatchQuery(q)
						}
						return locales.SearchNoMatch()
					}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Padding(16, 8))
				}, func() {
					ui.ScrollView().Style(style.MaxHeight(360), style.Width(style.Fill)).Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
							ui.Dynamic(func() {
								results := resultsMemo.Get()
								for idx, s := range results {
									i := idx
									sess := s
									_, isArchived := hub.Archives[sess.ID]
									item := ui.Row().Key("sr:"+sess.ID).Style(
										style.Width(style.Fill),
										style.Padding(7, 10),
										style.Radius(8),
										style.Gap(8),
										style.Align(style.Center),
										style.Cursor(style.CursorPointer),
										style.Hover(style.Background(theme.HoverBg)),
										style.Background(func() style.Color {
											if st.SearchSelectedIdx.Get() == i {
												return theme.SelectedBg
											}
											return style.Transparent
										}),
									)
									item.Children(func() {
										ui.Text(ProjectMonogram(session.ProjectName(sess.Cwd))).Style(
											style.FontSize(10),
											style.FontWeight(700),
											style.TextColor(style.Palette.TextMuted),
											style.Padding(1, 4),
											style.Radius(4),
											style.Background(style.Palette.Surface),
										)
										ui.Column().Style(style.Gap(1), style.Grow(1)).Children(func() {
											ui.Text(hub.SessionTitle(sess)).Style(style.FontSize(13), style.FontWeight(500), style.MaxLines(1))
											ui.Text(session.ProjectName(sess.Cwd)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MaxLines(1))
										})
										if isArchived {
											ui.Text(locales.SidebarSettled()).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
										} else if hub.IsSessionRunning(sess.ID) {
											ui.Text(locales.SidebarWorking()).Style(style.FontSize(11), style.TextColor(theme.Cyan))
										}
									})
									item.OnClick(func() {
										st.OpenFromSearch(sess.ID, hub)
									})
								}
							})
						})
					})
				})
			})
		})
	})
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
