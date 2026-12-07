package sidebar

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type Actions struct {
	HasPickDirectory bool
	PickAndCreate    func()
	OpenSettings     func()
	Reconnect        func()
	SetTheme         func(val string, override int)
	DeleteSession    func(id string)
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
							return fmt.Sprintf("按项目筛选（已选 %d）", n)
						}
						return "按项目筛选"
					},
					func() style.Color {
						if st.ScopeFilterCount.Get() > 0 {
							return style.Palette.Accent
						}
						return style.Palette.Text
					},
				).Key("scope-filter").OnClick(func() {
					st.ScopeMenuOpen.Set(!st.ScopeMenuOpen.Peek())
				})
				theme.IconButton("search", "搜索会话").Key("open-search").OnClick(func() {
					st.SearchModalOpen.Set(true)
					st.SearchSelectedIdx.Set(0)
				})
				theme.IconButton("square-pen", "新会话").Key("new-session").OnClick(func() {
					hub.CreateSession("")
				})
			}).Label("会话").Style(style.Width(style.Fill))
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
					Placeholder("输入新名称…").
					OnSubmit(commit).
					Key("rename-input").
					Style(style.Grow(1)).
					AutoFocus()
				ui.PrimaryButton("保存").Style(style.Padding(3, 8)).OnClick(commit)
				ui.Button("取消").Style(style.Padding(3, 6)).OnClick(func() {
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
				ui.Text("确认删除该会话？").Style(style.FontSize(12), style.TextColor(theme.DangerSolid), style.Grow(1))
				ui.Button("删除").Key("confirm-delete").Style(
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
				ui.Button("取消").Key("cancel-delete").Style(style.Padding(2, 6), style.FontSize(11.5)).OnClick(func() {
					st.PendingDeleteID.Set("")
				})
			})
		})

		ui.Show(func() bool { return len(st.RowsSig.Get()) == 0 }, func() {
			ui.Column().Style(style.Grow(1), style.Width(style.Fill), style.Padding(24, 14), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(func() string {
					if st.ConnectingSig.Get() {
						return "正在连接网关…"
					}
					if st.RootCountSig.Get() > 0 {
						return "都整理好了"
					}
					return "暂无会话"
				}).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
				ui.Show(func() bool { return !st.ConnectingSig.Get() }, func() {
					ui.Button("新建会话").Key("empty-new-session").Style(style.Padding(4, 12)).OnClick(func() {
						hub.CreateSession("")
					})
				})
			})
		}, func() {
			ui.List(st.RowsSig, func(row RowItem) string { return row.Key() }, func(row RowItem, _ ui.ListRow) {
				if row.Kind == "header" {
					viewGroupHeader(st, hub, row)
					return
				}
				viewSessionCard(st, hub, row)
			}).
				Header(func(row RowItem) bool { return row.Kind == "header" }).
				RowLabel(func(row RowItem) string {
					if row.Kind == "header" {
						return row.Label
					}
					return row.Title
				}).
				Select(st.SelectedKey).
				SelectionColor(theme.SelectedBg).
				SelectionTextColor(style.Palette.Text).
				Style(style.Grow(1), style.Padding(4, 8), style.Gap(3)).
				Key("session-list").
				OnChange(func() {
					if id := st.SelectedKey.Peek(); id != "" && !strings.HasPrefix(id, "hdr:") {
						hub.SelectSession(id)
					}
				})
		})

		ui.Show(func() bool {
			return len(st.WorkingSig.Get()) > 0 || len(st.SettledSig.Get()) > 0 || st.RootCountSig.Get() > 0
		}, func() {
			viewShelves(st, hub)
		})

		viewFooter(st, hub, act)
	})
}

