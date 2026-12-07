package sidebar

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewShelves(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, working, settled []gateway.SessionMetadata) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(4, 8).Gap(2).
		BorderWidth(1, 0, 0, 0).BorderColor(pal.BorderSubtle).Children(func() {
		if len(working) > 0 {
			c.Key("shelf-working")
			cp := ui.CollapsibleBase(c, &st.WorkingExpanded)
			tr := cp.Trigger.Label(fmt.Sprintf("工作中 %d", len(working))).
				FillWidth().AlignItems(ui.Center).Gap(6).Padding(5, 8).Radius(6).Cursor(ui.CursorPointer)
			tr.Draw(func(p *ui.Painter, r ui.Rect) {
				if tr.Hovered() {
					p.Fill(r, pal.HoverBg, 6)
				}
			})
			tr.Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
				ui.Text(c, "工作中").FontSize(12).TextColor(t.TextMuted).Grow(1)
				ui.Text(c, fmt.Sprintf("%d", len(working))).FontSize(11.5).TextColor(t.TextMuted)
				arrow := "chevron-right"
				if st.WorkingExpanded {
					arrow = "chevron-down"
				}
				ui.Icon(c, theme.Icon(arrow)).Size(14, 14).TextColor(t.TextMuted)
			})
			cp.Panel(func() {
				ui.Column(c).FillWidth().Gap(2).Padding(2, 0).Children(func() {
					for _, s := range working {
						viewShelfSessionRow(c, pal, st, hub, s, false)
					}
				})
			}).FillWidth()
		}

		c.Key("shelf-settled")
		cp := ui.CollapsibleBase(c, &st.SettledExpanded)
		tr := cp.Trigger.Label(fmt.Sprintf("已完成 %d", len(settled))).
			FillWidth().AlignItems(ui.Center).Gap(6).Padding(5, 8).Radius(6).Cursor(ui.CursorPointer)
		tr.Draw(func(p *ui.Painter, r ui.Rect) {
			if tr.Hovered() {
				p.Fill(r, pal.HoverBg, 6)
			}
		})
		tr.Children(func() {
			ui.Text(c, "已完成").FontSize(12).TextColor(t.TextMuted).Grow(1)
			ui.Text(c, fmt.Sprintf("%d", len(settled))).FontSize(11.5).TextColor(t.TextMuted)
			arrow := "chevron-right"
			if st.SettledExpanded {
				arrow = "chevron-down"
			}
			ui.Icon(c, theme.Icon(arrow)).Size(14, 14).TextColor(t.TextMuted)
		})
		cp.Panel(func() {
			if len(settled) == 0 {
				ui.Text(c, "暂无已完成会话").FontSize(11.5).TextColor(t.TextMuted).Padding(4, 10)
				return
			}
			limit := min(len(settled), 10)
			ui.Column(c).FillWidth().Gap(2).Padding(2, 0).Children(func() {
				for _, s := range settled[:limit] {
					viewShelfSessionRow(c, pal, st, hub, s, true)
				}
				if len(settled) > limit {
					ui.Text(c, fmt.Sprintf("还有 %d 个已完成会话，可用搜索查找", len(settled)-limit)).
						FontSize(11).TextColor(t.TextMuted).Padding(4, 8)
				}
			})
		}).FillWidth()
	})
}

func viewShelfSessionRow(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, s gateway.SessionMetadata, settled bool) {
	title := hub.SessionTitle(s)
	isActive := s.ID == hub.ActiveSessionID
	bg := ui.Transparent
	if isActive {
		bg = pal.SelectedBg
	}
	row := ui.Row(c).Key("shelf-item:"+s.ID).FillWidth().Padding(5, 8).Radius(6).
		Background(bg).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if !isActive && row.Hovered() {
			p.Fill(r, pal.HoverBg, 6)
		}
	})
	row.ContextMenu(func(m *ui.Menu) {
		if settled {
			if m.Item("移回进行中").Chosen() {
				hub.ToggleArchiveSession(s.ID)
			}
		} else {
			if m.Item("标记完成").Chosen() {
				hub.ToggleArchiveSession(s.ID)
			}
		}
		if m.Item("重命名").Chosen() {
			st.RenamingSessionID = s.ID
			st.RenameDraft = title
		}
		m.Separator()
		if m.Item("删除会话").Chosen() {
			st.PendingDeleteID = s.ID
		}
	})
	row.Children(func() {
		if !settled && hub.IsSessionRunning(s.ID) {
			ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
		}
		ui.Text(c, title).FontSize(12.5).MaxLines(1).Grow(1)
		if settled {
			ui.Toolbar(c, func() {
				if theme.IconButton(c, "rotate-cw", "移回进行中").Key("restore:"+s.ID).Clicked() {
					hub.ToggleArchiveSession(s.ID)
				}
			}).Label("会话操作").Padding(0).Shrink(0)
		}
	})
	if row.Clicked() {
		hub.SelectSession(s.ID)
	}
}

