package sidebar

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Actions struct {
	HasPickDirectory    bool
	PickAndCreate       func()
	Reconnect           func()
	OpenSettings        func()
	OpenUsage           func()
	OpenArchive         func(projectDir string)
	OpenProjectSettings func(cwd string)
	TogglePinnedProject func(cwd string)
	SetPinnedProjects   func(next []string)
	DeleteSession       func(id string, discardFiles bool)
	OpenPath            func(path string)
	ExportSession       func(id, format string)
	Update              func() UpdateInfo
	ApplyUpdate         func()
	OpenChild           func(sessionID, kind, id string)
	CloseChild          func(sessionID, kind, id string)
	ShowChat            func()
	OpenDaily           func()
	DragSession         func(meta gateway.SessionMetadata, on bool)
}

func ProjectIconSpec(hub *session.Hub, cwd string) theme.ProjectIconSpec {
	if hub == nil {
		return theme.ProjectIconSpec{}
	}
	ic, _ := session.ProjectIconFor(hub.Prefs, cwd)
	return theme.ProjectIconSpec(ic)
}

func projectIconView(st *State, hub *session.Hub, cwd string, expanded func() bool, textSize func() float32) {
	ui.Dynamic(func() {
		st.IconsRev.Get()
		isExp := false
		if expanded != nil {
			isExp = expanded()
		}
		theme.ProjectIcon(ProjectIconSpec(hub, cwd), isExp, theme.InlineIconSize(textSize()))
	})
}

type UpdateInfo struct {
	Latest string
}

func bodyFontSize(ts *theme.ThemeState) float32 {
	if ts == nil {
		return 14
	}
	return ts.UISize.Get()
}

func dirFontSize(ts *theme.ThemeState) float32 {
	return max(11, bodyFontSize(ts)-1)
}

func leadIconSize(ts *theme.ThemeState) float32 {
	return theme.InlineIconSize(dirFontSize(ts))
}

func titleIndent(ts *theme.ThemeState) float32 {
	return theme.Space2 + leadIconSize(ts) + theme.Space2
}

func statusFontSize(ts *theme.ThemeState) float32 {
	return max(11, dirFontSize(ts)-1)
}

func statusIconSize(ts *theme.ThemeState) float32 {
	return theme.InlineIconSize(statusFontSize(ts))
}

func statusIconView(ts *theme.ThemeState, name string, col style.Color) {
	ui.Dynamic(func() {
		theme.StaticIcon(name, statusIconSize(ts), col)
	})
}

