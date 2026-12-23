package dailynotes

import (
	"context"
	"slices"
	"time"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	focusDelay  = 400 * time.Millisecond
	focusRepeat = 4 * time.Second
	focusActive = 30 * time.Second
	focusSpan   = 40
)

type focusCall struct {
	date       string
	paragraphs []string
}

type focusReport struct {
	on     bool
	date   string
	active time.Time
	timer  *time.Timer
	busy   bool
	next   *focusCall
}

func (s *State) focused(n *note, on bool) {
	if on {
		s.focus.on = true
		s.reportFocus(n)
		return
	}
	s.compose(n, false)
	s.clearFocus()
}

func (s *State) reportFocus(n *note) {
	if !s.focus.on {
		return
	}
	s.focus.active = time.Now()
	s.armFocus(n, focusDelay)
}

func (s *State) armFocus(n *note, delay time.Duration) {
	if s.focus.timer != nil {
		s.focus.timer.Stop()
	}
	s.focus.timer = time.AfterFunc(delay, func() {
		s.Actions.RunUI(func() {
			if !s.focus.on || s.current.Peek() != n || time.Since(s.focus.active) > focusActive {
				return
			}
			s.focus.date = n.date
			s.sendFocus(focusCall{n.date, editing(n.base, n.doc)})
			s.armFocus(n, focusRepeat)
		})
	})
}

func (s *State) clearFocus() {
	s.focus.on = false
	if s.focus.timer != nil {
		s.focus.timer.Stop()
	}
	if s.focus.date != "" {
		s.sendFocus(focusCall{date: s.focus.date})
		s.focus.date = ""
	}
}

func (s *State) sendFocus(call focusCall) {
	client := s.hub.Client
	if client == nil {
		return
	}
	if s.focus.busy {
		s.focus.next = &call
		return
	}
	s.focus.busy = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = gateway.DailySetFocus(ctx, client, call.date, call.paragraphs)
		s.Actions.RunUI(func() {
			s.focus.busy = false
			if next := s.focus.next; next != nil {
				s.focus.next = nil
				s.sendFocus(*next)
			}
		})
	}()
}

func editing(base richtext.Text, doc *richtext.Document) []string {
	anchor, caret := doc.Selection()
	text := doc.Text()
	first, last := paragraphAt(text, min(anchor, caret)), paragraphAt(text, max(anchor, caret))
	last = min(last, first+focusSpan)
	ours, saved := paragraphs(text), paragraphs(base)
	var out []string
	add := func(p richtext.Paragraph) {
		if md := richtext.TextOf(p).Markdown(); !isBlank(p) && !slices.Contains(out, md) {
			out = append(out, md)
		}
	}
	for _, p := range ours[first : last+1] {
		add(p)
	}
	for _, h := range diff(keysOf(saved), keysOf(ours)) {
		if h.b0 <= last && h.b1 > first {
			for _, p := range saved[h.a0:min(h.a1, h.a0+focusSpan)] {
				add(p)
			}
		}
	}
	return out
}
