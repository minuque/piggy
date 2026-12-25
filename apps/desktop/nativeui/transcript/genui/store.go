package genui

import "slices"

const storeLimit = 128

type cardLocals struct {
	values map[string]any
	held   bool
}

type Store struct {
	limit int
	cards map[string]*cardLocals
	order []string
}

func NewStore(limit int) *Store {
	return &Store{limit: limit, cards: make(map[string]*cardLocals)}
}

func (s *Store) Hold(callID string, held bool) {
	s.card(callID).held = held
	s.trim()
}

func (s *Store) card(callID string) *cardLocals {
	if card, ok := s.cards[callID]; ok {
		if s.order[len(s.order)-1] != callID {
			s.order = append(slices.DeleteFunc(s.order, func(id string) bool { return id == callID }), callID)
		}
		return card
	}
	card := &cardLocals{values: make(map[string]any)}
	s.cards[callID] = card
	s.order = append(s.order, callID)
	s.trim()
	return card
}

func (s *Store) trim() {
	loose := 0
	for _, card := range s.cards {
		if !card.held {
			loose++
		}
	}
	for i := 0; loose > s.limit; {
		id := s.order[i]
		if s.cards[id].held {
			i++
			continue
		}
		delete(s.cards, id)
		s.order = slices.Delete(s.order, i, i+1)
		loose--
	}
}

func Local[T any](c Context, name string, create func() T) T {
	values := c.Locals.card(c.CallID).values
	key := c.Element.ID + "\x00" + name
	if v, ok := values[key].(T); ok {
		return v
	}
	v := create()
	values[key] = v
	return v
}
