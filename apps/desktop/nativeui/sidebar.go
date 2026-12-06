package nativeui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
)

type sidebarRowItem struct {
	Kind    string
	Label   string
	Count   int
	Session SessionMetadata
	Pinned  bool
}

type sidebarPersistedState struct {
	PinnedIDs []string `json:"pinnedIds"`
}

func sidebarStateFilePath() string {
	base := strings.TrimSpace(os.Getenv("PIG_HOME"))
	if base == "" {
		dir, err := os.UserConfigDir()
		if err != nil || dir == "" {
			return ""
		}
		base = filepath.Join(dir, "pig")
	}
	return filepath.Join(base, "native-sidebar.json")
}

func (w *Workbench) loadSidebarPersisted() {
	p := sidebarStateFilePath()
	if p == "" {
		return
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var st sidebarPersistedState
	if json.Unmarshal(raw, &st) == nil && len(st.PinnedIDs) > 0 {
		w.pinnedIDs = slices.Clone(st.PinnedIDs)
	}
}

func (w *Workbench) saveSidebarPersisted() {
	p := sidebarStateFilePath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	raw, err := json.Marshal(sidebarPersistedState{PinnedIDs: w.pinnedIDs})
	if err != nil {
		return
	}
	_ = os.WriteFile(p, raw, 0o644)
}

func (w *Workbench) isPinned(id string) bool {
	return slices.Contains(w.pinnedIDs, id)
}

func (w *Workbench) togglePinned(id string) {
	if id == "" {
		return
	}
	if idx := slices.Index(w.pinnedIDs, id); idx >= 0 {
		w.pinnedIDs = append(w.pinnedIDs[:idx], w.pinnedIDs[idx+1:]...)
	} else {
		w.pinnedIDs = append([]string{id}, w.pinnedIDs...)
	}
	w.saveSidebarPersisted()
	w.rebuildFilteredSessions()
}

func (w *Workbench) matchesScopeFilter(cwd string) bool {
	if len(w.scopeFilter) == 0 {
		if w.projectFilter == "" || w.projectFilter == "全部项目" {
			return true
		}
		return w.projectName(cwd) == w.projectFilter
	}
	return w.scopeFilter[w.projectName(cwd)]
}

func (w *Workbench) childSessionsOf(parentID string) []SessionMetadata {
	var out []SessionMetadata
	for _, s := range w.sessions {
		if s.ParentSessionID == parentID {
			out = append(out, s)
		}
	}
	return out
}

func (w *Workbench) sidebarSections() (pinned, active, working, settled []SessionMetadata) {
	byID := make(map[string]SessionMetadata, len(w.sessions))
	pinnedSet := make(map[string]bool, len(w.pinnedIDs))
	q := strings.ToLower(strings.TrimSpace(w.searchQuery))

	matches := func(s SessionMetadata) bool {
		if s.ParentSessionID != "" {
			return false
		}
		if !w.matchesScopeFilter(s.Cwd) {
			return false
		}
		if q != "" {
			title := strings.ToLower(w.sessionTitle(s))
			cwd := strings.ToLower(s.Cwd)
			if !strings.Contains(title, q) && !strings.Contains(cwd, q) {
				return false
			}
		}
		return true
	}

	for _, s := range w.sessions {
		if !matches(s) {
			continue
		}
		byID[s.ID] = s
	}

	for _, id := range w.pinnedIDs {
		s, ok := byID[id]
		if !ok {
			continue
		}
		if _, isArchived := w.archives[id]; isArchived {
			continue
		}
		pinned = append(pinned, s)
		pinnedSet[id] = true
	}

	for _, s := range w.sessions {
		if !matches(s) || pinnedSet[s.ID] {
			continue
		}
		if _, isArchived := w.archives[s.ID]; isArchived {
			settled = append(settled, s)
			continue
		}
		if w.isSessionRunning(s.ID) {
			working = append(working, s)
			continue
		}
		active = append(active, s)
	}
	return pinned, active, working, settled
}

func (w *Workbench) rebuildFilteredSessions() {
	pinned, active, working, settled := w.sidebarSections()
	w.workingSessions = working
	w.settledSessions = settled
	rootCount := 0
	for _, s := range w.sessions {
		if s.ParentSessionID == "" {
			rootCount++
		}
	}
	w.rootSessionCount = rootCount

	w.filtered = w.filtered[:0]
	w.filtered = append(w.filtered, pinned...)
	w.filtered = append(w.filtered, active...)
	w.filtered = append(w.filtered, working...)
	if w.showArchived {
		w.filtered = append(w.filtered[:0], settled...)
	}

	nextRows := make([]sidebarRowItem, 0, len(pinned)+len(active)+2)
	if len(pinned) > 0 {
		nextRows = append(nextRows, sidebarRowItem{Kind: "header", Label: "置顶", Count: len(pinned)})
		for _, s := range pinned {
			nextRows = append(nextRows, sidebarRowItem{Kind: "session", Session: s, Pinned: true})
		}
	}
	if len(active) > 0 {
		if len(pinned) > 0 {
			nextRows = append(nextRows, sidebarRowItem{Kind: "header", Label: "进行中", Count: len(active)})
		}
		for _, s := range active {
			nextRows = append(nextRows, sidebarRowItem{Kind: "session", Session: s})
		}
	}
	w.sidebarRows = nextRows

	w.selectedRow = -1
	for i, row := range w.sidebarRows {
		if row.Kind == "session" && row.Session.ID == w.activeSessionID {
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
	w.pendingDeleteID = ""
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
			if idx := slices.Index(w.pinnedIDs, id); idx >= 0 {
				w.pinnedIDs = append(w.pinnedIDs[:idx], w.pinnedIDs[idx+1:]...)
				w.saveSidebarPersisted()
			}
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

func projectMonogram(name string) string {
	cleaned := strings.TrimSpace(name)
	if cleaned == "" {
		return "PG"
	}
	parts := strings.FieldsFunc(cleaned, func(r rune) bool {
		return r == '-' || r == '_' || r == ' ' || r == '.'
	})
	if len(parts) >= 2 {
		r1 := []rune(parts[0])
		r2 := []rune(parts[1])
		if len(r1) > 0 && len(r2) > 0 {
			return strings.ToUpper(string(r1[0]) + string(r2[0]))
		}
	}
	runes := []rune(cleaned)
	out := make([]rune, 0, 2)
	for _, r := range runes {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out = append(out, unicode.ToUpper(r))
			if len(out) == 2 {
				break
			}
		}
	}
	if len(out) == 0 {
		return "PG"
	}
	return string(out)
}

func (w *Workbench) searchableSessions(query string) []SessionMetadata {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]SessionMetadata, 0, len(w.sessions))
	for _, s := range w.sessions {
		if s.ParentSessionID != "" {
			continue
		}
		if q != "" {
			title := strings.ToLower(w.sessionTitle(s))
			proj := strings.ToLower(w.projectName(s.Cwd))
			cwd := strings.ToLower(s.Cwd)
			if !strings.Contains(title, q) && !strings.Contains(proj, q) && !strings.Contains(cwd, q) {
				continue
			}
		}
		out = append(out, s)
	}
	return out
}

func (w *Workbench) openFromSearch(id string) {
	w.searchModalOpen = false
	w.searchModalQuery = ""
	w.searchSelectedIdx = 0
	if _, isArchived := w.archives[id]; isArchived {
		w.settledExpanded = true
	} else if w.isSessionRunning(id) && !w.isPinned(id) {
		w.workingExpanded = true
	}
	w.selectSession(id)
}

func (w *Workbench) viewSidebar(c *ui.Context, pal Palette) {
	t := c.Theme()
	bar := c.TitleBar()
	topPad := max(bar.Bottom, float32(10))
	working := w.workingSessions
	settled := w.settledSessions
	rows := w.sidebarRows
	totalRootSessions := len(rows)
	countRoot := w.rootSessionCount

	ui.Column(c).Width(272).FillHeight().Background(pal.SidebarBg).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		ui.Row(c).Padding(topPad, 12, 6, 12).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
			ui.Text(c, "pig").Bold().FontSize(14.5)
			ui.Spacer(c)
			if len(w.scopeFilter) > 0 {
				if ui.Button(c, fmt.Sprintf("筛选(%d) ×", len(w.scopeFilter))).Key("clear-scope").
					Padding(2, 6).FontSize(11).Clicked() {
					clear(w.scopeFilter)
					w.rebuildFilteredSessions()
				}
			}
		})

		ui.Row(c).Padding(0, 12, 8, 12).Gap(4).AlignItems(ui.Center).Children(func() {
			if ui.Button(c, "+ 新会话").Key("new-session").Grow(1).Padding(5, 10).Clicked() {
				w.createSession("")
			}

			filterLabel := "筛选"
			if len(w.scopeFilter) > 0 {
				filterLabel = fmt.Sprintf("筛选 %d", len(w.scopeFilter))
			}
			filterBtn := ui.Button(c, filterLabel).Key("scope-filter").Padding(5, 8)
			if filterBtn.Clicked() {
				w.scopeMenuOpen = !w.scopeMenuOpen
			}
			ui.Popover(c, filterBtn, &w.scopeMenuOpen, func() {
				w.viewScopeMenu(c, pal)
			})

			if w.pickDirectory != nil {
				if ui.Button(c, "目录").Key("pick-dir").Padding(5, 8).Clicked() {
					w.pickAndCreateSession()
				}
			}

			if ui.Button(c, "搜索").Key("open-search").Padding(5, 8).Clicked() {
				w.searchModalOpen = true
				w.searchSelectedIdx = 0
			}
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

		if w.pendingDeleteID != "" {
			ui.Row(c).Padding(6, 12).Gap(6).AlignItems(ui.Center).Background(pal.DangerSubtle).
				BorderWidth(1, 0, 1, 0).BorderColor(pal.BorderSubtle).Children(func() {
				ui.Text(c, "确认删除该会话？").FontSize(12).TextColor(pal.DangerSolid).Grow(1)
				if ui.Button(c, "删除").Key("confirm-delete").Background(pal.DangerSolid).
					TextColor(t.AccentText).Padding(2, 8).FontSize(11.5).Clicked() {
					w.deleteSession(w.pendingDeleteID)
				}
				if ui.Button(c, "取消").Key("cancel-delete").Padding(2, 6).FontSize(11.5).Clicked() {
					w.pendingDeleteID = ""
				}
			})
		}

		w.sessionList.Key = func(i int) any {
			row := rows[i]
			if row.Kind == "header" {
				return "hdr:" + row.Label
			}
			return row.Session.ID
		}
		w.sessionList.Label = func(i int) string {
			row := rows[i]
			if row.Kind == "header" {
				return row.Label
			}
			return w.sessionTitle(row.Session)
		}
		w.sessionList.Selected = &w.selectedRow
		w.sessionList.SelectionColor = pal.SelectedBg
		w.sessionList.SelectionTextColor = t.Text

		c.Key("session-list")
		list := ui.List(c, &w.sessionList, totalRootSessions, func(i int) {
			row := rows[i]
			if row.Kind == "header" {
				ui.Row(c).FillWidth().Padding(6, 10, 2, 10).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, row.Label).FontSize(11).FontWeight(600).TextColor(t.TextMuted)
					ui.Text(c, fmt.Sprintf("%d", row.Count)).FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			w.viewSessionCard(c, pal, row.Session, row.Pinned, false)
		}).Grow(1).Padding(4, 8).Gap(3).Children(func() {
			if totalRootSessions == 0 {
				ui.Column(c).FillWidth().Padding(24, 14).Gap(8).AlignItems(ui.Center).Children(func() {
					msg := "暂无会话"
					if w.connecting {
						msg = "正在连接网关…"
					} else if countRoot > 0 {
						msg = "都整理好了"
					}
					ui.Text(c, msg).FontSize(13).TextColor(t.TextMuted)
					if !w.connecting {
						if ui.Button(c, "+ 新建会话").Key("empty-new-session").Padding(4, 12).Clicked() {
							w.createSession("")
						}
					}
				})
			}
		})
		if list.Changed() && w.selectedRow >= 0 && w.selectedRow < len(rows) {
			if row := rows[w.selectedRow]; row.Kind == "session" {
				w.selectSession(row.Session.ID)
			}
		}

		if len(working) > 0 || len(settled) > 0 || countRoot > 0 {
			w.viewSidebarShelves(c, pal, working, settled)
		}

		w.viewSidebarFooter(c, pal, countRoot)
	})
}