func viewFooter(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub, totalSessions int, act Actions) {
	t := c.Theme()
	ui.Row(c).Padding(6, 6, 6, 12).Gap(8).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(pal.BorderSubtle).Children(func() {
		dotColor := t.Success
		statusText := fmt.Sprintf("%d 个会话", totalSessions)
		if !hub.Connected {
			dotColor = t.TextMuted
			statusText = "未连接"
			if hub.Connecting {
				dotColor = pal.Cyan
				statusText = "连接中…"
			} else if hub.ConnError != "" {
				dotColor = pal.DangerSolid
			}
		}

		displayName := strings.TrimSpace(hub.Prefs.UserName)
		if displayName == "" {
			displayName = "Pig"
		}
		avatarText := ProjectMonogram(displayName)
		if r := []rune(avatarText); len(r) > 1 {
			avatarText = string(r[:1])
		}

		profileBtn := ui.Row(c).Key("profile-menu").Grow(1).Gap(6).AlignItems(ui.Center).
			Padding(3, 5).Radius(6).Cursor(ui.CursorPointer)
		profileBtn.Draw(func(p *ui.Painter, r ui.Rect) {
			if profileBtn.Hovered() {
				p.Fill(r, pal.HoverBg, 6)
			}
		})
		profileBtn.Children(func() {
			ui.Box(c).Size(7, 7).Radius(4).Background(dotColor)
			ui.Text(c, avatarText).FontSize(11).FontWeight(700).TextColor(t.Accent).
				Padding(2, 6).Radius(999).Background(pal.SelectedBg)
			ui.Column(c).Gap(0).Grow(1).Children(func() {
				ui.Text(c, displayName).FontSize(12).FontWeight(500).MaxLines(1)
				ui.Text(c, statusText).FontSize(10.5).TextColor(t.TextMuted).MaxLines(1)
			})
		})
		if profileBtn.Clicked() {
			st.ProfileMenuOpen = !st.ProfileMenuOpen
		}
		ui.Popover(c, profileBtn, &st.ProfileMenuOpen, func() {
			ui.Column(c).Width(200).Padding(8).Gap(4).Children(func() {
				ui.Text(c, "外观主题").FontSize(11).TextColor(t.TextMuted).Padding(2, 6)
				for _, item := range []struct {
					label string
					val   string
					ov    int
				}{
					{"跟随系统", "auto", 0},
					{"浅色", "light", 1},
					{"深色", "dark", 2},
				} {
					it := item
					if ui.Button(c, it.label).Key("prof-theme:"+it.val).FillWidth().Padding(4, 8).Clicked() {
						if act.SetTheme != nil {
							act.SetTheme(it.val, it.ov)
						}
						st.ProfileMenuOpen = false
					}
				}
				if !hub.Connected && !hub.Connecting && act.Reconnect != nil {
					if ui.Button(c, "重新连接网关").Key("prof-reconnect").FillWidth().Padding(4, 8).Clicked() {
						st.ProfileMenuOpen = false
						act.Reconnect()
					}
				}
			})
		})

		ui.Toolbar(c, func() {
			if act.HasPickDirectory && act.PickAndCreate != nil {
				if theme.IconButton(c, "folder-plus", "选择目录新建会话").Key("pick-dir").Clicked() {
					act.PickAndCreate()
				}
			}
			if theme.IconButton(c, "settings", "设置").Key("open-settings").Clicked() {
				if act.OpenSettings != nil {
					act.OpenSettings()
				}
			}
		}).Label("侧栏操作").Padding(0).Shrink(0)
	})
}

