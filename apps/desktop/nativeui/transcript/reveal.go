package transcript

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type revealState struct {
	reveal      reveal
	bottomInset func() float32
}

type reveal struct {
	pane    *SessionPane
	trigger ui.Element
	panel   ui.Element
	until   time.Time
}

func (s *State) revealPanel(trigger, panel ui.Element) {
	s.reveal = reveal{pane: s.activePane, trigger: trigger, panel: panel, until: ui.Current().Now().Add(2 * theme.MotionBase)}
}

func (s *State) keepRevealed(p *SessionPane) {
	r := s.reveal
	if r.pane == nil {
		return
	}
	if r.pane != p || !r.panel.Valid() || !r.trigger.Valid() || ui.Current().Now().After(r.until) {
		s.reveal = reveal{}
		return
	}
	view, head, body := p.listEl.Bounds(), r.trigger.Bounds(), r.panel.Bounds()
	below := body.Y + body.H - (view.Y + view.H - s.bottomInset() - theme.Space2)
	above := head.Y - (view.Y + theme.Space4)
	if dy := min(below, above); dy > 0.5 {
		p.listEl.ScrollBy(dy)
	}
}

func (s *State) RevealGenui(callID string) bool {
	return s.revealRow("genui:"+callID, style.Start)
}

func (s *State) ScrollToRowID(entryID string) bool {
	return s.revealRow(entryID, style.Center)
}

func (s *State) revealRow(entryID string, align style.Alignment) bool {
	p := s.activePane
	if p.listEl == nil || entryID == "" {
		return false
	}
	prefix := entryID + ":"
	for i, sl := range p.slots {
		if sl.ID == entryID || strings.HasPrefix(sl.ID, prefix) {
			s.glideTo(i, align)
			s.flashRow(p, sl.ID)
			return true
		}
	}
	return false
}