func (w *Workbench) viewScopeMenu(c *ui.Context, pal Palette) {
	t := c.Theme()
	opts := w.projectFilterOptions()
	ui.Column(c).Width(240).MaxHeight(300).Padding(8).Gap(4).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Padding(2, 4).Children(func() {
			ui.Text(c, "按项目筛选").FontSize(12).FontWeight(600).Grow(1)
			if len(w.scopeFilter) > 0 {
				if ui.Button(c, "全部显示").Key("scope-clear-all").Padding(1, 6).FontSize(11).Clicked() {
					clear(w.scopeFilter)
					w.rebuildFilteredSessions()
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
					checked := w.scopeFilter[name]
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
							delete(w.scopeFilter, name)
						} else {
							w.scopeFilter[name] = true
						}
						w.rebuildFilteredSessions()
					}
				}
			})
		})
	})
}

func (w *Workbench) viewSidebarShelves(c *ui.Context, pal Palette, working, settled []SessionMetadata) {
	t := c.Theme()
	ui.Column(c).FillWidth().Padding(4, 8).Gap(2).
		BorderWidth(1, 0, 0, 0).BorderColor(pal.BorderSubtle).Children(func() {
		if len(working) > 0 {
			c.Key("shelf-working")
			cp := ui.CollapsibleBase(c, &w.workingExpanded)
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
				arrow := "›"
				if w.workingExpanded {
					arrow = "⌄"
				}
				ui.Text(c, arrow).FontSize(12).TextColor(t.TextMuted)
			})
			cp.Panel(func() {
				ui.Column(c).FillWidth().Gap(2).Padding(2, 0).Children(func() {
					for _, s := range working {
						w.viewShelfSessionRow(c, pal, s, false)
					}
				})
			}).FillWidth()
		}

		c.Key("shelf-settled")
		cp := ui.CollapsibleBase(c, &w.settledExpanded)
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
			arrow := "›"
			if w.settledExpanded {
				arrow = "⌄"
			}
			ui.Text(c, arrow).FontSize(12).TextColor(t.TextMuted)
		})
		cp.Panel(func() {
			if len(settled) == 0 {
				ui.Text(c, "暂无已完成会话").FontSize(11.5).TextColor(t.TextMuted).Padding(4, 10)
				return
			}
			limit := min(len(settled), 10)
			ui.Column(c).FillWidth().Gap(2).Padding(2, 0).Children(func() {
				for _, s := range settled[:limit] {
					w.viewShelfSessionRow(c, pal, s, true)
				}
				if len(settled) > limit {
					ui.Text(c, fmt.Sprintf("还有 %d 个已完成会话，可用搜索查找", len(settled)-limit)).
						FontSize(11).TextColor(t.TextMuted).Padding(4, 8)
				}
			})
		}).FillWidth()
	})
}

