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
	HasPickDirectory bool
	PickAndCreate    func()
	OpenSettings     func()
	Reconnect        func()
	SetTheme         func(val string, override int)
	DeleteSession    func(id string)
	ExportSession    func(id, format string)
	Update           func() UpdateInfo
	ApplyUpdate      func()
}

type UpdateInfo struct {
	Phase    string
	Latest   string
	Progress float64
}

func View(st *State, hub *session.Hub, act Actions) {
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
			viewScopeMenu(st, hub)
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
						viewGroupHeader(st, hub, row)
					case "more":
						viewMoreRow(st, hub, row)
					default:
						if mode == "inbox" {
							viewInboxSessionCard(st, hub, act, row)
						} else {
							viewFolderSessionRow(st, hub, act, row)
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
					list.RowHeight(52)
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
			viewShelves(st, hub, act)
		})

		viewFooter(st, hub, act)
	})
}

func viewScopeMenu(st *State, hub *session.Hub) {
	ui.Column().Style(style.Width(240), style.MaxHeight(300), style.Padding(8), style.Gap(4)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Padding(2, 4)).Children(func() {
			ui.Text(locales.SidebarFilter()).Style(style.FontSize(12), style.FontWeight(600), style.Grow(1))
			ui.Show(func() bool { return st.ScopeFilterCount.Get() > 0 }, func() {
				ui.Button(locales.SidebarShowAll()).Key("scope-clear-all").Style(style.Padding(1, 6), style.FontSize(11)).OnClick(func() {
					st.ClearScope(hub)
				})
			})
		})
		ui.ScrollView().Style(style.MaxHeight(240), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					st.SessionsRev.Get()
					opts := ProjectFilterOptions(hub, st.Workspaces)
					for _, proj := range opts {
						name := proj
						isChecked := func() bool {
							st.ScopeRev.Get()
							return st.ScopeFilter[name]
						}
						row := ui.Row().Key("scope:"+name).Style(
							style.Width(style.Fill),
							style.Padding(5, 8),
							style.Radius(6),
							style.Gap(8),
							style.Align(style.Center),
							style.Cursor(style.CursorPointer),
							style.Background(func() style.Color {
								if isChecked() {
									return theme.SelectedBg
								}
								return style.Transparent
							}),
						)
						row.Children(func() {
							ui.Text(func() string {
								if isChecked() {
									return "●"
								}
								return "○"
							}).Style(style.FontSize(11), style.TextColor(style.Palette.Accent))
							ui.Text(name).Style(style.FontSize(12.5), style.MaxLines(1), style.Grow(1))
						})
						row.OnClick(func() {
							st.ToggleScope(name, hub)
						})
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
