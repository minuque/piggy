package sidebar

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type rowDrop struct {
	pin    bool
	before string
	after  string
}

const (
	zoneTop uint8 = 1 << iota
	zoneBottom
	zoneIn
)

func isDraggableSession(r RowItem) bool {
	return r.Kind == "session" && r.Indent == 0 && !r.Draft
}

func isProjectHeader(r RowItem) bool {
	return r.Kind == "header" && r.Project && r.Cwd != ""
}

func isPinnedSection(r RowItem) bool {
	return (r.Kind == "session" && r.Pinned) || (r.Kind == "header" && !r.Project)
}

func pinnedSectionEnd(rows []RowItem) int {
	end := 0
	for i, r := range rows {
		if isPinnedSection(r) {
			end = i + 1
		}
	}
	return end
}

func pinSlot(pinned []string, now int) rowDrop {
	d := rowDrop{pin: true}
	if now < len(pinned) {
		d.before = pinned[now]
	} else if len(pinned) > 0 {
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
	if d, ok := planSessionDrop(rows, from[0], to); ok {
		s.placePinned(hub, rows[from[0]].Session.ID, d)
		return
	}
	if act.SetPinnedProjects == nil {
		return
	}
	if d, ok := planProjectDrop(rows, from[0], to); ok {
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

func (s *State) undoSwitchForDrag(hub *session.Hub, key string) {
	sw := s.switched
	s.switched = rowSwitch{}
	if sw.key != key || sw.from == "" || sw.from == key || time.Since(sw.at) > switchDragWindow || hub.ActiveSessionID != key {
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

func (s *State) dropOnPinSlot(hub *session.Hub) {
	for _, r := range s.Rows {
		if r.Key() == s.dragKey && isDraggableSession(r) && !r.Pinned {
			s.placePinned(hub, r.Session.ID, rowDrop{pin: true})
			return
		}
	}
}

func dragZones(rows []RowItem, dragKey string) map[string]uint8 {
	from := slices.IndexFunc(rows, func(r RowItem) bool { return r.Key() == dragKey })
	if from < 0 || !isDraggableSession(rows[from]) {
		return nil
	}
	zones := make(map[string]uint8)
	mark := func(a, b int) {
		for i := a; i < b; i++ {
			z := zoneIn
			if i == a {
				z |= zoneTop
			}
			if i == b-1 {
				z |= zoneBottom
			}
			zones[rows[i].Key()] = z
		}
	}
	end := pinnedSectionEnd(rows)
	mark(0, end)
	if !rows[from].Pinned {
		return zones
	}
	start := end
	stop := len(rows)
	if name := session.ProjectName(rows[from].Session.Cwd); slices.ContainsFunc(rows[end:], isProjectHeader) {
		start = slices.IndexFunc(rows, func(r RowItem) bool { return isProjectHeader(r) && r.Label == name })
		if start < 0 {
			return zones
		}
		stop = start + 1
		for stop < len(rows) && rows[stop].Kind != "header" {
			stop++
		}
	}
	mark(start, stop)
	return zones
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

func drawDropZone(p *ui.Painter, r ui.Rect, z uint8) {
	if z == 0 {
		return
	}
	const pad, far = 4, 100000
	top, bot := r.Y-listRowGap/2, r.Y+r.H+listRowGap/2
	frameTop, frameBot := r.Y-far, r.Y+r.H+far
	if z&zoneTop != 0 {
		top, frameTop = r.Y, r.Y+0.5
	}
	if z&zoneBottom != 0 {
		bot, frameBot = r.Y+r.H, r.Y+r.H-0.5
	}
	band := ui.Rect{X: r.X - pad - 1, Y: top, W: r.W + 2*pad + 2, H: bot - top}
	frame := ui.Rect{X: r.X - pad, Y: frameTop, W: r.W + 2*pad, H: frameBot - frameTop}
	p.Clip(band, 0, func() {
		p.StrokeDashed(frame, style.Palette.Accent.Alpha(0.7), 9, 1.5)
	})
}
