package sidebar

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Actions struct {
	HasPickDirectory    bool
	PickAndCreate       func()
	OpenSettings        func()
	OpenProjectSettings func(cwd string)
	TogglePinnedProject func(cwd string)
	SetPinnedProjects   func(next []string)
	Reconnect           func()
	SetTheme            func(val string, override int)
	DeleteSession       func(id string)
	ExportSession       func(id, format string)
	Update              func() UpdateInfo
	ApplyUpdate         func()
	OpenChild           func(sessionID, kind, id string)
	CloseChild          func(sessionID, kind, id string)
	ShowChat            func()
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
	Phase    string
	Latest   string
	Progress float64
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
	return max(11, dirFontSize(ts)-2)
}

func statusIconView(ts *theme.ThemeState, name string, col style.Color) {
	ui.Dynamic(func() {
		theme.StaticIcon(name, statusFontSize(ts)+1, col)
	})
}

func View(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	c := ui.Current()
	bar := c.TitleBar()

	ui.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(theme.SidebarBg),
		style.Radius(12),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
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
				theme.IconButton("search", locales.SidebarSearch()).Key("open-search").OnClick(st.OpenSearch)
				theme.IconButton("square-pen", locales.NewSession()).Key("new-session").OnClick(func() {
					st.OpenProjectPicker(hub)
				})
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

		ui.Show(func() bool { return st.RenamingSessionID.Get() != "" }, func() {
			ui.Row().Style(style.Padding(4, 12, 8, 12), style.Gap(6), style.Align(style.Center)).Children(func() {
				commit := func() {
					id, name := st.RenamingSessionID.Peek(), st.RenameDraft.Peek()
					st.RenamingSessionID.Set("")
					hub.RenameSession(id, name)
				}
				ui.TextInput(st.RenameDraft).
					Placeholder(locales.RenamePlaceholder()).
					OnSubmit(commit).
					Key("rename-input").
					Style(style.Grow(1)).
					AutoFocus()
				ui.PrimaryButton(locales.CommonSave()).Style(style.Padding(3, 8)).OnClick(commit)
				ui.Button(locales.CommonCancel()).Style(style.Padding(3, 6)).OnClick(func() {
					st.RenamingSessionID.Set("")
				})
			})
		})

		ui.Show(func() bool { return st.PendingDeleteID.Get() != "" }, func() {
			ui.Row().Style(
				style.Padding(6, 12),
				style.Gap(6),
				style.Align(style.Center),
				style.Background(theme.DangerSubtle),
				style.BorderColor(theme.BorderSubtle),
				style.BorderWidth(1, 0, 1, 0),
			).Children(func() {
				ui.Text(locales.SidebarConfirmDelete()).Style(style.FontSize(12), style.TextColor(theme.DangerSolid), style.Grow(1))
				ui.Button(locales.CommonDelete()).Key("confirm-delete").Style(
					theme.DangerButtonStyle(),
					style.Padding(2, 8),
					style.FontSize(11.5),
				).OnClick(func() {
					id := st.PendingDeleteID.Peek()
					st.PendingDeleteID.Set("")
					if act.DeleteSession != nil {
						act.DeleteSession(id)
					}
				})
				ui.Button(locales.CommonCancel()).Key("cancel-delete").Style(style.Padding(2, 6), style.FontSize(11.5)).OnClick(func() {
					st.PendingDeleteID.Set("")
				})
			})
		})

		ui.Show(func() bool { return len(st.RowsSig.Get()) == 0 }, func() {
			ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Padding(24, 14), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(func() string {
					if st.ConnectingSig.Get() {
						return locales.SidebarConnectingGateway()
					}
					if st.RootCountSig.Get() > 0 {
						return locales.SidebarAllSettled()
					}
					return locales.SidebarEmpty()
				}).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
				ui.Show(func() bool { return !st.ConnectingSig.Get() }, func() {
					ui.Button(locales.CreateSession()).Key("empty-new-session").Style(style.Padding(4, 12)).OnClick(func() {
						hub.OpenDraftSession("")
					})
				})
			})
		}, func() {
			ui.DynamicOn(st.ModeSig.Get, func(mode string) {
				ui.Box().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
					zones := ui.NewMemoFunc(func() map[string]uint8 { return dragZones(st.RowsSig.Get(), st.DragKey.Get()) }, nil)
					list := ui.List(st.RowsSig, func(row RowItem) string { return row.Key() }, func(row RowItem, lr ui.ListRow) {
						key := row.Key()
						var zone uint8
						el := lr.Element()
						el.OnDragging(func(on bool) { st.noteRowDrag(key, on) }).
							DrawOver(func(p *ui.Painter, r ui.Rect) { drawDropZone(p, r, zone) })
						ui.Watch(func() uint8 { return zones.Get()[key] }, func(z, _ uint8) {
							zone = z
							el.Repaint()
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
							default:
								return row.Title
							}
						}).
						Select(st.SelectedKey).
						SelectionColor(theme.SelectedBg).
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
								hub.SelectSession(id)
								if act.ShowChat != nil {
									act.ShowChat()
								}
							}
						})
					ui.Show(st.needsPinSlot, func() { viewPinSlot(st, hub) })
				})
			})
		})

		ui.Show(func() bool {
			return len(st.WorkingSig.Get()) > 0 || len(st.SettledSig.Get()) > 0 || st.RootCountSig.Get() > 0
		}, func() {
			viewShelves(ts, st, hub, act)
		})

		viewFooter(st, hub, act)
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
				style.Focused(style.BorderColor(style.Palette.Accent)),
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
							style.Hover(style.Background(theme.HoverBg)),
							style.Background(func() style.Color {
								if allActive() {
									return theme.SelectedBg
								}
								return style.Transparent
							}),
						).OnClick(func() {
							st.ClearScope(hub)
						})
						allRow.Children(func() {
							theme.StaticIcon("folder", dirSz, style.Palette.TextMuted)
							ui.Text(locales.SidebarAllProjects()).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1))
							ui.Show(allActive, func() {
								theme.StaticIcon("check", 13, style.Palette.Accent)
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
							return st.ScopeFilter[p.Name]
						}
						row := ui.Row().Key("scope:"+p.Cwd).Style(
							style.Width(style.Fill),
							style.Height(34),
							style.Padding(0, 4, 0, 8),
							style.Radius(8),
							style.Gap(4),
							style.Align(style.Center),
							style.Hover(style.Background(theme.HoverBg)),
							style.Background(func() style.Color {
								if isChecked() {
									return theme.SelectedBg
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
								st.ToggleScope(p.Name, hub)
							})
							pick.Children(func() {
								theme.ProjectIcon(projectIconSpec(hub, p.Cwd), false, dirSz)
								ui.Text(p.Name).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1), style.MinWidth(0))
							})
							ui.Show(isChecked, func() {
								theme.StaticIcon("check", 13, style.Palette.Accent)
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
										theme.StaticIconFor(gear, "settings", 13.5, style.Palette.TextMuted, style.Palette.Text)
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
											theme.StaticIcon("pin-off", 13, style.Palette.Text)
										}, func() {
											theme.StaticIconFor(pinBtn, pinIcon, 13, pinCol, style.Palette.Text)
										})
									})
								})
							}
						})
					}
					if matched == 0 {
						ui.Text(locales.SidebarNoMatchingProjects()).Style(
							style.FontSize(12.5),
							style.TextColor(style.Palette.TextMuted),
							style.Padding(12, 8),
						)
					}
				})
			})
		})
	})
}

