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
	Reconnect           func()
	SetTheme            func(val string, override int)
	DeleteSession       func(id string)
	ExportSession       func(id, format string)
	Update              func() UpdateInfo
	ApplyUpdate         func()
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
				theme.IconButton("search", locales.SidebarSearch()).Key("open-search").OnClick(func() {
					st.SearchModalOpen.Set(true)
					st.SearchSelectedIdx.Set(0)
				})
				theme.IconButton("square-pen", locales.NewSession()).Key("new-session").OnClick(func() {
					hub.OpenDraftSession("")
				})
			}).Label(locales.SidebarSessions()).Style(style.Width(style.Fill))
		})
		ui.Popover(filterBtn, st.ScopeMenuOpen, func(panel ui.Element) {
			viewScopeMenu(ts, st, hub, act)
		})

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
					style.Background(theme.DangerSolid),
					style.TextColor(style.Palette.AccentText),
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
				list := ui.List(st.RowsSig, func(row RowItem) string { return row.Key() }, func(row RowItem, _ ui.ListRow) {
					switch row.Kind {
					case "header":
						viewGroupHeader(ts, st, hub, row)
					case "more":
						viewMoreRow(st, hub, row)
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
					Style(style.Grow(1), style.Padding(0, 8, 4, 8), style.Gap(3))
				if mode == "inbox" {
					list.RowHeight(54)
				}
				list.MoveAnimation(shelfPanelTx.Animation).
					RowStyle(style.Of(ui.Animate(shelfPanelTx), style.Enter(style.Opacity(0)))).
					Key("session-list").
					OnChange(func() {
						id := st.SelectedKey.Peek()
						if id != "" && !strings.HasPrefix(id, "hdr:") && !strings.HasPrefix(id, "more:") {
							hub.SelectSession(id)
						}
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
	ui.Column().Style(style.Width(264), style.MaxHeight(380), style.Padding(6), style.Gap(4)).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(4, 6, 7, 6),
			style.Gap(6),
			style.Align(style.Center),
			style.BorderColor(style.Palette.Accent),
			style.BorderWidth(0, 0, 1, 0),
		).Children(func() {
			theme.StaticIcon("search", 13.5, style.Palette.TextMuted)
			ui.TextInput(st.ScopeSearchQuery).
				Placeholder(locales.SidebarSearchProjects()).
				Label(locales.SidebarFilter()).
				Key("scope-search").
				Style(style.Grow(1), style.MinWidth(0))
		})
		ui.ScrollView().Style(style.MaxHeight(310), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					st.SessionsRev.Get()
					st.IconsRev.Get()
					dirSz := dirFontSize(ts)
					q := strings.ToLower(strings.TrimSpace(st.ScopeSearchQuery.Get()))

					if q == "" {
						if act.HasPickDirectory && act.PickAndCreate != nil {
							addRow := ui.Row().Key("scope-add-project").Label(locales.SidebarAddProject()).Style(
								style.Width(style.Fill),
								style.Height(34),
								style.Padding(0, 8),
								style.Radius(7),
								style.Gap(9),
								style.Align(style.Center),
								style.Cursor(style.CursorPointer),
								style.Hover(style.Background(theme.HoverBg)),
							).OnClick(func() {
								st.ScopeMenuOpen.Set(false)
								act.PickAndCreate()
							})
							addRow.Children(func() {
								theme.StaticIcon("folder-plus", dirSz, style.Palette.TextMuted)
								ui.Text(locales.SidebarAddProject()).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1))
							})
						}
						allActive := func() bool { return st.ScopeFilterCount.Get() == 0 }
						allRow := ui.Row().Key("scope-clear-all").Label(locales.SidebarAllProjects()).Style(
							style.Width(style.Fill),
							style.Height(34),
							style.Padding(0, 8),
							style.Radius(7),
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
						isChecked := func() bool {
							st.ScopeRev.Get()
							return st.ScopeFilter[p.Name]
						}
						row := ui.Row().Key("scope:"+p.Cwd).Style(
							style.Width(style.Fill),
							style.Height(34),
							style.Padding(0, 6, 0, 8),
							style.Radius(7),
							style.Gap(9),
							style.Align(style.Center),
							style.Cursor(style.CursorPointer),
							style.Hover(style.Background(theme.HoverBg)),
							style.Background(func() style.Color {
								if isChecked() {
									return theme.SelectedBg
								}
								return style.Transparent
							}),
						).OnHover(hovered.Set).OnClick(func() {
							st.ToggleScope(p.Name, hub)
						})
						row.Children(func() {
							theme.ProjectIcon(projectIconSpec(hub, p.Cwd), false, dirSz)
							ui.Text(p.Name).Style(style.FontSize(dirSz), style.MaxLines(1), style.Grow(1), style.MinWidth(0))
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
