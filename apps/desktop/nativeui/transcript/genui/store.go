package genui

import "slices"

const storeLimit = 128

type Store struct {
	limit int
	cards map[string]map[string]any
	order []string
}

func NewStore(limit int) *Store {
	return &Store{limit: limit, cards: make(map[string]map[string]any)}
}

func (s *Store) card(callID string) map[string]any {
	if values, ok := s.cards[callID]; ok {
		if s.order[len(s.order)-1] != callID {
			s.order = append(slices.DeleteFunc(s.order, func(id string) bool { return id == callID }), callID)
		}
		return values
	}
	values := make(map[string]any)
	s.cards[callID] = values
	s.order = append(s.order, callID)
	for len(s.order) > s.limit {
		delete(s.cards, s.order[0])
		s.order = s.order[1:]
	}
	return values
}

func Local[T any](c Context, name string, create func() T) T {
	values := c.Locals.card(c.CallID)
	key := c.Element.ID + "\x00" + name
	if v, ok := values[key].(T); ok {
		return v
	}
	v := create()
	values[key] = v
	return v
}