func (w *Workbench) viewShelfSessionRow(c *ui.Context, pal Palette, s SessionMetadata, settled bool) {
	t := c.Theme()
	title := w.sessionTitle(s)
	isActive := s.ID == w.activeSessionID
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
				w.toggleArchiveSession(s.ID)
			}
		} else {
			if m.Item("标记完成").Chosen() {
				w.toggleArchiveSession(s.ID)
			}
		}
		if m.Item("重命名").Chosen() {
			w.renamingSessionID = s.ID
			w.renameDraft = title
		}
		m.Separator()
		if m.Item("删除会话").Chosen() {
			w.pendingDeleteID = s.ID
		}
	})
	row.Children(func() {
		if !settled && w.isSessionRunning(s.ID) {
			ui.Box(c).Size(6, 6).Radius(3).Background(pal.Cyan)
		}
		ui.Text(c, title).FontSize(12.5).MaxLines(1).Grow(1)
		if settled {
			if ui.Button(c, "恢复").Key("restore:"+s.ID).
				Padding(1, 6).Background(ui.Transparent).Border(0, ui.Transparent).
				TextColor(t.TextMuted).FontSize(11).Clicked() {
				w.toggleArchiveSession(s.ID)
			}
		}
	})
	if row.Clicked() {
		w.selectSession(s.ID)
	}
}