type listLook struct {
	mode  string
	glass bool
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	c := ui.Current()
	bar := c.TitleBar()
	st.glass = theme.GlassMaterial(ts)

	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Padding(0, contentInset, 0, 0),
	).Children(func() {
		var filterBtn ui.Element
		ui.Row().Style(
			style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
			style.Padding(func() style.Edges {
				return style.Pad(0, 0, 0, bar.Get().Left+st.ToggleWidth.Get())
			}),
			style.Align(style.Center),
		).DragWindow().Children(func() {
			ui.Toolbar(func() {
				ui.Spacer()
				filterBtn = theme.IconButtonFunc(
					func() string { return "filter" },
					func() string {
						if n := st.ScopeFilterCount.Get(); n > 0 {
							return locales.SidebarFilterCount(n)
						}
						return locales.SidebarFilter()
					},
					func() bool { return st.ScopeFilterCount.Get() > 0 },
				).Key("scope-filter").OnClick(func() {
					st.ScopeMenuOpen.Set(!st.ScopeMenuOpen.Peek())
				})
				search := theme.IconButton("search", locales.SidebarSearch()).Key("open-search").OnClick(st.OpenSearch)
				theme.ShortcutTooltip(ts, search, locales.SidebarSearch, kit.KeybindingHint(hub.KeyFor, "piggy.search"))
				newSession := theme.IconButton("square-pen", locales.NewSession()).Key("new-session").OnClick(func() {
					st.OpenProjectPicker(hub)
				})
				theme.ShortcutTooltip(ts, newSession, locales.NewSession, kit.KeybindingHint(hub.KeyFor, "piggy.session.new"))
			}).Label(locales.SidebarSessions()).Style(style.Padding(0), style.Width(style.Fill))
		})
		ui.PopoverBase(filterBtn, st.ScopeMenuOpen, func(panel ui.Element) {
			panel.Style(
				style.Width(280),
				style.MaxHeight(400),
				theme.PopoverSurface(),
				kit.PopoverMotion(ui.SideBottom),
				style.Overflow(style.Clip),
			)
			viewScopeMenu(ts, st, hub, act)
		}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 6})

		if st.BetaEntries {
			viewDispatcherEntry(ts, st, hub, act)
			viewDailyEntry(ts, st, hub, act)
		}

		ui.Show(func() bool { return len(st.RowsSig.Get()) == 0 }, func() {
			ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Padding(theme.Space3, 0)).Children(func() {
				ui.Dynamic(func() {
					switch {
					case st.ConnectingSig.Get():
						kit.Skeleton(kit.SkeletonList)
					case st.ConnErrorSig.Get() != "":
						var retry *kit.EmptyAction
						if act.Reconnect != nil {
							retry = &kit.EmptyAction{
								Label:   locales.EmptyReconnect(),
								Key:     "empty-reconnect",
								Retry:   true,
								Busy:    st.ConnectingSig.Get,
								OnClick: act.Reconnect,
							}
						}
						kit.EmptyState(kit.EmptyStateSpec{
							Key:     "sidebar-empty-offline",
							Size:    kit.EmptyCard,
							Kind:    kit.EmptyFailed,
							Icon:    "wifi-off",
							Title:   locales.EmptySidebarOffline(),
							Primary: retry,
						})
					case st.ScopeFilterCount.Get() > 0:
						kit.EmptyState(kit.EmptyStateSpec{
							Key:          "sidebar-empty-filtered",
							Size:         kit.EmptyCard,
							Kind:         kit.EmptyNoResults,
							Icon:         "filter",
							Title:        locales.EmptySidebarFiltered(),
							LiveAnnounce: true,
							Primary: &kit.EmptyAction{
								Label:   locales.EmptyClearFilters(),
								Key:     "empty-clear-scope",
								OnClick: func() { st.ClearScope(hub) },
							},
						})
					case st.RootCountSig.Get() > 0:
						kit.EmptyState(kit.EmptyStateSpec{
							Key:   "sidebar-empty-done",
							Size:  kit.EmptyCard,
							Kind:  kit.EmptyAllDone,
							Icon:  "archive",
							Title: locales.SidebarAllSettled(),
						})
					default:
						kit.EmptyState(kit.EmptyStateSpec{
							Key:   "sidebar-empty-first",
							Size:  kit.EmptyCard,
							Kind:  kit.EmptyFirstUse,
							Icon:  "message-square",
							Title: locales.SidebarEmpty(),
							Primary: &kit.EmptyAction{
								Label:   locales.CreateSession(),
								Key:     "empty-new-session",
								OnClick: func() { hub.OpenDraftSession("") },
							},
						})
					}
				})
			})
		}, func() {
			ui.DynamicOn(func() listLook { return listLook{st.ModeSig.Get(), st.glass()} }, func(look listLook) {
				mode := look.mode
				ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
					ui.Show(st.needsPinSlot, func() { viewPinSlot(st, hub, mode) })
					ui.Box().Style(style.Grow(1), style.MinHeight(0), style.Margin(0, -scrollGutter, 0, 0)).Children(func() {
						list := ui.List(st.RowsSig, func(row RowItem) string { return row.Key() }, func(row RowItem, lr ui.ListRow) {
							key := row.Key()
							el := theme.DragLift(lr.Element(), theme.RadiusSM)
							el.OnDragging(func(on bool) {
								st.noteRowDrag(key, on)
								if on {
									if isDraggableSession(row) {
										st.deferSwitchForDrag(row.Session.ID)
									} else {
										st.dragSwitch = rowSwitch{}
									}
								}
								if isDraggableSession(row) && act.DragSession != nil {
									act.DragSession(row.Session, on)
								}
							})
							switch row.Kind {
							case "header":
								viewGroupHeader(ts, st, hub, act, row)
							case "more":
								viewMoreRow(ts, st, hub, row)
							case "child":
								viewChildRow(ts, st, hub, act, row)
							default:
								if mode == "inbox" {
									viewInboxSessionCard(ts, st, hub, act, row)
								} else {
									viewFolderSessionRow(ts, st, hub, act, row)
								}
							}
						}).
							Header(func(row RowItem) bool { return row.Kind == "header" }).
							RowLabel(func(row RowItem) string {
								switch row.Kind {
								case "header":
									return headerLabel(row)
								case "more":
									return locales.SidebarShowMore(row.Count)
								case "session":
									return st.TitleText(row.Session.ID, row.Title)
								case "child":
									if row.ChildKind == ChildSideChat {
										return st.TitleText(row.ChildID, row.Title)
									}
									return row.Title
								default:
									return row.Title
								}
							}).
							Select(st.SelectedKey).
							SelectionColor(theme.SidebarRaisedBg(look.glass)).
							SelectionTextColor(style.Palette.Text).
							Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(0, scrollGutter, theme.Space1, 0), style.Gap(listRowGap), style.ClipInset(st.listClip))
						if mode == "inbox" {
							list.RowHeight(54)
						}
						list.Reorder(func(rows []int, to int) { st.dropRows(hub, act, rows, to) }).
							MoveAnimation(shelfPanelTx.Animation).
							RowStyle(style.Of(ui.Animate(shelfPanelTx), style.Enter(style.Opacity(0)))).
							Key("session-list").
							OnChange(func() {
								id := st.SelectedKey.Peek()
								if kind, childID, ok := strings.Cut(id, ":"); ok && (kind == ChildTerminal || kind == ChildBrowser || kind == ChildSideChat) {
									for _, r := range st.Rows {
										if r.Kind == "child" && r.ChildKind == kind && r.ChildID == childID {
											if act.OpenChild != nil {
												act.OpenChild(r.ParentID, kind, childID)
											}
											break
										}
									}
									return
								}
								if id != "" && !strings.HasPrefix(id, "hdr:") && !strings.HasPrefix(id, "more:") {
									st.noteSwitch(id, hub.ActiveSessionID)
									hub.SelectSession(id)
									if act.ShowChat != nil {
										act.ShowChat()
									}
								}
							})
						list.TrackScroll(st.listScroll).ScrollbarInsets(style.Pad(rowHeight, 0, 0, 0))
						syncStuck := func() {
							first, _ := list.Visible()
							st.syncStuckHeader(first)
						}
						ui.AfterFrame(syncStuck)
						ui.Watch(func() bool { return st.listScroll.Y() > 0 }, func(_, _ bool) { syncStuck() })
						viewStuckHeader(ts, st, hub, act, list.ScrollBy)
					})
				})
			})
		})

		ui.Show(func() bool {
			return len(st.WorkingSig.Get()) > 0 || len(st.SettledSig.Get()) > 0 || st.RootCountSig.Get() > 0
		}, func() {
			viewShelves(ts, st, hub, act)
		})

		viewSessionDeleteConfirm(st, hub, act)
		viewFooter(ts, st, hub, act)
	})
}

