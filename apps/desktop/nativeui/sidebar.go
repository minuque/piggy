package nativeui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (w *Workbench) rebuildFilteredSessions() {
	q := strings.ToLower(strings.TrimSpace(w.searchQuery))
	w.filtered = w.filtered[:0]
	for _, s := range w.sessions {
		if s.ParentSessionID != "" {
			continue
		}
		_, archived := w.archives[s.ID]
		if archived != w.showArchived {
			continue
		}
		if w.projectFilter != "" && w.projectFilter != "全部项目" && w.projectName(s.Cwd) != w.projectFilter {
			continue
		}
		if q != "" {
			title := strings.ToLower(w.sessionTitle(s))
			cwd := strings.ToLower(s.Cwd)
			if !strings.Contains(title, q) && !strings.Contains(cwd, q) {
				continue
			}
		}
		w.filtered = append(w.filtered, s)
	}
	w.selectedRow = -1
	for i, s := range w.filtered {
		if s.ID == w.activeSessionID {
			w.selectedRow = i
			break
		}
	}
}

func (w *Workbench) projectFilterOptions() []string {
	seen := make(map[string]struct{})
	opts := []string{"全部项目"}
	for _, s := range w.sessions {
		if s.ParentSessionID != "" || s.Cwd == "" {
			continue
		}
		name := w.projectName(s.Cwd)
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		opts = append(opts, name)
	}
	return opts
}

func (w *Workbench) renameSession(id, name string) {
	w.renamingSessionID = ""
	if w.client == nil || id == "" {
		return
	}
	trimmed := strings.TrimSpace(name)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := w.client.RenameSession(ctx, id, trimmed); err != nil {
			w.runUI(func() {
				w.noticeText = "重命名失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			for i := range w.sessions {
				if w.sessions[i].ID == id {
					w.sessions[i].SessionName = trimmed
					break
				}
			}
			if b := w.peekBucket(id); b != nil && b.Transcript != nil {
				b.Transcript.Snapshot.Name = trimmed
			}
			if w.transcript != nil && w.transcript.Snapshot.ID == id {
				w.transcript.Snapshot.Name = trimmed
			}
			w.rebuildFilteredSessions()
		})
	}()
}

func (w *Workbench) toggleArchiveSession(id string) {
	if w.client == nil || id == "" {
		return
	}
	_, isArchived := w.archives[id]
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var (
			next map[string]int64
			err  error
		)
		if isArchived {
			next, err = w.client.PatchSessionArchives(ctx, nil, []string{id})
		} else {
			next, err = w.client.PatchSessionArchives(ctx, []string{id}, nil)
		}
		if err != nil {
			w.runUI(func() {
				w.noticeText = "归档更新失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			if next != nil {
				w.archives = next
			}
			w.rebuildFilteredSessions()
		})
	}()
}

func (w *Workbench) deleteSession(id string) {
	if w.client == nil || id == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := w.client.DeleteSession(ctx, id); err != nil {
			w.runUI(func() {
				w.noticeText = "删除会话失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			delete(w.archives, id)
			delete(w.cards, id)
			delete(w.buckets, id)
			next := w.sessions[:0]
			for _, s := range w.sessions {
				if s.ID != id {
					next = append(next, s)
				}
			}
			w.sessions = next
			if w.activeSessionID == id {
				w.activeSessionID = ""
				w.syncActiveFromBucket()
				w.syncWatchedSession()
			}
			w.syncCloseGuard()
			w.rebuildFilteredSessions()
			if w.activeSessionID == "" && len(w.filtered) > 0 {
				w.selectSession(w.filtered[0].ID)
			}
		})
	}()
}

func (w *Workbench) sessionTitle(s SessionMetadata) string {
	if strings.TrimSpace(s.SessionName) != "" {
		return strings.TrimSpace(s.SessionName)
	}
	if card, ok := w.cards[s.ID]; ok && strings.TrimSpace(card.FirstMessage) != "" {
		first := strings.ReplaceAll(strings.TrimSpace(card.FirstMessage), "\n", " ")
		runes := []rune(first)
		if len(runes) > 36 {
			return string(runes[:36]) + "…"
		}
		return first
	}
	if len(s.ID) > 8 {
		return "会话 " + s.ID[:8]
	}
	return "新会话"
}

func (w *Workbench) projectName(cwd string) string {
	if strings.TrimSpace(cwd) == "" {
		return "未指定目录"
	}
	base := filepath.Base(cwd)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return cwd
	}
	return base
}