func (w *Workbench) viewSessionCard(c *ui.Context, pal Palette, s SessionMetadata, pinned, settled bool) {
	t := c.Theme()
	card := w.cards[s.ID]
	title := w.sessionTitle(s)
	project := w.projectName(s.Cwd)
	mono := projectMonogram(project)
	isActive := s.ID == w.activeSessionID
	running := w.isSessionRunning(s.ID)
	awaiting := w.isSessionAwaitingAnswer(s.ID)
	children := w.childSessionsOf(s.ID)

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
			w.togglePinned(s.ID)
		}
		if m.Item("重命名").Chosen() {
			w.renamingSessionID = s.ID
			w.renameDraft = title
		}
		archText := "标记完成"
		if settled {
			archText = "移回进行中"
		}
		if m.Item(archText).Chosen() {
			w.toggleArchiveSession(s.ID)
		}
		if len(children) > 0 {
			m.Separator()
			for _, ch := range children {
				childID := ch.ID
				if m.Item("子会话：" + w.sessionTitle(ch)).Chosen() {
					w.selectSession(childID)
				}
			}
		}
		m.Separator()
		if m.Item("删除会话").Chosen() {
			w.pendingDeleteID = s.ID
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
					w.toggleArchiveSession(s.ID)
				}
			} else if git, ok := w.workspaceGit[s.Cwd]; ok && git.Branch != "" {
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

func (w *Workbench) viewSidebarFooter(c *ui.Context, pal Palette, totalSessions int) {
	t := c.Theme()
	ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(pal.BorderSubtle).Children(func() {
		dotColor := t.Success
		statusText := fmt.Sprintf("%d 个会话", totalSessions)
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

		displayName := strings.TrimSpace(w.prefs.UserName)
		if displayName == "" {
			displayName = "Pig"
		}
		avatarText := projectMonogram(displayName)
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
			w.profileMenuOpen = !w.profileMenuOpen
		}
		ui.Popover(c, profileBtn, &w.profileMenuOpen, func() {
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
						w.themeOverride = it.ov
						w.prefs.Theme = it.val
						w.patchPreferences(map[string]any{"theme": it.val})
						w.profileMenuOpen = false
					}
				}
				if !w.connected && !w.connecting {
					if ui.Button(c, "重新连接网关").Key("prof-reconnect").FillWidth().Padding(4, 8).Clicked() {
						w.profileMenuOpen = false
						w.Start()
					}
				}
			})
		})

		if ui.Button(c, "设置").Key("open-settings").Padding(3, 8).Clicked() {
			w.openSettings()
		}
	})
}

