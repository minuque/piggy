package sidebar

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ChildTerminal = "term"
	ChildBrowser  = "tab"
	ChildSubagent = "subagent"
	ChildSideChat = "side"
)

type Child struct {
	Kind  string
	ID    string
	Label string
}

func (s *State) childRows(b folderBuilder, parentID string) []RowItem {
	hub := b.hub
	var out []RowItem
	if s.ChildrenOf != nil {
		for _, c := range s.ChildrenOf(parentID) {
			out = append(out, RowItem{Kind: "child", ChildKind: c.Kind, ChildID: c.ID, ParentID: parentID, Title: c.Label, Indent: 1})
		}
	}
	for _, side := range hub.SideChatsOf(parentID) {
		out = append(out, RowItem{Kind: "child", ChildKind: ChildSideChat, ChildID: side.ID, ParentID: parentID, Title: hub.SessionTitle(side), Indent: 1})
	}
	for _, sub := range b.subagents[parentID] {
		if _, archived := hub.Archives[sub.ID]; archived && sub.ID != hub.ActiveSessionID {
			continue
		}
		out = append(out, RowItem{Kind: "child", ChildKind: ChildSubagent, ChildID: sub.ID, ParentID: parentID, Title: hub.SessionTitle(sub), Indent: 1})
	}
	return out
}

func drawTreeBranch(p *ui.Painter, r ui.Rect, leadSize float32, hasNext bool) {
	col := theme.TextFaint
	x := r.X + theme.Space2 + leadSize/2 - 0.5
	top := r.Y - listRowGap
	midY := r.Y + r.H/2
	end := x + 8.5
	if hasNext {
		var trunk ui.Path
		trunk.Cap(ui.ButtCap)
		trunk.MoveTo(x, top)
		trunk.LineTo(x, r.Y+r.H)
		p.StrokePath(&trunk, 1, col)
		var tee ui.Path
		tee.Cap(ui.ButtCap)
		tee.MoveTo(x+0.5, midY)
		tee.LineTo(end, midY)
		p.StrokePath(&tee, 1, col)
		return
	}
	rad := float32(5)
	var elbow ui.Path
	elbow.Cap(ui.ButtCap).Join(ui.RoundJoin)
	elbow.MoveTo(x, top)
	elbow.LineTo(x, midY-rad)
	elbow.QuadTo(x, midY, x+rad, midY)
	elbow.LineTo(end, midY)
	p.StrokePath(&elbow, 1, col)
}

func childIcon(kind string) string {
	switch kind {
	case ChildTerminal:
		return "terminal"
	case ChildBrowser:
		return "globe"
	case ChildSideChat:
		return "messages-square"
	default:
		return "bot"
	}
}

func viewChildRow(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	hovered := ui.NewSignal(false)
	isActive := func() bool { return st.SelectedSel.Is(item.Key()) }
	row := ui.Row().Style(
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(func() style.Edges { return style.Pad(0, theme.Space2, 0, titleIndent(ts)) }),
		style.Gap(theme.Space2),
		style.Radius(theme.RadiusMD),
		style.Align(style.Center),
		theme.SidebarHover(st.glass),
		theme.RaisedLift(isActive),
	).OnHover(hovered.Set)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTreeBranch(p, r, leadIconSize(ts), !st.treeTails.Get()[item.Key()])
	})
	switch item.ChildKind {
	case ChildSubagent:
		attachSubagentContextMenu(row, st, hub, act, item)
	case ChildSideChat:
		attachSideChatContextMenu(row, st, hub, act, item)
	}
	row.Children(func() {
		theme.StaticIconFunc(childIcon(item.ChildKind), theme.IconMD, func() style.Color {
			if isActive() || hovered.Get() {
				return style.Palette.Text
			}
			return style.Palette.TextMuted
		}).Style(theme.InlineIcon(func() float32 { return bodyFontSize(ts) }))
		textColor := func() style.Color {
			if isActive() || hovered.Get() {
				return style.Palette.Text
			}
			return style.Palette.TextMuted
		}
		if item.ChildKind == ChildSideChat {
			renameableTitle(ts, st, hub, item.ChildID, 26, func() {
				clippedTitle(st, item.ChildID, item.Title,
					style.FontSize(func() float32 { return bodyFontSize(ts) }),
					style.FontWeight(theme.WeightRegular),
					style.TextColor(textColor),
				)
			})
		} else {
			clippedText(item.Title,
				style.FontSize(func() float32 { return bodyFontSize(ts) }),
				style.FontWeight(theme.WeightRegular),
				style.TextColor(textColor),
			)
		}
		ui.Show(func() bool { return item.ChildKind != ChildSideChat || st.RenamingSessionID.Get() != item.ChildID }, func() {
			trailing(func() {
				viewChildTrailing(ts, st, hub, act, item, hovered)
			})
		})
	})
}

