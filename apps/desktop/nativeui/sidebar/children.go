package sidebar

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ChildTerminal = "term"
	ChildBrowser  = "tab"
	ChildSubagent = "subagent"
)

type Child struct {
	Kind  string
	ID    string
	Label string
}

func (s *State) childRows(hub *session.Hub, parentID string) []RowItem {
	var out []RowItem
	if s.ChildrenOf != nil {
		for _, c := range s.ChildrenOf(parentID) {
			out = append(out, RowItem{Kind: "child", ChildKind: c.Kind, ChildID: c.ID, ParentID: parentID, Title: c.Label, Indent: 1})
		}
	}
	for _, sub := range hub.SubagentsOf(parentID) {
		out = append(out, RowItem{Kind: "child", ChildKind: ChildSubagent, ChildID: sub.ID, ParentID: parentID, Session: sub, Title: hub.SessionTitle(sub), Indent: 1})
	}
	return out
}

func drawTreeBranch(p *ui.Painter, r ui.Rect, hasNext bool) {
	col := style.Palette.TextMuted.Alpha(0.4)
	x := r.X + 14.5
	midY := r.Y + r.H/2
	rad := float32(5)
	var curve ui.Path
	curve.Cap(ui.RoundCap).Join(ui.RoundJoin)
	curve.MoveTo(x, r.Y-3)
	curve.LineTo(x, midY-rad)
	curve.QuadTo(x, midY, x+rad, midY)
	curve.LineTo(x+8.5, midY)
	p.StrokePath(&curve, 1, col)
	if hasNext {
		var cont ui.Path
		cont.Cap(ui.RoundCap)
		cont.MoveTo(x, midY-rad)
		cont.LineTo(x, r.Y+r.H)
		p.StrokePath(&cont, 1, col)
	}
}

func childIcon(kind string) string {
	switch kind {
	case ChildTerminal:
		return "terminal"
	case ChildBrowser:
		return "globe"
	default:
		return "bot"
	}
}

func viewChildRow(ts *theme.ThemeState, st *State, item RowItem) {
	hovered := ui.NewSignal(false)
	isActive := func() bool { return item.ChildKind == ChildSubagent && st.ActiveSel.Is(item.Session.ID) }
	row := ui.Row().Style(
		style.Width(style.Fill),
		style.Height(rowHeight),
		style.Padding(0, 6, 0, 28),
		style.Gap(7),
		style.Radius(8),
		style.Align(style.Center),
		style.Hover(style.Background(theme.HoverBg)),
	).OnHover(hovered.Set)
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTreeBranch(p, r, item.HasNextSibling)
	})
	row.Children(func() {
		theme.StaticIconFor(row, childIcon(item.ChildKind), 13, style.Palette.TextMuted, style.Palette.Text)
		clippedText(item.Title,
			style.FontSize(func() float32 { return bodyFontSize(ts) }),
			style.FontWeight(style.Regular),
			style.TextColor(func() style.Color {
				if isActive() || hovered.Get() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}),
		)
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
	fork := badgeGroup{kind: "fork", icon: "git-fork", label: locales.SidebarForks()}
	for _, m := range hub.AllSessions() {
		if m.ParentSessionID == id {
			fid := m.ID
			fork.entries = append(fork.entries, badgeEntry{label: hub.SessionTitle(m), open: func() { hub.SelectSession(fid) }})
		}
	}
	var out []badgeGroup
	for _, g := range []badgeGroup{term, tab, sub, fork} {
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
		style.Padding(0, 4),
		style.Gap(2),
		style.Radius(6),
		style.Align(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Hover(style.Background(style.Palette.Text.Alpha(0.08))),
	)
	btn.Children(func() {
		theme.MutedGlyphFor(btn, g.icon, 13)
		if n > 1 {
			ui.Text(fmt.Sprint(n)).Style(
				style.FontSize(11.5),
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
		theme.StyleMenu(m)
		for _, e := range g.entries {
			m.Item(e.label).Icon(theme.MenuIcon(g.icon)).OnClick(e.open)
		}
	})
}
