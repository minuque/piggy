package boarddraw

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"

	"github.com/egoist/mygo/ui"
)

type Piece struct {
	Stamp uint64
	JSON  json.RawMessage
}

type Content struct {
	Pieces   []Piece
	AppState json.RawMessage
	Files    json.RawMessage
}

type kin struct{ container, label, frame uint64 }

type part struct {
	stamp    uint64
	pristine element
	el       *element
	kin      kin
	items    []item
	refused  error
}

func Open(src Source, fonts *Fonts) (*Board, error) {
	var raw []json.RawMessage
	if err := json.Unmarshal(src.Elements, &raw); err != nil {
		return nil, fmt.Errorf("invalid board elements: %w", err)
	}
	pieces := make([]Piece, len(raw))
	for i, data := range raw {
		pieces[i] = Piece{Stamp: uint64(i + 1), JSON: data}
	}
	b, refused, err := compose(Content{pieces, src.AppState, src.Files}, fonts, nil)
	if err != nil {
		return nil, err
	}
	if len(b.items) == 0 {
		return nil, cmp.Or(refused, ErrEmpty)
	}
	return b, nil
}

func Compose(content Content, fonts *Fonts, last *Board) (*Board, error) {
	b, _, err := compose(content, fonts, last)
	return b, err
}

func compose(content Content, fonts *Fonts, last *Board) (*Board, error, error) {
	if len(content.Pieces) > maxElements {
		return nil, nil, fmt.Errorf("%w: %d elements, at most %d", ErrTooComplex, len(content.Pieces), maxElements)
	}
	b := &Board{scene: parseSettings(content, last), images: map[string]*picture{}}
	if last != nil && last.scene.viewBackground == b.scene.viewBackground {
		b.images = maps.Clone(last.images)
	} else {
		last = nil
	}
	b.budget = newWorkBudget()
	b.byID = make(map[string]*element, len(content.Pieces))
	b.parts = make(map[uint64]*part, len(content.Pieces))
	b.named = make(map[string]*part, len(content.Pieces))
	order, refused := b.parse(content.Pieces, last)
	ui.RenderDraw(1, 1, 1, func(p *ui.Painter, _ ui.Rect) {
		b.setter = typesetter{fonts: fonts, shape: p.ShapeText}
		b.assemble(order, last)
	})
	if err := b.budget.err(); err != nil {
		return nil, nil, err
	}
	b.setter.shape = nil
	return b, refused, nil
}

func (b *Board) parse(pieces []Piece, last *Board) ([]*part, error) {
	var refused error
	order := make([]*part, 0, len(pieces))
	for i, piece := range pieces {
		if last != nil {
			if known := last.parts[piece.Stamp]; known != nil {
				order = append(order, &part{stamp: piece.Stamp, pristine: known.pristine})
				continue
			}
		}
		el, err := parseElement(piece.JSON)
		if err != nil {
			refused = cmp.Or(refused, fmt.Errorf("element %d: %w", i+1, err))
			continue
		}
		if el != nil {
			order = append(order, &part{stamp: piece.Stamp, pristine: *el})
		}
	}
	for _, it := range order {
		el := it.pristine
		it.el = &el
		b.parts[it.stamp] = it
		if _, taken := b.named[el.id]; !taken {
			b.named[el.id] = it
			b.byID[el.id] = it.el
		}
	}
	return order, refused
}

func (b *Board) stampOf(id string) uint64 {
	if it := b.named[id]; id != "" && it != nil {
		return it.stamp
	}
	return 0
}

func (b *Board) assemble(order []*part, last *Board) {
	for _, it := range order {
		if it.el.kind != elementTypeText {
			continue
		}
		if container := b.container(it.el); container != nil && container.boundText == "" {
			container.boundText = it.el.id
		}
	}
	for _, it := range order {
		it.kin = kin{b.stampOf(it.el.containerID), b.stampOf(it.el.boundText), b.stampOf(it.el.frameID)}
		if last == nil {
			continue
		}
		if known := last.parts[it.stamp]; known != nil && known.kin == it.kin && known.el.boundText == it.el.boundText {
			it.el, it.items = known.el, known.items
			if b.named[it.el.id] == it {
				b.byID[it.el.id] = it.el
			}
		}
	}
	for _, it := range order {
		if it.items == nil && it.el.kind == elementTypeText {
			b.setter.refresh(it.el, b.container(it.el))
		}
	}
	for _, it := range order {
		if it.items == nil {
			it.items = b.build(it.el, b.twin(it, last))
		}
	}
	var embeds []item
	for _, it := range order {
		switch {
		case it.el.kind == elementTypeText && b.container(it.el) != nil:
		case it.el.kind == elementTypeEmbeddable || it.el.kind == elementTypeIframe:
			embeds = append(embeds, it.items...)
		default:
			b.items = append(b.items, it.items...)
			if text := b.boundTextElement(it.el); text != nil {
				b.items = append(b.items, b.named[text.id].items...)
			}
		}
	}
	b.items = append(b.items, embeds...)
	b.bounds = boundsOf(b.items)
}

func (b *Board) twin(it *part, last *Board) *item {
	if last == nil {
		return nil
	}
	known := last.named[it.el.id]
	if known == nil || len(known.items) == 0 || it.el.kind == elementTypeText {
		return nil
	}
	a, c := *known.el, *it.el
	a.x, a.y, c.x, c.y = 0, 0, 0, 0
	a.boundText, c.boundText, a.frameID, c.frameID = "", "", "", ""
	if !reflect.DeepEqual(a, c) {
		return nil
	}
	for i := range known.items {
		if known.items[i].el == known.el {
			return &known.items[i]
		}
	}
	return nil
}

func (b *Board) build(el *element, twin *item) []item {
	own := b.item(el, twin)
	switch {
	case isFrame(el) && b.scene.frameEnabled && b.scene.frameName:
		label := b.item(b.frameLabel(el), nil)
		label.owner = el
		return []item{label, own}
	case el.kind == elementTypeEmbeddable || el.kind == elementTypeIframe:
		label := b.item(b.embedLabel(el), nil)
		label.owner = el
		return []item{own, label}
	}
	return []item{own}
}

func (b *Board) Part(keep func(id string) bool, clear bool) *Board {
	part := *b
	part.items, part.clear = nil, clear
	for _, it := range b.items {
		id := it.el.id
		if id == "" && it.owner != nil {
			id = it.owner.id
		}
		if keep(id) {
			part.items = append(part.items, it)
		}
	}
	part.bounds = Box{}
	for i, it := range part.items {
		if i == 0 {
			part.bounds = it.box
			continue
		}
		part.bounds = part.bounds.union(it.box)
	}
	return &part
}

func (b *Board) Changes(from *Board) []Box {
	old := make(map[*element]bool, len(from.items))
	for i := range from.items {
		old[from.items[i].el] = true
	}
	var out []Box
	for i := range b.items {
		if el := b.items[i].el; old[el] {
			delete(old, el)
		} else {
			out = append(out, b.items[i].reach())
		}
	}
	for i := range from.items {
		if old[from.items[i].el] {
			out = append(out, from.items[i].reach())
		}
	}
	return out
}

func (it *item) reach() Box { return it.box.grown(paintReach + it.el.strokeWidth*4) }