func headerLabel(row RowItem) string {
	if row.Project {
		return row.Label
	}
	return locales.SidebarPinned()
}

func viewPinSlot(st *State, hub *session.Hub) {
	over := ui.NewSignal(false)
	ui.Row().Key("pin-drop-slot").Label(locales.SidebarPinned()).Style(
		style.Position(style.Absolute),
		style.Top(4),
		style.Left(8),
		style.Right(8),
		style.Height(40),
		style.Radius(9),
		style.Gap(6),
		style.Justify(style.Center),
		style.Align(style.Center),
		style.BorderWidth(1.5),
		style.BorderStyle(style.Dashed),
		style.BorderColor(style.Palette.Accent.Alpha(0.7)),
		style.Background(func() style.Color {
			if over.Get() {
				return theme.SelectedBg
			}
			return theme.SidebarBg
		}),
		ui.Animate(shelfPanelTx),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	).OnDragOver(func(_ any, in bool) { over.Set(in) }).
		OnDrop(func(_ any, _ ui.Point) { st.dropOnPinSlot(hub) }).
		Children(func() {
			theme.StaticIcon("pin", 13, style.Palette.Accent)
			ui.Text(locales.SidebarPinned()).Style(style.FontSize(12.5), style.FontWeight(style.Medium), style.TextColor(style.Palette.Accent))
		})
}