func viewScopeMenu(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Column().Style(style.Width(style.Fill)).Children(func() {
		kit.PopoverSearch(st.ScopeSearchQuery, locales.SidebarSearchProjects(), locales.SidebarFilter(), "scope-search")
		kit.PopoverList(342, func() {
			st.SessionsRev.Get()
			st.IconsRev.Get()
			dirSz := dirFontSize(ts)
			q := strings.ToLower(strings.TrimSpace(st.ScopeSearchQuery.Get()))

			if q == "" {
				allActive := func() bool { return st.ScopeFilterCount.Get() == 0 }
				allRow := ui.Row().Key("scope-clear-all").Label(locales.SidebarAllProjects()).Style(
					kit.PopoverRow(),
					style.Height(theme.ControlLG),
					style.Padding(0, theme.Space2),
					style.Cursor(style.CursorPointer),
					theme.SidebarHover(st.glass),
					style.Background(func() style.Color {
						if allActive() {
							return st.selectedBg()
						}
						return style.Transparent
					}),
				).OnClick(func() {
					st.ClearScope(hub)
				})
				allRow.Children(func() {
					theme.StaticIcon("folder", theme.InlineIconSize(dirSz), style.Palette.TextMuted)
					ui.Text(locales.SidebarAllProjects()).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1))
					ui.Show(allActive, func() {
						theme.StaticIcon("check", theme.InlineIconSize(dirSz), theme.AccentInk)
					})
				})
			}

			projects := session.KnownProjects(hub, st.Workspaces)
			if st.IsScoped("") || session.HasNoProjectSessions(hub) {
				projects = append([]session.ProjectItem{{Name: session.ProjectName("")}}, projects...)
			}
			matched := 0
			for _, proj := range projects {
				p := proj
				if q != "" && !strings.Contains(strings.ToLower(p.Name), q) && !strings.Contains(strings.ToLower(p.Cwd), q) {
					continue
				}
				matched++
				hovered := ui.NewSignal(false)
				isPinned := session.IsPinnedProject(hub.Prefs, p.Cwd)
				isChecked := func() bool {
					st.ScopeRev.Get()
					return st.IsScoped(p.Cwd)
				}
				row := ui.Row().Key("scope:"+p.Cwd).Style(
					kit.PopoverRow(),
					style.Height(theme.ControlLG),
					style.Padding(0, theme.Space1, 0, theme.Space2),
					style.Gap(theme.Space1),
					theme.SidebarHover(st.glass),
					style.Background(func() style.Color {
						if isChecked() {
							return st.selectedBg()
						}
						return style.Transparent
					}),
				).OnHover(hovered.Set)
				row.Children(func() {
					pick := ui.Row().Role(ui.RoleButton).Label(p.Name).Style(
						style.Grow(1),
						style.MinWidth(0),
						style.Height(theme.ControlLG),
						style.Gap(theme.Space2),
						style.Align(style.Center),
						style.Cursor(style.CursorPointer),
					).OnClick(func() {
						st.ToggleScope(p.Cwd, hub)
					})
					pick.Children(func() {
						theme.ProjectIcon(ProjectIconSpec(hub, p.Cwd), false, theme.InlineIconSize(dirSz))
						kit.CutTip(ui.Text(p.Name).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1), style.MinWidth(0)))
					})
					ui.Show(isChecked, func() {
						theme.StaticIcon("check", theme.InlineIconSize(dirSz), theme.AccentInk)
					})
					if p.Cwd != "" && act.OpenProjectSettings != nil {
						ui.Show(func() bool { return hovered.Get() || isChecked() }, func() {
							gear := kit.SquareButton(locales.SidebarProjectSettings(p.Name), theme.ControlSM).Key("proj-settings:" + p.Cwd).Style(style.Hover(style.Background(style.Palette.Border))).OnClick(func() {
								st.ScopeMenuOpen.Set(false)
								st.ScopeSearchQuery.Set("")
								act.OpenProjectSettings(p.Cwd)
							})
							gear.Children(func() {
								theme.StaticIconFor(gear, "settings", theme.IconMD, style.Palette.TextMuted, style.Palette.Text)
							})
						})
					}
					if p.Cwd != "" && act.TogglePinnedProject != nil {
						ui.Show(func() bool { return isPinned || hovered.Get() }, func() {
							pinLbl := locales.SidebarPinProject(p.Name)
							pinIcon := "pin"
							pinCol := style.Palette.TextMuted
							if isPinned {
								pinLbl = locales.SidebarUnpinProject(p.Name)
								pinCol = theme.AccentInk
							}
							pinHovered := ui.NewSignal(false)
							pinBtn := kit.SquareButton(pinLbl, theme.ControlSM).Key("proj-pin:" + p.Cwd).Style(style.Hover(style.Background(style.Palette.Border))).OnClick(func() {
								act.TogglePinnedProject(p.Cwd)
							})
							pinBtn.OnHover(pinHovered.Set)
							pinBtn.Children(func() {
								ui.Show(func() bool { return isPinned && pinHovered.Get() }, func() {
									theme.StaticIcon("pin-off", theme.IconMD, style.Palette.Text)
								}, func() {
									theme.StaticIconFunc(pinIcon, theme.IconMD, func() style.Color {
										if pinHovered.Get() {
											return style.Palette.Text
										}
										return pinCol
									})
								})
							})
						})
					}
				})
			}
			if matched == 0 {
				rawQ := strings.TrimSpace(st.ScopeSearchQuery.Get())
				msg := locales.ProjectsEmpty()
				kind := kit.EmptyFirstUse
				if rawQ != "" {
					msg = locales.EmptyProjectNoMatchQuery(rawQ)
					kind = kit.EmptyNoResults
				}
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyMenu,
					Kind:  kind,
					Title: msg,
				})
			}
		})
	})
}

