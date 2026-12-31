package boardedit

import "slices"

const undoDepth = 200

type change struct {
	id            string
	before, after *Element
	at            int
}

type Sheet struct {
	Doc        *Doc
	base       map[string]revision
	undo, redo [][]change
}

func NewSheet(doc *Doc) *Sheet { return &Sheet{Doc: doc, base: Revisions(doc)} }

func Revisions(d *Doc) map[string]revision {
	out := make(map[string]revision, len(d.items))
	for _, el := range d.items {
		out[el.ID] = el.revision()
	}
	return out
}

func diff(from, to *Doc) []change {
	var out []change
	for i, el := range to.items {
		if old := from.Get(el.ID); old != el {
			out = append(out, change{id: el.ID, before: old, after: el, at: i})
		}
	}
	for i, old := range from.items {
		if !to.Has(old.ID) {
			out = append(out, change{id: old.ID, before: old, at: i})
		}
	}
	return out
}

func (s *Sheet) Commit(next *Doc) bool {
	changes := diff(s.Doc, next)
	if len(changes) == 0 {
		return false
	}
	s.undo = append(s.undo, changes)
	if len(s.undo) > undoDepth {
		s.undo = s.undo[1:]
	}
	s.redo = nil
	s.Doc = next
	return true
}

func (s *Sheet) CanUndo() bool { return len(s.undo) > 0 }
func (s *Sheet) CanRedo() bool { return len(s.redo) > 0 }
func (s *Sheet) Undo() bool    { return s.step(&s.undo, &s.redo) }
func (s *Sheet) Redo() bool    { return s.step(&s.redo, &s.undo) }

func (s *Sheet) step(from, to *[][]change) bool {
	for len(*from) > 0 {
		last := len(*from) - 1
		changes := (*from)[last]
		*from = (*from)[:last]
		next := s.Doc.Edit(func(e *Edit) { e.revert(changes) })
		if done := diff(s.Doc, next); len(done) > 0 {
			*to = append(*to, done)
			s.Doc = next
			return true
		}
	}
	return false
}

func (e *Edit) revert(changes []change) {
	gone := map[string]bool{}
	var back []change
	for _, c := range changes {
		now := e.Get(c.id)
		if !sameOrAbsent(now, c.after) {
			continue
		}
		switch {
		case c.before == nil:
			gone[c.id] = true
		case now == nil:
			back = append(back, c)
		default:
			restored := c.before.with(Fields{"version": now.num("version")})
			e.items[e.index[c.id]] = restored
			e.touched[c.id] = true
		}
	}
	if len(gone) > 0 {
		e.drop(gone)
	}
	slices.SortFunc(back, func(a, b change) int { return a.at - b.at })
	for _, c := range back {
		e.insert(c.before.bumped(), c.at)
	}
}

func sameOrAbsent(a, b *Element) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.same(b)
}

func (s *Sheet) Dirty() bool {
	if len(s.base) != len(s.Doc.items) {
		return true
	}
	for _, el := range s.Doc.items {
		if was, ok := s.base[el.ID]; !ok || was != el.revision() {
			return true
		}
	}
	return false
}

func (s *Sheet) Saved(sent map[string]revision) { s.base = sent }

func (s *Sheet) Merge(remote *Doc) {
	merged := &Doc{fit: s.Doc.fit}
	for _, their := range remote.items {
		from, known := s.base[their.ID]
		mine := s.Doc.Get(their.ID)
		untouched := known && from == their.revision()
		switch {
		case mine == nil:
			if !untouched {
				merged.items = append(merged.items, their)
			}
		case untouched || mine.revision() == their.revision():
			merged.items = append(merged.items, mine)
		case known && from == mine.revision():
			merged.items = append(merged.items, their)
		case mine.num("version") >= their.num("version"):
			merged.items = append(merged.items, mine)
		default:
			merged.items = append(merged.items, their)
		}
	}
	for _, mine := range s.Doc.items {
		from, known := s.base[mine.ID]
		if !remote.Has(mine.ID) && !(known && from == mine.revision()) {
			merged.items = append(merged.items, mine)
		}
	}
	merged.reindex()
	s.Doc = merged.Edit((*Edit).repair)
	s.base = Revisions(remote)
}

func (e *Edit) repair() {
	for _, el := range slices.Clone(e.items) {
		for _, end := range []string{"startBinding", "endBinding"} {
			if id := el.binding(end); id != "" && !e.Has(id) {
				e.set(el.ID, Fields{end: nil})
			}
		}
		if id := el.frame(); id != "" && !e.Has(id) {
			e.set(el.ID, Fields{"frameId": nil})
		}
		if id := el.container(); id != "" && !e.Has(id) {
			e.set(el.ID, Fields{"containerId": nil})
		}
		bound := el.bound()
		if kept := slices.DeleteFunc(slices.Clone(bound), func(entry any) bool { id, _ := boundID(entry); return !e.Has(id) }); len(kept) != len(bound) {
			e.set(el.ID, Fields{"boundElements": kept})
		}
	}
}
