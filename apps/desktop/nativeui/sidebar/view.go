package sidebar

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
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

func View(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, act Actions) {
	t := c.Theme()
	bar := c.TitleBar()
	topPad := max(bar.Bottom, float32(10))
	working := st.WorkingSessions
	settled := st.SettledSessions
	rows := st.Rows
	totalRootSessions := len(rows)
	countRoot := st.RootSessionCount

	ui.Column(c).Width(272).FillHeight().Background(pal.SidebarBg).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Row(c).Padding(topPad, 12, 6, 12).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Text(c, "pig").Bold().FontSize(14.5)
			ui.Spacer(c)
			if len(st.ScopeFilter) > 0 {
				if ui.Button(c, fmt.Sprintf("筛选(%d) ×", len(st.ScopeFilter))).Key("clear-scope").
					Padding(2, 6).FontSize(11).Clicked() {
					clear(st.ScopeFilter)
					st.Rebuild(hub)
				}
			}
		})

		ui.Row(c).Padding(0, 12, 8, 12).Gap(4).AlignItems(ui.Center).Children(func() {
			if ui.Button(c, "+ 新会话").Key("new-session").Grow(1).Padding(5, 10).Clicked() {
				hub.CreateSession("")
			}

			filterLabel := "筛选"
			if len(st.ScopeFilter) > 0 {
				filterLabel = fmt.Sprintf("筛选 %d", len(st.ScopeFilter))
			}
			filterBtn := ui.Button(c, filterLabel).Key("scope-filter").Padding(5, 8)
			if filterBtn.Clicked() {
				st.ScopeMenuOpen = !st.ScopeMenuOpen
			}
			ui.Popover(c, filterBtn, &st.ScopeMenuOpen, func() {
				viewScopeMenu(c, pal, st, hub)
			})

			if act.HasPickDirectory && act.PickAndCreate != nil {
				if ui.Button(c, "目录").Key("pick-dir").Padding(5, 8).Clicked() {
					act.PickAndCreate()
				}
			}

			if ui.Button(c, "搜索").Key("open-search").Padding(5, 8).Clicked() {
				st.SearchModalOpen = true
				st.SearchSelectedIdx = 0
			}
		})

		if st.RenamingSessionID != "" {
			ui.Row(c).Padding(4, 12, 8, 12).Gap(6).AlignItems(ui.Center).Children(func() {
				c.Key("rename-input:" + st.RenamingSessionID)
				in := ui.TextInput(c, &st.RenameDraft).Placeholder("输入新名称…").Grow(1).AutoFocus()
				if in.Submitted() {
					id, name := st.RenamingSessionID, st.RenameDraft
					st.RenamingSessionID = ""
					hub.RenameSession(id, name)
				}
				if ui.PrimaryButton(c, "保存").Padding(3, 8).Clicked() {
					id, name := st.RenamingSessionID, st.RenameDraft
					st.RenamingSessionID = ""
					hub.RenameSession(id, name)
				}
				if ui.Button(c, "取消").Padding(3, 6).Clicked() {
					st.RenamingSessionID = ""
				}
			})
		}

		if st.PendingDeleteID != "" {
			ui.Row(c).Padding(6, 12).Gap(6).AlignItems(ui.Center).Background(pal.DangerSubtle).
				BorderWidth(1, 0, 1, 0).BorderColor(pal.BorderSubtle).Children(func() {
				ui.Text(c, "确认删除该会话？").FontSize(12).TextColor(pal.DangerSolid).Grow(1)
				if ui.Button(c, "删除").Key("confirm-delete").Background(pal.DangerSolid).
					TextColor(t.AccentText).Padding(2, 8).FontSize(11.5).Clicked() {
					id := st.PendingDeleteID
					st.PendingDeleteID = ""
					if act.DeleteSession != nil {
						act.DeleteSession(id)
					}
				}
				if ui.Button(c, "取消").Key("cancel-delete").Padding(2, 6).FontSize(11.5).Clicked() {
					st.PendingDeleteID = ""
				}
			})
		}

		st.List.Key = func(i int) any {
			row := rows[i]
			if row.Kind == "header" {
				return "hdr:" + row.Label
			}
			return row.Session.ID
		}
		st.List.Label = func(i int) string {
			row := rows[i]
			if row.Kind == "header" {
				return row.Label
			}
			return hub.SessionTitle(row.Session)
		}
		st.List.Selected = &st.SelectedRow
		st.List.SelectionColor = pal.SelectedBg
		st.List.SelectionTextColor = t.Text

		c.Key("session-list")
		list := ui.List(c, &st.List, totalRootSessions, func(i int) {
			row := rows[i]
			if row.Kind == "header" {
				ui.Row(c).FillWidth().Padding(6, 10, 2, 10).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, row.Label).FontSize(11).FontWeight(600).TextColor(t.TextMuted)
					ui.Text(c, fmt.Sprintf("%d", row.Count)).FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			viewSessionCard(c, pal, st, hub, row.Session, row.Pinned, false)
		}).Grow(1).Padding(4, 8).Gap(3).Children(func() {
			if totalRootSessions == 0 {
				ui.Column(c).FillWidth().Padding(24, 14).Gap(8).AlignItems(ui.Center).Children(func() {
					msg := "暂无会话"
					if hub.Connecting {
						msg = "正在连接网关…"
					} else if countRoot > 0 {
						msg = "都整理好了"
					}
					ui.Text(c, msg).FontSize(13).TextColor(t.TextMuted)
					if !hub.Connecting {
						if ui.Button(c, "+ 新建会话").Key("empty-new-session").Padding(4, 12).Clicked() {
							hub.CreateSession("")
						}
					}
				})
			}
		})
		if list.Changed() && st.SelectedRow >= 0 && st.SelectedRow < len(rows) {
			if row := rows[st.SelectedRow]; row.Kind == "session" {
				hub.SelectSession(row.Session.ID)
			}
		}

		if len(working) > 0 || len(settled) > 0 || countRoot > 0 {
			viewShelves(c, pal, st, hub, working, settled)
		}

		viewFooter(c, pal, st, hub, countRoot, act)
	})
}