func viewSessionDeleteConfirm(st *State, hub *session.Hub, act Actions) {
	pending := func() (gateway.SessionMetadata, bool) {
		if hub == nil {
			return gateway.SessionMetadata{}, false
		}
		return hub.SessionByID(st.PendingDeleteID.Get())
	}
	kit.DangerConfirmWith(st.DeleteConfirmOpen, locales.SidebarConfirmDelete(), func() {
		ui.Dynamic(func() {
			sess, ok := pending()
			if !ok {
				return
			}
			ui.Text(hub.SessionTitle(sess)).Style(style.TextColor(style.Palette.TextMuted))
			removal := st.PendingRemoval.Get()
			if removal.Subagents > 0 {
				ui.Text(locales.DeleteSubagents(removal.Subagents)).Style(style.TextColor(style.Palette.TextMuted))
			}
			if removal.SideChats > 0 {
				ui.Text(locales.DeleteSideChats(removal.SideChats)).Style(style.TextColor(style.Palette.TextMuted))
			}
			if removal.Files > 0 {
				ui.Text(locales.DeleteSessionFiles(removal.Files)).Style(style.FontWeight(theme.WeightMedium))
				if act.OpenPath != nil && removal.Folder != "" {
					kit.SmallButton(kit.ButtonSecondary, locales.DeleteOpenFolder()).Key("delete-open-folder").
						Style(style.AlignSelf(style.Start)).
						OnClick(func() { act.OpenPath(removal.Folder) })
				}
			}
		})
	}, locales.CommonCancel(), func() {
		st.PendingDeleteID.Set("")
	}, locales.CommonDelete(), func() {
		id := st.PendingDeleteID.Peek()
		st.PendingDeleteID.Set("")
		if id != "" && act.DeleteSession != nil {
			act.DeleteSession(id, st.PendingRemoval.Peek().Files > 0)
		}
	})
}

func headerLabel(row RowItem) string {
	if row.Project {
		return row.Label
	}
	return locales.SidebarPinned()
}
