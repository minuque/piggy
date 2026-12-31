package boardedit

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

type Fit func(text string, family int, size, lineHeight, room float64) (wrapped string, width, height float64)

type Doc struct {
	items []*Element
	index map[string]int
	fit   Fit
}

func Parse(raw json.RawMessage, fit Fit) (*Doc, error) {
	var list []Fields
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, fmt.Errorf("invalid board elements: %w", err)
		}
	}
	d := &Doc{fit: fit}
	seen := map[string]bool{}
	for _, fields := range list {
		el := newElement(fields)
		if gone, _ := fields["isDeleted"].(bool); gone || el.ID == "" || el.Kind == "" || seen[el.ID] {
			continue
		}
		seen[el.ID] = true
		d.items = append(d.items, el)
	}
	d.reindex()
	return d, nil
}

func (d *Doc) reindex() {
	d.index = make(map[string]int, len(d.items))
	for i, el := range d.items {
		d.index[el.ID] = i
	}
}

func (d *Doc) Len() int             { return len(d.items) }
func (d *Doc) Elements() []*Element { return d.items }
func (d *Doc) Has(id string) bool   { _, ok := d.index[id]; return ok }
func (d *Doc) MarshalJSON() ([]byte, error) {
	ordered := true
	last := ""
	for _, el := range d.items {
		key := el.Str("index")
		if key <= last {
			ordered = false
			break
		}
		last = key
	}
	out := make([]json.RawMessage, len(d.items))
	for i, el := range d.items {
		if !ordered {
			el = el.with(Fields{"index": indexKey(i)})
		}
		out[i] = el.JSON()
	}
	return json.Marshal(out)
}

func (d *Doc) Get(id string) *Element {
	if i, ok := d.index[id]; ok {
		return d.items[i]
	}
	return nil
}

func (d *Doc) Label(el *Element) *Element {
	for _, entry := range el.bound() {
		if id, kind := boundID(entry); kind == Text {
			if label := d.Get(id); label != nil {
				return label
			}
		}
	}
	return nil
}

func (d *Doc) Root(id string) string {
	if el := d.Get(id); el != nil && el.container() != "" && d.Has(el.container()) {
		return el.container()
	}
	return id
}

func (d *Doc) Together(id string) []string {
	id = d.Root(id)
	el := d.Get(id)
	if el == nil {
		return nil
	}
	groups := el.groups()
	if len(groups) == 0 {
		return []string{id}
	}
	outer := groups[len(groups)-1]
	var ids []string
	for _, item := range d.items {
		if slices.Contains(item.groups(), outer) && d.Root(item.ID) == item.ID {
			ids = append(ids, item.ID)
		}
	}
	return ids
}

func (d *Doc) SpanOf(ids []string) (Box, bool) {
	var box Box
	found := false
	for _, id := range ids {
		el := d.Get(id)
		if el == nil {
			continue
		}
		span := el.Span()
		if angle := el.Angle(); angle != 0 {
			center := span.Center()
			span = spanOf([]Point{
				turn(Point{span.X, span.Y}, center, angle),
				turn(Point{span.X + span.Width, span.Y}, center, angle),
				turn(Point{span.X, span.Y + span.Height}, center, angle),
				turn(Point{span.X + span.Width, span.Y + span.Height}, center, angle),
			})
		}
		if !found {
			box, found = span, true
			continue
		}
		box = box.Union(span)
	}
	return box, found
}

func (d *Doc) Within(area Box) []string {
	var ids []string
	for _, el := range d.items {
		if d.Root(el.ID) != el.ID {
			continue
		}
		span, _ := d.SpanOf([]string{el.ID})
		if area.Contains(Point{span.X, span.Y}) && area.Contains(Point{span.X + span.Width, span.Y + span.Height}) {
			for _, id := range d.Together(el.ID) {
				if !slices.Contains(ids, id) {
					ids = append(ids, id)
				}
			}
		}
	}
	return ids
}

func (d *Doc) Roots() []string {
	var ids []string
	for _, el := range d.items {
		if d.Root(el.ID) == el.ID {
			ids = append(ids, el.ID)
		}
	}
	return ids
}

func (d *Doc) Changed(from *Doc) []string {
	var ids []string
	for _, el := range d.items {
		if old := from.Get(el.ID); old != el {
			ids = append(ids, el.ID)
		}
	}
	for _, old := range from.items {
		if !d.Has(old.ID) {
			ids = append(ids, old.ID)
		}
	}
	return ids
}

type Edit struct {
	*Doc
	touched map[string]bool
}

func (d *Doc) Edit(work func(*Edit)) *Doc {
	e := &Edit{Doc: &Doc{items: slices.Clone(d.items), index: maps.Clone(d.index), fit: d.fit}, touched: map[string]bool{}}
	work(e)
	changed := false
	for id := range e.touched {
		el, old := e.Get(id), d.Get(id)
		switch {
		case el == nil:
			changed = changed || old != nil
		case el.same(old):
			e.items[e.index[id]] = old
		default:
			changed = true
			if old != nil {
				e.items[e.index[id]] = el.bumped()
			}
		}
	}
	if !changed {
		return d
	}
	return e.Doc
}

func (e *Edit) set(id string, changes Fields) {
	if i, ok := e.index[id]; ok {
		e.items[i] = e.items[i].with(changes)
		e.touched[id] = true
	}
}

func (e *Edit) insert(el *Element, at int) {
	at = min(max(at, 0), len(e.items))
	e.items = slices.Insert(e.items, at, el)
	e.reindex()
	e.touched[el.ID] = true
}

func (e *Edit) append(el *Element) {
	e.index[el.ID] = len(e.items)
	e.items = append(e.items, el)
	e.touched[el.ID] = true
}

func (e *Edit) drop(gone map[string]bool) {
	e.items = slices.DeleteFunc(e.items, func(el *Element) bool { return gone[el.ID] })
	e.reindex()
	for id := range gone {
		e.touched[id] = true
	}
}