func ViewSearchModal(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	results := SearchableSessions(hub, st.SearchModalQuery)
	if st.SearchSelectedIdx >= len(results) {
		st.SearchSelectedIdx = max(0, len(results)-1)
	}

	if c.Shortcut(0, ui.KeyEscape) {
		st.SearchModalOpen = false
		return
	}
	if len(results) > 0 {
		if c.Shortcut(0, ui.KeyDown) {
			st.SearchSelectedIdx = (st.SearchSelectedIdx + 1) % len(results)
		}
		if c.Shortcut(0, ui.KeyUp) {
			st.SearchSelectedIdx = (st.SearchSelectedIdx - 1 + len(results)) % len(results)
		}
	}

	overlay := ui.Column(c).Key("search-overlay").Absolute().Fill().
		Background(ui.RGBA(0, 0, 0, 0.35)).AlignItems(ui.Center).Justify(ui.Start).Padding(72, 24)
	overlay.Children(func() {
		panel := ui.Column(c).Key("search-dialog").Width(520).MaxHeight(460).Padding(12, 14).Gap(8).Radius(12).
			Background(pal.SurfaceCard).Border(1, t.Border)
		panel.Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("search-modal-input")
				in := ui.TextInput(c, &st.SearchModalQuery).
					Placeholder("搜索会话和项目…").Label("搜索会话弹层").Grow(1).AutoFocus()
				if in.Changed() {
					st.SearchSelectedIdx = 0
				}
				if in.Submitted() && len(results) > 0 {
					st.OpenFromSearch(results[st.SearchSelectedIdx].ID, hub)
					return
				}
				ui.Toolbar(c, func() {
					if theme.IconButton(c, "x", "关闭").Key("close-search-modal").Clicked() {
						st.SearchModalOpen = false
					}
				}).Label("搜索").Padding(0).Shrink(0)
			})

			if len(results) == 0 {
				msg := "没有匹配的会话"
				if strings.TrimSpace(st.SearchModalQuery) != "" {
					msg = fmt.Sprintf("没有匹配「%s」的会话", strings.TrimSpace(st.SearchModalQuery))
				}
				ui.Text(c, msg).FontSize(12.5).TextColor(t.TextMuted).Padding(16, 8)
				return
			}

			ui.Scroll(c).MaxHeight(360).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					for idx, s := range results {
						i := idx
						sess := s
						selected := i == st.SearchSelectedIdx
						bg := ui.Transparent
						if selected {
							bg = pal.SelectedBg
						}
						_, isArchived := hub.Archives[sess.ID]
						item := ui.Row(c).Key("sr:"+sess.ID).FillWidth().Padding(7, 10).Radius(8).
							Background(bg).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
						item.Draw(func(p *ui.Painter, r ui.Rect) {
							if !selected && item.Hovered() {
								p.Fill(r, pal.HoverBg, 8)
							}
						})
						item.Children(func() {
							ui.Text(c, ProjectMonogram(session.ProjectName(sess.Cwd))).FontSize(10).FontWeight(700).
								TextColor(t.TextMuted).Padding(1, 4).Radius(4).Background(t.Surface)
							ui.Column(c).Gap(1).Grow(1).Children(func() {
								ui.Text(c, hub.SessionTitle(sess)).FontSize(13).FontWeight(500).MaxLines(1)
								ui.Text(c, session.ProjectName(sess.Cwd)).FontSize(11).TextColor(t.TextMuted).MaxLines(1)
							})
							if isArchived {
								ui.Text(c, "已完成").FontSize(11).TextColor(t.TextMuted)
							} else if hub.IsSessionRunning(sess.ID) {
								ui.Text(c, "工作中").FontSize(11).TextColor(pal.Cyan)
							}
						})
						if item.Clicked() {
							st.OpenFromSearch(sess.ID, hub)
						}
					}
				})
			})
		})
	})
}
