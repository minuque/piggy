package sidebar

import (
	"fmt"
	"time"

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
	working := st.WorkingSessions
	settled := st.SettledSessions
	rows := st.Rows
	totalRootSessions := len(rows)
	countRoot := st.RootSessionCount

	ui.Column(c).Fill().Background(pal.SidebarBg).
		Radius(12).Border(1, t.Border).Clip().Children(func() {
		var filterBtn ui.Element
		ui.Row(c).Height(max(bar.Height, 42)).Padding(0, 6, 0, bar.Left+6+st.ToggleWidth).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Toolbar(c, func() {
				ui.Spacer(c)
				filterLabel := "按项目筛选"
				if n := len(st.ScopeFilter); n > 0 {
					filterLabel = fmt.Sprintf("按项目筛选（已选 %d）", n)
				}
				filterColor := t.Text
				if len(st.ScopeFilter) > 0 {
					filterColor = t.Accent
				}
				filterBtn = theme.IconButton(c, "filter", filterLabel, filterColor).Key("scope-filter")
				if filterBtn.Clicked() {
					st.ScopeMenuOpen = !st.ScopeMenuOpen
				}
				if theme.IconButton(c, "search", "搜索会话").Key("open-search").Clicked() {
					st.SearchModalOpen = true
					st.SearchSelectedIdx = 0
				}
				if theme.IconButton(c, "square-pen", "新会话").Key("new-session").Clicked() {
					hub.CreateSession("")
				}
			}).Label("会话").FillWidth()
		})
		ui.Popover(c, filterBtn, &st.ScopeMenuOpen, func() {
			viewScopeMenu(c, pal, st, hub)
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
				return "hdr:" + row.Cwd + ":" + row.Label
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
		st.List.Header = func(i int) bool { return rows[i].Kind == "header" }
		st.List.Selected = &st.SelectedRow
		st.List.SelectionColor = pal.SelectedBg
		st.List.SelectionTextColor = t.Text

		c.Key("session-list")
		list := ui.List(c, &st.List, totalRootSessions, func(i int) {
			row := rows[i]
			if row.Kind == "header" {
				viewGroupHeader(c, pal, st, hub, row)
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
						if ui.Button(c, "新建会话").Key("empty-new-session").Padding(4, 12).Clicked() {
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

func viewGroupHeader(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, row RowItem) {
	t := c.Theme()
	hdr := ui.Row(c).FillWidth().Height(rowHeight).Padding(0, 6, 0, 8).Gap(8).AlignItems(ui.Center).
		Background(pal.SidebarBg).Radius(8)
	collapsed := row.Project && st.IsCollapsed(row.Label)
	if row.Project {
		hdr.Cursor(ui.CursorPointer).Label(row.Label)
		hdr.Draw(func(p *ui.Painter, r ui.Rect) {
			if hdr.Hovered() {
				p.Fill(r, pal.HoverBg, 8)
			}
		})
	}
	hdr.Children(func() {
		icon := "pin"
		switch {
		case row.Project && (hdr.Hovered() || collapsed):
			icon = "chevron-down"
			if collapsed {
				icon = "chevron-right"
			}
		case row.Project:
			icon = "folder"
		}
		theme.Glyph(c, icon, 14, t.TextMuted)
		ui.Text(c, row.Label).FontSize(12).FontWeight(500).TextColor(t.TextMuted).MaxLines(1).Grow(1)
		if !row.Project || row.Cwd == "" {
			ui.Text(c, fmt.Sprintf("%d", row.Count)).FontSize(11.5).TextColor(t.TextMuted)
			return
		}
		ui.Toolbar(c, func() {
			if rowAction(c, "plus", "在 "+row.Label+" 新建会话").Key("new-in:" + row.Cwd).Clicked() {
				hub.CreateSession(row.Cwd)
			}
		}).Label("项目操作").Padding(0).Shrink(0)
	})
	if row.Project && hdr.Clicked() {
		st.ToggleCollapsed(row.Label, hub)
	}
}

const rowHeight = 32

func rowAction(c *ui.Context, icon, label string) ui.Element {
	b := ui.Button(c, "").Label(label).Tooltip(label).Size(24, 24).Padding(0).Justify(ui.Center).AlignItems(ui.Center)
	return b.Children(func() { theme.GlyphFor(c, b, icon, 15, c.Theme().TextMuted) })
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

func viewSessionCard(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, s gateway.SessionMetadata, pinned, settled bool) {
	t := c.Theme()
	title := hub.SessionTitle(s)
	isActive := s.ID == hub.ActiveSessionID
	running := hub.IsSessionRunning(s.ID)
	awaiting := hub.IsSessionAwaitingAnswer(s.ID)
	children := hub.ChildSessionsOf(s.ID)

	row := ui.Row(c).FillWidth().Height(rowHeight).Padding(0, 6, 0, 10).Gap(8).Radius(8).AlignItems(ui.Center)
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
		dot := t.TextMuted
		switch {
		case awaiting:
			dot = t.Warning
		case running:
			dot = pal.Cyan
		}
		ui.Box(c).Size(7, 7).Radius(4).Background(dot)
		txt := ui.Text(c, title).FontSize(13).MaxLines(1).Grow(1).TextColor(t.TextMuted)
		if isActive {
			txt.FontWeight(600).TextColor(t.Text)
		}
		switch {
		case awaiting:
			ui.Text(c, "等你回答").FontSize(11).TextColor(t.Warning).FontWeight(500)
		case !running && (isActive || row.Hovered()):
			ui.Toolbar(c, func() {
				if rowAction(c, "check", "标记完成").Key("settle:" + s.ID).Clicked() {
					hub.ToggleArchiveSession(s.ID)
				}
			}).Label("会话操作").Padding(0).Shrink(0)
		case len(children) > 0:
			ui.Text(c, fmt.Sprintf("+%d", len(children))).FontSize(10.5).TextColor(t.TextMuted).
				Padding(1, 5).Radius(999).Background(t.Surface)
		case pinned:
			ui.Text(c, session.ProjectName(s.Cwd)).FontSize(11).TextColor(t.TextMuted).MaxLines(1)
		default:
			ts := s.UpdatedAt
			if ts == 0 {
				ts = s.CreatedAt
			}
			if age := shortAge(ts, time.Now()); age != "" {
				ui.Text(c, age).FontSize(11.5).TextColor(t.TextMuted).Shrink(0)
			}
		}
	})
}
