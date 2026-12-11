package sidebar

import (
	"slices"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type rowDrop struct {
	pin    bool
	before string
	after  string
}

func isDraggableSession(r RowItem) bool {
	return r.Kind == "session" && r.Indent == 0 && !r.Draft
}

func isProjectHeader(r RowItem) bool {
	return r.Kind == "header" && r.Project && r.Cwd != ""
}

func planRowDrop(rows []RowItem, from, to int, member func(RowItem) bool, key func(RowItem) string) (rowDrop, bool) {
	if from < 0 || from >= len(rows) || !member(rows[from]) {
		return rowDrop{}, false
	}
	self := rows[from]
	var pinned []string
	was, now := 0, 0
	for i, r := range rows {
		if i == from || !member(r) {
			continue
		}
		if i < from {
			was++
		}
		if i < to {
			now++
		}
		if r.Pinned {
			pinned = append(pinned, key(r))
		}
	}
	n := len(pinned)
	switch {
	case self.Pinned && now > n:
		return rowDrop{}, true
	case self.Pinned && now == was:
		return rowDrop{}, false
	case self.Pinned || (now <= n && now < was):
		d := rowDrop{pin: true}
		if now < n {
			d.before = pinned[now]
		} else if n > 0 {
			d.after = pinned[n-1]
		}
		return d, true
	}
	return rowDrop{}, false
}

func placeKey(list []string, id string, d rowDrop, same func(a, b string) bool) []string {
	out := slices.DeleteFunc(slices.Clone(list), func(v string) bool { return same(v, id) })
	if !d.pin {
		return out
	}
	at := 0
	if d.before != "" {
		if i := slices.IndexFunc(out, func(v string) bool { return same(v, d.before) }); i >= 0 {
			at = i
		}
	} else if d.after != "" {
		if i := slices.IndexFunc(out, func(v string) bool { return same(v, d.after) }); i >= 0 {
			at = i + 1
		}
	}
	return slices.Insert(out, at, id)
}

func sameProject(a, b string) bool {
	return session.CanonicalProjectKey(a) == session.CanonicalProjectKey(b)
}

func (s *State) dropRows(hub *session.Hub, act Actions, from []int, to int) {
	if len(from) != 1 {
		return
	}
	rows := s.Rows
	if d, ok := planRowDrop(rows, from[0], to, isDraggableSession, func(r RowItem) string { return r.Session.ID }); ok {
		s.PinnedIDs = placeKey(s.PinnedIDs, rows[from[0]].Session.ID, d, func(a, b string) bool { return a == b })
		s.SavePersisted()
		s.Rebuild(hub)
		return
	}
	if act.SetPinnedProjects == nil {
		return
	}
	if d, ok := planRowDrop(rows, from[0], to, isProjectHeader, func(r RowItem) string { return r.Cwd }); ok {
		act.SetPinnedProjects(placeKey(hub.Prefs.PinnedProjects, rows[from[0]].Cwd, d, sameProject))
	}
}