func subagentRunning(hub *session.Hub, item RowItem) bool {
	return hub.IsSessionRunning(item.ChildID) || hub.SubagentTask(item.ParentID, item.ChildID) != ""
}

func stopSubagent(hub *session.Hub, item RowItem) {
	work := session.WorkItem{Kind: session.WorkSubagent, SessionID: item.ChildID, Title: item.Title}
	if task := hub.SubagentTask(item.ParentID, item.ChildID); task != "" {
		work.Kind, work.TaskID = session.WorkBashTask, task
	}
	hub.RequestStop(item.ParentID, work)
}

func stopSideChat(hub *session.Hub, item RowItem) {
	hub.RequestStop(item.ParentID, session.WorkItem{Kind: session.WorkSubagent, SessionID: item.ChildID, Title: item.Title})
}

func viewSideChatHoverActions(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem) {
	id := item.ChildID
	ui.Row().Style(style.Gap(theme.SpaceHalf), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		borderlessIconAction(ts, "pencil", locales.CommonRename(), "rename-side:"+id, func() {
			startSideChatRename(st, hub, item)
		})
		del := ui.ButtonBase().Key("delete-side:"+id).Label(locales.SidebarDeleteSession()).Tooltip(locales.SidebarDeleteSession()).
			Disabled(func() bool {
				st.SessionsRev.Get()
				return sessionDeleteDisabled(hub, id)
			}).
			Style(
				style.Height(func() float32 { return statusIconSize(ts) + 4 }),
				style.Padding(0, theme.SpaceHalf),
				style.Align(style.Center),
				style.Cursor(style.CursorPointer),
				style.NoShrink(true),
			).OnClick(func() {
			st.RequestDeleteSession(hub, id)
		})
		del.Children(func() {
			ui.Dynamic(func() {
				theme.StaticIconFor(del, "trash-2", statusIconSize(ts), style.Palette.TextMuted, style.Palette.Danger)
			})
		})
		more := ui.ButtonBase().Key("more-side:"+id).Label(locales.WorkspaceMore()).Tooltip(locales.WorkspaceMore()).Style(
			style.Height(func() float32 { return statusIconSize(ts) + 4 }),
			style.Padding(0, theme.SpaceHalf),
			style.Align(style.Center),
			style.Cursor(style.CursorPointer),
			style.NoShrink(true),
		)
		more.Children(func() {
			ui.Dynamic(func() {
				theme.StaticIconFor(more, "ellipsis", statusIconSize(ts), style.Palette.TextMuted, style.Palette.Text)
			})
		})
		more.Menu(func(m *ui.Menu) {
			kit.StyleMenu(m)
			populateSideChatMenu(m, st, hub, act, item)
		})
	})
}

func viewChildTrailing(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item RowItem, hovered *ui.Signal[bool]) {
	if item.ChildKind == ChildSubagent {
		ui.Show(func() bool {
			st.SessionsRev.Get()
			return subagentRunning(hub, item)
		}, func() {
			stopRowAction(locales.ComposerStop()).Key("stop-sub:" + item.ChildID).OnClick(func() { stopSubagent(hub, item) })
		}, func() {
			ui.Show(func() bool {
				st.SessionsRev.Get()
				_, archived := hub.Archives[item.ChildID]
				return hovered.Get() && !archived
			}, func() {
				borderlessAction(ts, "check", locales.SidebarSettleShort(), "settle:"+item.ChildID, func() {
					hub.ArchiveSubagents([]string{item.ChildID})
				})
			})
		})
		return
	}
	if item.ChildKind == ChildSideChat {
		ui.Show(func() bool {
			st.SessionsRev.Get()
			return hub.IsSessionRunning(item.ChildID)
		}, func() {
			stopRowAction(locales.ComposerStop()).Key("stop-side:" + item.ChildID).OnClick(func() {
				stopSideChat(hub, item)
			})
		}, func() {
			ui.Show(hovered.Get, func() {
				viewSideChatHoverActions(ts, st, hub, act, item)
			})
		})
		return
	}
	ui.Show(hovered.Get, func() {
		theme.SmallCloseButton(locales.CommonClose()).Key("close-child:" + item.ChildKind + ":" + item.ChildID).OnClick(func() {
			if act.CloseChild != nil {
				act.CloseChild(item.ParentID, item.ChildKind, item.ChildID)
			}
		})
	})
}

