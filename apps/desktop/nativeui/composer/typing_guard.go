package composer

import "time"

const TypingGuardIdleWindow = 1500 * time.Millisecond

type TypingGuardEventKind int

const (
	TypingGuardRequests TypingGuardEventKind = iota
	TypingGuardType
	TypingGuardFocus
	TypingGuardBlur
	TypingGuardSend
	TypingGuardIdle
)

type TypingGuardEvent struct {
	Kind       TypingGuardEventKind
	RequestIDs []string
	Now        time.Time
}

type TypingGuard struct {
	seen      map[string]struct{}
	held      map[string]struct{}
	focused   bool
	lastTyped time.Time
}

func NewTypingGuard() TypingGuard {
	return TypingGuard{seen: map[string]struct{}{}, held: map[string]struct{}{}}
}

func UpdateTypingGuard(state TypingGuard, event TypingGuardEvent) TypingGuard {
	switch event.Kind {
	case TypingGuardRequests:
		if state.settled(event.RequestIDs) {
			return state
		}
		seen := make(map[string]struct{}, len(state.seen)+len(event.RequestIDs))
		for id := range state.seen {
			seen[id] = struct{}{}
		}
		live := make(map[string]struct{}, len(event.RequestIDs))
		for _, id := range event.RequestIDs {
			live[id] = struct{}{}
		}
		held := make(map[string]struct{}, len(state.held))
		for id := range state.held {
			if _, ok := live[id]; ok {
				held[id] = struct{}{}
			}
		}
		for _, id := range event.RequestIDs {
			if _, ok := seen[id]; !ok && state.focused && !state.lastTyped.IsZero() && event.Now.Sub(state.lastTyped) < TypingGuardIdleWindow {
				held[id] = struct{}{}
			}
			seen[id] = struct{}{}
		}
		return TypingGuard{seen: seen, held: held, focused: state.focused, lastTyped: state.lastTyped}
	case TypingGuardType:
		return TypingGuard{seen: state.seen, held: state.held, focused: state.focused, lastTyped: event.Now}
	case TypingGuardFocus:
		return TypingGuard{seen: state.seen, held: state.held, focused: true, lastTyped: state.lastTyped}
	case TypingGuardBlur, TypingGuardSend, TypingGuardIdle:
		return TypingGuard{
			seen:      state.seen,
			held:      map[string]struct{}{},
			focused:   state.focused && event.Kind != TypingGuardBlur,
			lastTyped: time.Time{},
		}
	}
	return state
}

func (g TypingGuard) settled(requestIDs []string) bool {
	held := 0
	for _, id := range requestIDs {
		if _, ok := g.seen[id]; !ok {
			return false
		}
		if g.IsHeld(id) {
			held++
		}
	}
	return held == len(g.held)
}

func (g TypingGuard) IsHeld(id string) bool {
	_, ok := g.held[id]
	return ok
}

func (g TypingGuard) HasHeld() bool {
	return len(g.held) > 0
}

func (g TypingGuard) Deadline() (time.Time, bool) {
	if len(g.held) == 0 || g.lastTyped.IsZero() {
		return time.Time{}, false
	}
	return g.lastTyped.Add(TypingGuardIdleWindow), true
}

func sameHeld(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for id := range a {
		if _, ok := b[id]; !ok {
			return false
		}
	}
	return true
}
