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
	OpenProjectSettings func(cwd string)
	TogglePinnedProject func(cwd string)
	SetPinnedProjects   func(next []string)
	DeleteSession       func(id string)
	ExportSession       func(id, format string)
	Update              func() UpdateInfo
	ApplyUpdate         func()
	OpenChild           func(sessionID, kind, id string)
	CloseChild          func(sessionID, kind, id string)
	ShowChat            func()
	DropSession         func(meta gateway.SessionMetadata, at ui.Point)
}

func projectIconSpec(hub *session.Hub, cwd string) theme.ProjectIconSpec {
	if hub == nil {
		return theme.ProjectIconSpec{}
	}
	ic, ok := session.ProjectIconFor(hub.Prefs, cwd)
	if !ok {
		return theme.ProjectIconSpec{}
	}
	return theme.ProjectIconSpec{
		Kind:    ic.Kind,
		Glyph:   ic.Glyph,
		Color:   ic.Color,
		Emoji:   ic.Emoji,
		DataURL: ic.DataURL,
	}
}

func projectIconView(st *State, hub *session.Hub, cwd string, expanded func() bool, size func() float32) {
	ui.Dynamic(func() {
		st.IconsRev.Get()
		isExp := false
		if expanded != nil {
			isExp = expanded()
		}
		theme.ProjectIcon(projectIconSpec(hub, cwd), isExp, size())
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

func statusFontSize(ts *theme.ThemeState) float32 {
	return max(11, dirFontSize(ts)-1)
}

func statusIconSize(ts *theme.ThemeState) float32 {
	return theme.IconTier(statusFontSize(ts) + 2)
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
	st.showing = theme.GlassShowing(ts)

	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Overflow(style.Clip),
	).Children(func() {
		var filterBtn ui.Element
		ui.Row().Style(
			style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
			style.Padding(func() style.Edges { return style.Pad(0, 6, 0, bar.Get().Left+6+st.ToggleWidth.Get()) }),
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
			}).Label(locales.SidebarSessions()).Style(style.Width(style.Fill))
		})
		ui.PopoverBase(filterBtn, st.ScopeMenuOpen, func(panel ui.Element) {
			panel.Style(
				style.Width(280),
				style.MaxHeight(400),
				style.Radius(12),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 28, Spread: 0, Color: style.RGBA(0, 0, 0, 0.28)}),
				style.Overflow(style.Clip),
			)
			viewScopeMenu(ts, st, hub, act)
		}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 6})

		ui.Show(func() bool { return len(st.RowsSig.Get()) == 0 }, func() {
			ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Padding(12, 8)).Children(func() {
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
					list := ui.List(st.RowsSig, func(row RowItem) string { return row.Key() }, func(row RowItem, lr ui.ListRow) {
						key := row.Key()
						el := lr.Element()
						el.OnDragging(func(on bool) {
							st.noteRowDrag(key, on)
							if on {
								if isDraggableSession(row) {
									st.deferSwitchForDrag(row.Session.ID)
								} else {
									st.dragSwitch = rowSwitch{}
								}
							}
						}).
							OnDragMissed(func(at ui.Point) {
								if isDraggableSession(row) && act.DropSession != nil {
									act.DropSession(row.Session, at)
								}
							})
						switch row.Kind {
						case "header":
							viewGroupHeader(ts, st, hub, act, row)
						case "more":
							viewMoreRow(st, hub, row)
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
							default:
								return row.Title
							}
						}).
						Select(st.SelectedKey).
						SelectionColor(theme.SidebarRaisedBg(look.glass)).
						SelectionTextColor(style.Palette.Text).
						Style(style.Grow(1), style.Padding(0, 8, 4, 8), style.Gap(listRowGap))
					if mode == "inbox" {
						list.RowHeight(54)
					}
					list.Reorder(func(rows []int, to int) { st.dropRows(hub, act, rows, to) }).
						MoveAnimation(shelfPanelTx.Animation).
						RowStyle(style.Of(ui.Animate(shelfPanelTx), style.Enter(style.Opacity(0)))).
						Key("session-list").
						OnChange(func() {
							id := st.SelectedKey.Peek()
							if kind, childID, ok := strings.Cut(id, ":"); ok && (kind == ChildTerminal || kind == ChildBrowser) {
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
		ui.SearchField(st.ScopeSearchQuery).
			Placeholder(locales.SidebarSearchProjects()).
			Label(locales.SidebarFilter()).
			Key("scope-search").
			Style(
				style.Width(style.Fill),
				style.MinHeight(38),
				style.Padding(9, 28, 9, 30),
				style.Radius(0),
				style.Background(style.Transparent),
				style.BorderWidth(0, 0, 1, 0),
				style.BorderColor(style.Palette.Border),
				style.Hover(style.BorderColor(style.Palette.Border)),
				style.Focused(style.BorderColor(style.Palette.Border)),
				style.FontSize(func() float32 { return dirFontSize(ts) }),
			).AutoFocus()
		ui.ScrollView().Style(style.MaxHeight(342), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(4), style.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					st.SessionsRev.Get()
					st.IconsRev.Get()
					dirSz := dirFontSize(ts)
					q := strings.ToLower(strings.TrimSpace(st.ScopeSearchQuery.Get()))

					if q == "" {
						allActive := func() bool { return st.ScopeFilterCount.Get() == 0 }
						allRow := ui.Row().Key("scope-clear-all").Label(locales.SidebarAllProjects()).Style(
							style.Width(style.Fill),
							style.Height(34),
							style.Padding(0, 8),
							style.Radius(8),
							style.Gap(9),
							style.Align(style.Center),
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
							theme.StaticIcon("folder", theme.IconTier(dirSz), style.Palette.TextMuted)
							ui.Text(locales.SidebarAllProjects()).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1))
							ui.Show(allActive, func() {
								theme.StaticIcon("check", 14, style.Palette.Accent)
							})
						})
					}

					projects := session.KnownProjects(hub, st.Workspaces)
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
							style.Width(style.Fill),
							style.Height(34),
							style.Padding(0, 4, 0, 8),
							style.Radius(8),
							style.Gap(4),
							style.Align(style.Center),
							theme.SidebarHover(st.glass),
							style.Background(func() style.Color {
								if isChecked() {
									return st.selectedBg()
								}
								return style.Transparent
							}),
						).OnHover(hovered.Set)
						row.Children(func() {
							pick := ui.Row().Style(
								style.Grow(1),
								style.MinWidth(0),
								style.Height(34),
								style.Gap(9),
								style.Align(style.Center),
								style.Cursor(style.CursorPointer),
							).OnClick(func() {
								st.ToggleScope(p.Cwd, hub)
							})
							pick.Children(func() {
								theme.ProjectIcon(projectIconSpec(hub, p.Cwd), false, dirSz)
								ui.Text(p.Name).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1), style.MinWidth(0))
							})
							ui.Show(isChecked, func() {
								theme.StaticIcon("check", 14, style.Palette.Accent)
							})
							if act.OpenProjectSettings != nil {
								ui.Show(func() bool { return hovered.Get() || isChecked() }, func() {
									gear := ui.ButtonBase().Key("proj-settings:"+p.Cwd).Label(locales.SidebarProjectSettings(p.Name)).Tooltip(locales.SidebarProjectSettings(p.Name)).Style(
										style.Width(24),
										style.Height(24),
										style.Radius(6),
										style.Justify(style.Center),
										style.Align(style.Center),
										style.Cursor(style.CursorPointer),
										style.NoShrink(true),
										style.Hover(style.Background(style.Palette.Border)),
									).OnClick(func() {
										st.ScopeMenuOpen.Set(false)
										st.ScopeSearchQuery.Set("")
										act.OpenProjectSettings(p.Cwd)
									})
									gear.Children(func() {
										theme.StaticIconFor(gear, "settings", 14, style.Palette.TextMuted, style.Palette.Text)
									})
								})
							}
							if act.TogglePinnedProject != nil {
								ui.Show(func() bool { return isPinned || hovered.Get() }, func() {
									pinLbl := locales.SidebarPinProject(p.Name)
									pinIcon := "pin"
									pinCol := style.Palette.TextMuted
									if isPinned {
										pinLbl = locales.SidebarUnpinProject(p.Name)
										pinCol = style.Palette.Accent
									}
									pinHovered := ui.NewSignal(false)
									pinBtn := ui.ButtonBase().Key("proj-pin:"+p.Cwd).Label(pinLbl).Tooltip(pinLbl).Style(
										style.Width(24),
										style.Height(24),
										style.Radius(6),
										style.Justify(style.Center),
										style.Align(style.Center),
										style.Cursor(style.CursorPointer),
										style.NoShrink(true),
										style.Hover(style.Background(style.Palette.Border)),
									).OnHover(pinHovered.Set).OnClick(func() {
										act.TogglePinnedProject(p.Cwd)
									})
									pinBtn.Children(func() {
										ui.Show(func() bool { return isPinned && pinHovered.Get() }, func() {
											theme.StaticIcon("pin-off", 14, style.Palette.Text)
										}, func() {
											theme.StaticIconFor(pinBtn, pinIcon, 14, pinCol, style.Palette.Text)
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
		})
	})
}

func viewSessionDeleteConfirm(st *State, hub *session.Hub, act Actions) {
	kit.DangerConfirm(
		st.DeleteConfirmOpen,
		locales.SidebarConfirmDelete(),
		func() string {
			if hub == nil {
				return ""
			}
			id := st.PendingDeleteID.Get()
			for _, s := range hub.AllSessions() {
				if s.ID == id {
					return hub.SessionTitle(s)
				}
			}
			return ""
		},
		locales.CommonCancel(), func() {
			st.PendingDeleteID.Set("")
		},
		locales.CommonDelete(),
		func() {
			id := st.PendingDeleteID.Peek()
			st.PendingDeleteID.Set("")
			if id != "" && act.DeleteSession != nil {
				act.DeleteSession(id)
			}
		},
	)
}

func headerLabel(row RowItem) string {
	if row.Project {
		return row.Label
	}
	return locales.SidebarPinned()
}

var pinSlotOverBg = style.Palette.Accent.Alpha(0.12)

func viewPinSlot(st *State, hub *session.Hub, mode string) {
	over := ui.NewSignal(false)
	tint := func() style.Color {
		if over.Get() {
			return style.Palette.Accent
		}
		return style.Palette.TextMuted
	}
	slotH := float32(rowHeight)
	if mode == "inbox" {
		slotH = 54
	}
	ui.Column().Key("pin-drop-slot").Label(locales.SidebarPinned()).Style(
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Padding(0, 8, listRowGap, 8),
		style.Gap(listRowGap),
		ui.Animate(shelfPanelTx),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	).OnDragOver(func(_ any, in bool) { over.Set(in) }).
		OnDrop(func(_ any, _ ui.Point) { st.dropOnPinSlot(hub) }).
		Children(func() {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Height(rowHeight),
				style.Padding(0, 6, 0, 8),
				style.Gap(7),
				style.Align(style.Center),
			).Children(func() {
				theme.StaticIconFunc("pin", 14, tint)
				ui.Text(locales.SidebarPinned()).Style(
					style.FontSize(11.5),
					style.FontWeight(500),
					style.TextColor(tint),
					style.MaxLines(1),
				)
			})
			ui.Box().Key("pin-drop-target").Style(
				style.Width(style.Fill),
				style.Height(slotH),
				style.Radius(8),
				style.BorderWidth(1),
				style.BorderStyle(style.Dashed),
				style.BorderColor(func() style.Color {
					if over.Get() {
						return style.Palette.Accent
					}
					return style.Palette.Border
				}),
				style.Background(func() style.Color {
					if over.Get() {
						return pinSlotOverBg
					}
					return style.Transparent
				}),
			)
		})
}