func viewScopeMenu(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	opts := ProjectFilterOptions(hub)
	ui.Column(c).Width(240).MaxHeight(300).Padding(8).Gap(4).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Padding(2, 4).Children(func() {
			ui.Text(c, "按项目筛选").FontSize(12).FontWeight(600).Grow(1)
			if len(st.ScopeFilter) > 0 {
				if ui.Button(c, "全部显示").Key("scope-clear-all").Padding(1, 6).FontSize(11).Clicked() {
					clear(st.ScopeFilter)
					st.Rebuild(hub)
				}
			}
		})
		ui.Scroll(c).MaxHeight(240).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for _, proj := range opts {
					if proj == "全部项目" {
						continue
					}
					name := proj
					checked := st.ScopeFilter[name]
					bg := ui.Transparent
					if checked {
						bg = pal.SelectedBg
					}
					row := ui.Row(c).Key("scope:"+name).FillWidth().Padding(5, 8).Radius(6).
						Background(bg).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
					row.Children(func() {
						mark := "○"
						if checked {
							mark = "●"
						}
						ui.Text(c, mark).FontSize(11).TextColor(t.Accent)
						ui.Text(c, name).FontSize(12.5).MaxLines(1).Grow(1)
					})
					if row.Clicked() {
						if checked {
							delete(st.ScopeFilter, name)
						} else {
							st.ScopeFilter[name] = true
						}
						st.Rebuild(hub)
					}
				}
			})
		})
	})
}

func viewSessionCard(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, s gateway.SessionMetadata, pinned, settled bool) {
	t := c.Theme()
	card := hub.Cards[s.ID]
	title := hub.SessionTitle(s)
	project := session.ProjectName(s.Cwd)
	mono := ProjectMonogram(project)
	isActive := s.ID == hub.ActiveSessionID
	running := hub.IsSessionRunning(s.ID)
	awaiting := hub.IsSessionAwaitingAnswer(s.ID)
	children := hub.ChildSessionsOf(s.ID)

	row := ui.Column(c).FillWidth().Padding(8, 10).Gap(4).Radius(8)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isActive && row.Hovered() {
			p.Fill(r, pal.HoverBg, 8)
		}
	})
	row.ContextMenu(func(m *ui.Menu) {
		pinText := "置顶"
		if pinned {
			pinText = "取消置顶"
		}
		if m.Item(pinText).Chosen() {
			st.TogglePinned(s.ID, hub)
		}
		if m.Item("重命名").Chosen() {
			st.RenamingSessionID = s.ID
			st.RenameDraft = title
		}
		archText := "标记完成"
		if settled {
			archText = "移回进行中"
		}
		if m.Item(archText).Chosen() {
			hub.ToggleArchiveSession(s.ID)
		}
		if len(children) > 0 {
			m.Separator()
			for _, ch := range children {
				childID := ch.ID
				if m.Item("子会话：" + hub.SessionTitle(ch)).Chosen() {
					hub.SelectSession(childID)
				}
			}
		}
		m.Separator()
		if m.Item("删除会话").Chosen() {
			st.PendingDeleteID = s.ID
		}
	})
	row.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, mono).FontSize(10).FontWeight(700).TextColor(t.TextMuted).
				Padding(1, 4).Radius(4).Background(t.Surface)
			if pinned {
				ui.Text(c, "★").FontSize(11).TextColor(t.Accent)
			}
			ui.Text(c, project).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1).Grow(1)
			if awaiting {
				ui.Text(c, "等你回答").FontSize(11).TextColor(pal.Cyan).FontWeight(500)
			} else if running {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
			} else if isActive || row.Hovered() {
				if ui.Button(c, "✓ 完成").Key("settle:"+s.ID).
					Padding(0, 5).Background(ui.Transparent).Border(0, ui.Transparent).
					TextColor(t.TextMuted).FontSize(11).Clicked() {
					hub.ToggleArchiveSession(s.ID)
				}
			} else if git, ok := hub.WorkspaceGit[s.Cwd]; ok && git.Branch != "" {
				ui.Text(c, git.Branch).FontSize(10.5).TextColor(t.TextMuted).MaxLines(1)
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			txt := ui.Text(c, title).FontSize(13).MaxLines(1).Grow(1)
			if isActive {
				txt.FontWeight(600)
			}
			if len(children) > 0 {
				ui.Text(c, fmt.Sprintf("+%d", len(children))).FontSize(10.5).TextColor(t.TextMuted).
					Padding(1, 5).Radius(999).Background(t.Surface)
			} else if card.MessageCount > 0 {
				ui.Text(c, fmt.Sprintf("%d", card.MessageCount)).FontSize(11).TextColor(t.TextMuted)
			}
		})
	})
}