func (w *Workbench) viewSidebar(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	topPad := max(bar.Bottom, float32(10))

	ui.Column(c).Width(264).FillHeight().Background(pal.SidebarBg).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Row(c).Padding(topPad, 12, 8, 12).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Text(c, "pig").Bold().FontSize(15)
			ui.Spacer(c)
			if ui.Button(c, "+ 新会话").Key("new-session").Padding(4, 10).Clicked() {
				w.createSession("")
			}
			if w.pickDirectory != nil {
				if ui.Button(c, "目录").Key("pick-dir").Padding(4, 8).Clicked() {
					w.pickAndCreateSession()
				}
			}
		})

		ui.Column(c).Padding(0, 12, 8, 12).Gap(6).Children(func() {
			c.Key("session-search")
			if ui.TextInput(c, &w.searchQuery).Placeholder("搜索会话或目录…").Label("搜索会话").FillWidth().Changed() {
				w.rebuildFilteredSessions()
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				opts := w.projectFilterOptions()
				if w.projectFilter == "" {
					w.projectFilter = "全部项目"
				}
				c.Key("project-filter")
				if ui.Select(c, &w.projectFilter, opts).Grow(1).Changed() {
					w.rebuildFilteredSessions()
				}
				archLabel := "归档"
				if w.showArchived {
					archLabel = "返回"
				}
				if ui.Button(c, archLabel).Key("toggle-archived").Padding(4, 8).Clicked() {
					w.showArchived = !w.showArchived
					w.rebuildFilteredSessions()
				}
			})
		})

		if w.renamingSessionID != "" {
			ui.Row(c).Padding(4, 12, 8, 12).Gap(6).AlignItems(ui.Center).Children(func() {
				c.Key("rename-input:" + w.renamingSessionID)
				in := ui.TextInput(c, &w.renameDraft).Placeholder("输入新名称…").Grow(1).AutoFocus()
				if in.Submitted() {
					w.renameSession(w.renamingSessionID, w.renameDraft)
				}
				if ui.PrimaryButton(c, "保存").Padding(3, 8).Clicked() {
					w.renameSession(w.renamingSessionID, w.renameDraft)
				}
				if ui.Button(c, "取消").Padding(3, 6).Clicked() {
					w.renamingSessionID = ""
				}
			})
		}

		w.sessionList.Key = func(i int) any { return w.filtered[i].ID }
		w.sessionList.Label = func(i int) string { return w.sessionTitle(w.filtered[i]) }
		w.sessionList.Selected = &w.selectedRow
		w.sessionList.SelectionColor = pal.SelectedBg
		w.sessionList.SelectionTextColor = t.Text

		c.Key("session-list")
		list := ui.List(c, &w.sessionList, len(w.filtered), func(i int) {
			w.viewSessionRow(c, pal, w.filtered[i])
		}).Grow(1).Padding(4, 8).Gap(2).Children(func() {
			if len(w.filtered) == 0 {
				msg := "暂无会话"
				if w.connecting {
					msg = "正在连接网关…"
				}
				ui.Text(c, msg).TextColor(t.TextMuted).Padding(16)
			}
		})
		if list.Changed() && w.selectedRow >= 0 && w.selectedRow < len(w.filtered) {
			w.selectSession(w.filtered[w.selectedRow].ID)
		}

		ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).
			BorderWidth(1, 0, 0, 0).BorderColor(pal.BorderSubtle).Children(func() {
			dotColor := t.Success
			statusText := fmt.Sprintf("%d 个会话", len(w.filtered))
			if !w.connected {
				dotColor = t.TextMuted
				if w.connecting {
					dotColor = pal.Cyan
					statusText = "连接中…"
				} else if w.connError != "" {
					dotColor = pal.DangerSolid
					statusText = "未连接"
				}
			}
			ui.Box(c).Size(7, 7).Radius(4).Background(dotColor)
			ui.Text(c, statusText).FontSize(12).TextColor(t.TextMuted)
			ui.Spacer(c)
			if !w.connected && !w.connecting {
				if ui.Button(c, "重连").Padding(2, 8).Clicked() {
					w.Start()
				}
			}
			if ui.Button(c, "设置").Key("open-settings").Padding(2, 8).Clicked() {
				w.openSettings()
			}
		})
	})
}

func (w *Workbench) viewSessionRow(c *ui.Context, pal Palette, s SessionMetadata) {
	t := c.Theme()
	card := w.cards[s.ID]
	title := w.sessionTitle(s)
	project := w.projectName(s.Cwd)
	isActive := s.ID == w.activeSessionID
	_, isArchived := w.archives[s.ID]
	running := w.isSessionRunning(s.ID)
	awaiting := w.isSessionAwaitingAnswer(s.ID)

	row := ui.Column(c).FillWidth().Padding(8, 10).Gap(3).Radius(6)
	row.ContextMenu(func(m *ui.Menu) {
		if m.Item("重命名").Chosen() {
			w.renamingSessionID = s.ID
			w.renameDraft = title
		}
		archText := "归档"
		if isArchived {
			archText = "取消归档"
		}
		if m.Item(archText).Chosen() {
			w.toggleArchiveSession(s.ID)
		}
		m.Separator()
		if m.Item("删除会话").Chosen() {
			w.deleteSession(s.ID)
		}
	})
	row.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if awaiting || running {
				ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
			}
			txt := ui.Text(c, title).FontSize(13).MaxLines(1).Grow(1)
			if isActive {
				txt.FontWeight(600)
			}
			if awaiting {
				ui.Text(c, "等你回答").FontSize(11).TextColor(pal.Cyan).FontWeight(500)
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, project).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1).Grow(1)
			if git, ok := w.workspaceGit[s.Cwd]; ok && git.Branch != "" {
				ui.Text(c, git.Branch).FontSize(11).TextColor(t.TextMuted).MaxLines(1)
			}
			if card.MessageCount > 0 {
				ui.Text(c, fmt.Sprintf("%d", card.MessageCount)).FontSize(11).TextColor(t.TextMuted)
			}
		})
	})
}