func (w *Workbench) viewSessionSearchModal(c *ui.Context, pal Palette) {
	t := c.Theme()
	results := w.searchableSessions(w.searchModalQuery)
	if w.searchSelectedIdx >= len(results) {
		w.searchSelectedIdx = max(0, len(results)-1)
	}

	if c.Shortcut(0, ui.KeyEscape) {
		w.searchModalOpen = false
		return
	}
	if len(results) > 0 {
		if c.Shortcut(0, ui.KeyDown) {
			w.searchSelectedIdx = (w.searchSelectedIdx + 1) % len(results)
		}
		if c.Shortcut(0, ui.KeyUp) {
			w.searchSelectedIdx = (w.searchSelectedIdx - 1 + len(results)) % len(results)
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
				in := ui.TextInput(c, &w.searchModalQuery).
					Placeholder("搜索会话和项目…").Label("搜索会话弹层").Grow(1).AutoFocus()
				if in.Changed() {
					w.searchSelectedIdx = 0
				}
				if in.Submitted() && len(results) > 0 {
					w.openFromSearch(results[w.searchSelectedIdx].ID)
					return
				}
				if ui.Button(c, "关闭").Key("close-search-modal").Padding(3, 8).Clicked() {
					w.searchModalOpen = false
				}
			})

			if len(results) == 0 {
				msg := "没有匹配的会话"
				if strings.TrimSpace(w.searchModalQuery) != "" {
					msg = fmt.Sprintf("没有匹配「%s」的会话", strings.TrimSpace(w.searchModalQuery))
				}
				ui.Text(c, msg).FontSize(12.5).TextColor(t.TextMuted).Padding(16, 8)
				return
			}

			ui.Scroll(c).MaxHeight(360).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					for idx, s := range results {
						i := idx
						sess := s
						selected := i == w.searchSelectedIdx
						bg := ui.Transparent
						if selected {
							bg = pal.SelectedBg
						}
						_, isArchived := w.archives[sess.ID]
						item := ui.Row(c).Key("sr:"+sess.ID).FillWidth().Padding(7, 10).Radius(8).
							Background(bg).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
						item.Draw(func(p *ui.Painter, r ui.Rect) {
							if !selected && item.Hovered() {
								p.Fill(r, pal.HoverBg, 8)
							}
						})
						item.Children(func() {
							ui.Text(c, projectMonogram(w.projectName(sess.Cwd))).FontSize(10).FontWeight(700).
								TextColor(t.TextMuted).Padding(1, 4).Radius(4).Background(t.Surface)
							ui.Column(c).Gap(1).Grow(1).Children(func() {
								ui.Text(c, w.sessionTitle(sess)).FontSize(13).FontWeight(500).MaxLines(1)
								ui.Text(c, w.projectName(sess.Cwd)).FontSize(11).TextColor(t.TextMuted).MaxLines(1)
							})
							if isArchived {
								ui.Text(c, "已完成").FontSize(11).TextColor(t.TextMuted)
							} else if w.isSessionRunning(sess.ID) {
								ui.Text(c, "工作中").FontSize(11).TextColor(pal.Cyan)
							}
						})
						if item.Clicked() {
							w.openFromSearch(sess.ID)
						}
					}
				})
			})
		})
	})
}
