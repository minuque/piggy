package sidebar

import (
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type rowDrop struct {
	pin       bool
	hasBefore bool
	before    string
	hasAfter  bool
	after     string
}

func isDraggableSession(r RowItem) bool {
	return r.Kind == "session" && r.Indent == 0 && !r.Draft
}

func isProjectHeader(r RowItem) bool {
	return r.Kind == "header" && r.Project
}

func isPinnedSection(r RowItem) bool {
	return (r.Kind == "session" && r.Pinned) || (r.Kind == "header" && !r.Project)
}

func pinnedSectionEnd(rows []RowItem) int {
	end := 0
	for i, r := range rows {
		if isPinnedSection(r) || (end == i && i > 0 && r.Indent > 0) {
			end = i + 1
		}
	}
	return end
}

func pinSlot(pinned []string, now int) rowDrop {
	d := rowDrop{pin: true}
	if now < len(pinned) {
		d.hasBefore = true
		d.before = pinned[now]
	} else if len(pinned) > 0 {
		d.hasAfter = true
		d.after = pinned[len(pinned)-1]
	}
	return d
}

func planSessionDrop(rows []RowItem, from, to int) (rowDrop, bool) {
	if from < 0 || from >= len(rows) || !isDraggableSession(rows[from]) {
		return rowDrop{}, false
	}
	self := rows[from]
	end := pinnedSectionEnd(rows)
	if to > end {
		return rowDrop{}, self.Pinned
	}
	var pinned []string
	now := 0
	for i, r := range rows {
		if i == from || r.Kind != "session" || !r.Pinned {
			continue
		}
		if i < to {
			now++
		}
		pinned = append(pinned, r.Session.ID)
	}
	return pinSlot(pinned, now), true
}

func planProjectDrop(rows []RowItem, from, to int) (rowDrop, bool) {
	if from < 0 || from >= len(rows) || !isProjectHeader(rows[from]) {
		return rowDrop{}, false
	}
	self := rows[from]
	var pinned []string
	was, now := 0, 0
	for i, r := range rows {
		if i == from || !isProjectHeader(r) {
			continue
		}
		if i < from {
			was++
		}
		if i < to {
			now++
		}
		if r.Pinned {
			pinned = append(pinned, r.Cwd)
		}
	}
	n := len(pinned)
	switch {
	case self.Pinned && now > n:
		return rowDrop{}, true
	case self.Pinned && now == was:
		return rowDrop{}, false
	case self.Pinned || (now <= n && now < was):
		return pinSlot(pinned, now), true
	}
	return rowDrop{}, false
}

func placeKey(list []string, id string, d rowDrop, same func(a, b string) bool) []string {
	out := slices.DeleteFunc(slices.Clone(list), func(v string) bool { return same(v, id) })
	if !d.pin {
		return out
	}
	at := 0
	if d.hasBefore {
		if i := slices.IndexFunc(out, func(v string) bool { return same(v, d.before) }); i >= 0 {
			at = i
		}
	} else if d.hasAfter {
		if i := slices.IndexFunc(out, func(v string) bool { return same(v, d.after) }); i >= 0 {
			at = i + 1
		}
	}
	return slices.Insert(out, at, id)
}

func sameProject(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	return session.CanonicalProjectKey(a) == session.CanonicalProjectKey(b)
}

func (s *State) dropRows(hub *session.Hub, act Actions, from []int, to int) {
	if len(from) != 1 {
		return
	}
	rows := s.Rows
	if d, ok := planSessionDrop(rows, from[0], to); ok {
		s.RestoreSelectionForDrag(hub, rows[from[0]].Session.ID)
		s.placePinned(hub, rows[from[0]].Session.ID, d)
		return
	}
	if act.SetPinnedProjects == nil {
		return
	}
	if d, ok := planProjectDrop(rows, from[0], to); ok {
		s.RestoreSelectionForDrag(hub, rows[from[0]].Session.ID)
		act.SetPinnedProjects(placeKey(hub.Prefs.PinnedProjects, rows[from[0]].Cwd, d, sameProject))
	}
}

func (s *State) placePinned(hub *session.Hub, id string, d rowDrop) {
	s.PinnedIDs = placeKey(s.PinnedIDs, id, d, func(a, b string) bool { return a == b })
	s.SavePersisted()
	s.Rebuild(hub)
}

func (s *State) noteRowDrag(key string, on bool) {
	if on {
		s.dragKey = key
		s.DragKey.Set(key)
		return
	}
	s.DragKey.Set("")
}

type rowSwitch struct {
	key  string
	from string
	at   time.Time
}

const switchDragWindow = time.Second

func (s *State) noteSwitch(key, from string) {
	s.switched = rowSwitch{key: key, from: from, at: time.Now()}
}

func (s *State) deferSwitchForDrag(key string) {
	sw := s.switched
	s.dragSwitch = rowSwitch{}
	if sw.key != key || sw.from == "" || sw.from == key || time.Since(sw.at) > switchDragWindow {
		return
	}
	s.dragSwitch = sw
}

func (s *State) RestoreSelectionForDrag(hub *session.Hub, key string) {
	sw := s.dragSwitch
	if sw.key != key {
		return
	}
	s.dragSwitch = rowSwitch{}
	if sw.from == "" || sw.from == key || hub.ActiveSessionID != key {
		return
	}
	hub.SelectSession(sw.from)
	s.SyncSelection(hub)
}

func (s *State) SessionDragged() bool {
	key := s.DragKey.Get()
	if key == "" {
		return false
	}
	rows := s.RowsSig.Peek()
	i := slices.IndexFunc(rows, func(r RowItem) bool { return r.Key() == key })
	return i >= 0 && isDraggableSession(rows[i])
}

func (s *State) draggedSession() (RowItem, bool) {
	for _, r := range s.Rows {
		if r.Key() == s.dragKey && isDraggableSession(r) {
			return r, true
		}
	}
	return RowItem{}, false
}

func (s *State) dropOnPinSlot(hub *session.Hub) {
	r, ok := s.draggedSession()
	if !ok || r.Pinned {
		return
	}
	s.RestoreSelectionForDrag(hub, r.Session.ID)
	s.placePinned(hub, r.Session.ID, rowDrop{pin: true})
}

func (s *State) dropOnArchiveSlot(hub *session.Hub) {
	r, ok := s.draggedSession()
	if !ok {
		return
	}
	s.RestoreSelectionForDrag(hub, r.Session.ID)
	hub.ToggleArchiveSession(r.Session.ID)
}

func (s *State) needsPinSlot() bool {
	key := s.DragKey.Get()
	if key == "" {
		return false
	}
	rows := s.RowsSig.Get()
	if pinnedSectionEnd(rows) > 0 {
		return false
	}
	i := slices.IndexFunc(rows, func(r RowItem) bool { return r.Key() == key })
	return i >= 0 && isDraggableSession(rows[i])
}