func viewScopeMenu(st *State, hub *session.Hub) {
	ui.Column().Style(style.Width(240), style.MaxHeight(300), style.Padding(8), style.Gap(4)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Padding(2, 4)).Children(func() {
			ui.Text("按项目筛选").Style(style.FontSize(12), style.FontWeight(600), style.Grow(1))
			ui.Show(func() bool { return st.ScopeFilterCount.Get() > 0 }, func() {
				ui.Button("全部显示").Key("scope-clear-all").Style(style.Padding(1, 6), style.FontSize(11)).OnClick(func() {
					st.ClearScope(hub)
				})
			})
		})
		ui.ScrollView().Style(style.MaxHeight(240), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					st.SessionsRev.Get()
					opts := ProjectFilterOptions(hub)
					for _, proj := range opts {
						if proj == "全部项目" {
							continue
						}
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

func viewGroupHeader(st *State, hub *session.Hub, row RowItem) {
	hovered := ui.NewSignal(false)
	attrs := []style.Attr{
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(0, 6, 0, 8),
		style.Gap(8),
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
	}
	hdr.Children(func() {
		if row.Project {
			theme.GlyphFunc(func() string {
				if row.Collapsed {
					return "chevron-right"
				}
				if hovered.Get() {
					return "chevron-down"
				}
				return "folder"
			}, 14, func() style.Color { return style.Palette.TextMuted })
		} else {
			theme.Glyph("pin", 14, style.Palette.TextMuted)
		}
		ui.Text(row.Label).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(style.Palette.TextMuted), style.MaxLines(1), style.Grow(1))
		if !row.Project || row.Cwd == "" {
			ui.Textf("%d", row.Count).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
			return
		}
		ui.Toolbar(func() {
			rowAction("plus", "在 "+row.Label+" 新建会话").Key("new-in:" + row.Cwd).OnClick(func() {
				hub.CreateSession(row.Cwd)
			})
		}).Label("项目操作").Style(style.Padding(0), style.NoShrink(true))
	})
}

const rowHeight = 32

func rowAction(icon, label string) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(style.Width(24), style.Height(24), style.Padding(0), style.Justify(style.Center), style.Align(style.Center))
	return b.Children(func() { theme.GlyphFor(b, icon, 15, style.Palette.TextMuted) })
}

func shortAge(tsMs int64, now time.Time) string {
	if tsMs <= 0 {
		return ""
	}
	at := time.UnixMilli(tsMs)
	d := max(now.Sub(at), 0)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d 小时", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%d 天", int(d.Hours()/24))
	case at.Year() == now.Year():
		return at.Format("01-02")
	default:
		return at.Format("2006-01-02")
	}
}

func viewSessionCard(st *State, hub *session.Hub, item RowItem) {
	s := item.Session
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.ActiveSel.Is(s.ID) }

	row := ui.Row().Style(
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(0, 6, 0, 10),
		style.Gap(8),
		style.Radius(8),
		style.Align(style.Center),
		style.Hover(style.Background(theme.HoverBg)),
	).OnHover(hovered.Set)

	row.ContextMenu(func(m *ui.Menu) {
		pinText := "置顶"
		if item.Pinned {
			pinText = "取消置顶"
		}
		m.Item(pinText).OnClick(func() {
			st.TogglePinned(s.ID, hub)
		})
		m.Item("重命名").OnClick(func() {
			st.RenamingSessionID.Set(s.ID)
			st.RenameDraft.Set(item.Title)
		})
		m.Item("标记完成").OnClick(func() {
			hub.ToggleArchiveSession(s.ID)
		})
		if children := hub.ChildSessionsOf(s.ID); len(children) > 0 {
			m.Separator()
			for _, ch := range children {
				childID := ch.ID
				m.Item("子会话：" + hub.SessionTitle(ch)).OnClick(func() {
					hub.SelectSession(childID)
				})
			}
		}
		m.Separator()
		m.Item("删除会话").Danger().OnClick(func() {
			st.PendingDeleteID.Set(s.ID)
		})
	})

	row.Children(func() {
		dot := style.Palette.TextMuted
		switch {
		case item.Awaiting:
			dot = style.Palette.Warning
		case item.Running:
			dot = theme.Cyan
		}
		ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(dot))
		ui.Text(item.Title).Style(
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
		switch {
		case item.Awaiting:
			ui.Text("等你回答").Style(style.FontSize(11), style.TextColor(style.Palette.Warning), style.FontWeight(500))
		default:
			showSettle := func() bool { return !item.Running && (isActive() || hovered.Get()) }
			ui.Show(showSettle, func() {
				ui.Toolbar(func() {
					rowAction("check", "标记完成").Key("settle:" + s.ID).OnClick(func() {
						hub.ToggleArchiveSession(s.ID)
					})
				}).Label("会话操作").Style(style.Padding(0), style.NoShrink(true))
			}, func() {
				switch {
				case item.ChildCount > 0:
					ui.Textf("+%d", item.ChildCount).Style(style.FontSize(10.5), style.TextColor(style.Palette.TextMuted), style.Padding(1, 5), style.Radius(999), style.Background(style.Palette.Surface))
				case item.Pinned:
					ui.Text(session.ProjectName(s.Cwd)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.MaxLines(1))
				default:
					ts := s.UpdatedAt
					if ts == 0 {
						ts = s.CreatedAt
					}
					if age := shortAge(ts, time.Now()); age != "" {
						ui.Text(age).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
					}
				}
			})
		}
	})
}