type badgeEntry struct {
	label string
	open  func()
}

type badgeGroup struct {
	kind    string
	icon    string
	label   string
	entries []badgeEntry
}

func inboxBadgeGroups(st *State, hub *session.Hub, act Actions, id string) []badgeGroup {
	openChild := func(kind, childID string) func() {
		return func() {
			if act.OpenChild != nil {
				act.OpenChild(id, kind, childID)
			}
		}
	}
	term := badgeGroup{kind: ChildTerminal, icon: "terminal", label: locales.TerminalToggle()}
	tab := badgeGroup{kind: ChildBrowser, icon: "globe", label: locales.BrowserToggle()}
	if st.ChildrenOf != nil {
		for _, c := range st.ChildrenOf(id) {
			e := badgeEntry{label: c.Label, open: openChild(c.Kind, c.ID)}
			if c.Kind == ChildTerminal {
				term.entries = append(term.entries, e)
			} else {
				tab.entries = append(tab.entries, e)
			}
		}
	}
	sub := badgeGroup{kind: ChildSubagent, icon: "bot", label: locales.SidebarSubagents()}
	for _, m := range hub.SubagentsOf(id) {
		sid := m.ID
		sub.entries = append(sub.entries, badgeEntry{label: hub.SessionTitle(m), open: func() { hub.SelectSession(sid) }})
	}
	side := badgeGroup{kind: ChildSideChat, icon: "messages-square", label: locales.SideChat()}
	for _, m := range hub.SideChatsOf(id) {
		side.entries = append(side.entries, badgeEntry{label: hub.SessionTitle(m), open: openChild(ChildSideChat, m.ID)})
	}
	parent := badgeGroup{kind: "parent", icon: "split", label: locales.SidebarOpenParent()}
	if self, ok := hub.SessionByID(id); ok && self.ParentSessionID != "" {
		if p, ok := hub.SessionByID(self.ParentSessionID); ok {
			parent.entries = []badgeEntry{{label: hub.SessionTitle(p), open: func() { hub.SelectSession(p.ID) }}}
		}
	}
	var out []badgeGroup
	for _, g := range []badgeGroup{term, tab, side, sub, parent} {
		if len(g.entries) > 0 {
			out = append(out, g)
		}
	}
	return out
}

func viewInboxBadges(st *State, hub *session.Hub, act Actions, id string) {
	ui.Dynamic(func() {
		st.SessionsRev.Get()
		for _, g := range inboxBadgeGroups(st, hub, act, id) {
			viewInboxBadge(g, id)
		}
	})
}

func viewInboxBadge(g badgeGroup, id string) {
	n := len(g.entries)
	tip := g.label
	if n > 1 {
		tip = fmt.Sprintf("%s · %d", g.label, n)
	}
	btn := ui.ButtonBase().Key("badge:"+g.kind+":"+id).Label(tip).Tooltip(tip).Style(
		style.Height(20),
		style.Padding(0, theme.Space1),
		style.Gap(theme.SpaceHalf),
		style.Radius(theme.RadiusSM),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Hover(style.Background(style.Palette.Text.Alpha(0.08))),
	)
	btn.Children(func() {
		if g.kind == ChildSideChat {
			theme.StaticIconFor(btn, g.icon, theme.IconMD, style.Palette.TextMuted, style.Palette.Text)
		} else {
			theme.MutedGlyphFor(btn, g.icon, theme.IconMD)
		}
		if n > 1 {
			ui.Text(fmt.Sprint(n)).Style(
				theme.Text(theme.TextXS),
				style.FontFeatures("tnum"),
				style.TextColor(style.Palette.TextMuted),
				style.NoShrink(true),
			)
		}
	})
	if n == 1 {
		btn.OnClick(g.entries[0].open)
		return
	}
	btn.Menu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		icon := g.icon
		if g.kind == ChildSideChat {
			icon = "message-square"
		}
		for _, e := range g.entries {
			kit.MenuItem(m, e.label, icon, e.open)
		}
	})
}
