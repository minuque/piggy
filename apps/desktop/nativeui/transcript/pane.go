package transcript

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const maxKeepAlivePanes = 5

var (
	paneColdFade   = ui.Animation{Duration: theme.MotionFast, Ease: kit.ChatEase}
	paneSwitchFade = ui.Animation{Duration: theme.MotionFast, Ease: kit.ChatEase}
)

type SessionPane struct {
	Key            string
	ID             string
	RowsSig        *ui.Signal[[]*RowSlot]
	listEl         *ui.ListElement[*RowSlot, string]
	atEnd          *ui.Signal[bool]
	visible        *ui.Signal[[2]int]
	glide          *pendingGlide
	loadOlderTimer *time.Timer
	loadOlderDone  bool
	keepRowID      string
	flashID        *ui.Signal[string]
	flash          *ui.Animated
	opacity        *ui.Animated
	fadeGen        *ui.Signal[uint64]
	fadeFrom       float32
	fadeAnim       ui.Animation
	slotsByID      map[string]*RowSlot
	slots          []*RowSlot
	lead           int
	leadRole       string
	timeline       session.Timeline
	lastSlot       *RowSlot
	lastSrcLen     int
	lastItemID     string
	lastItemParts  int
	hydrated       bool
	lastUsed       uint64
}

func newSessionPane(seq uint64, id string) *SessionPane {
	return &SessionPane{
		Key:       fmt.Sprintf("p:%d", seq),
		ID:        id,
		RowsSig:   ui.NewSignalFunc([]*RowSlot(nil), nil),
		atEnd:     ui.NewSignal(true),
		visible:   ui.NewSignal([2]int{}),
		flashID:   ui.NewSignal(""),
		fadeGen:   ui.NewSignal(uint64(0)),
		fadeFrom:  1,
		fadeAnim:  paneSwitchFade,
		slotsByID: make(map[string]*RowSlot),
		lastUsed:  seq,
	}
}

func (p *SessionPane) triggerFade(from float32, anim ui.Animation) {
	if p == nil || p.opacity == nil {
		return
	}
	p.fadeFrom = from
	p.fadeAnim = anim
	p.fadeGen.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) ActivePane() *SessionPane {
	return s.activePane
}

func (s *State) publishPanes() {
	list := make([]*SessionPane, len(s.paneOrder))
	copy(list, s.paneOrder)
	s.PanesSig.Set(list)
}

func (s *State) createPane(id string) *SessionPane {
	s.paneSeq++
	p := newSessionPane(s.paneSeq, id)
	s.panes[id] = p
	s.paneOrder = append(s.paneOrder, p)
	return p
}

func (s *State) setActivePane(p *SessionPane) {
	s.Media.Release()
	s.activePane = p
	s.ActivePaneID.Set(p.ID)
	s.ActivePaneSig.Set(p)
}

func (s *State) trimPanes(hub *session.Hub, keepID string) {
	var idle []*SessionPane
	for _, p := range s.paneOrder {
		if p.ID == keepID || session.IsDraftSessionID(p.ID) {
			continue
		}
		if hub != nil && hub.ShouldStayAttached(p.ID) {
			continue
		}
		idle = append(idle, p)
	}
	if len(idle) <= maxKeepAlivePanes {
		return
	}
	slices.SortFunc(idle, func(a, b *SessionPane) int {
		switch {
		case b.lastUsed > a.lastUsed:
			return 1
		case b.lastUsed < a.lastUsed:
			return -1
		default:
			return 0
		}
	})
	drop := make(map[*SessionPane]bool, len(idle)-maxKeepAlivePanes)
	for _, p := range idle[maxKeepAlivePanes:] {
		p.stopLoadOlderTimer()
		delete(s.panes, p.ID)
		drop[p] = true
	}
	kept := s.paneOrder[:0]
	for _, p := range s.paneOrder {
		if !drop[p] {
			kept = append(kept, p)
		}
	}
	s.paneOrder = kept
}

func (s *State) touchPane(p *SessionPane) {
	s.paneSeq++
	p.lastUsed = s.paneSeq
}

func (s *State) ActivateSession(hub *session.Hub, sessionID string) {
	s.CloseLightbox()
	if s.activePane != nil && s.activePane.ID == sessionID {
		s.touchPane(s.activePane)
		return
	}
	if p, ok := s.panes[sessionID]; ok {
		s.touchPane(p)
		s.setActivePane(p)
		if p.hydrated {
			p.triggerFade(0.85, paneSwitchFade)
		}
		return
	}
	p := s.createPane(sessionID)
	if session.IsDraftSessionID(sessionID) {
		p.hydrated = true
	}
	s.trimPanes(hub, sessionID)
	s.publishPanes()
	s.setActivePane(p)
}

func (s *State) PromoteSession(sessionID string) {
	p := s.activePane
	if p == nil || p.ID == sessionID {
		return
	}
	delete(s.panes, p.ID)
	if old, ok := s.panes[sessionID]; ok && old != p {
		old.stopLoadOlderTimer()
		s.paneOrder = slices.DeleteFunc(s.paneOrder, func(it *SessionPane) bool { return it == old })
		delete(s.panes, sessionID)
		s.publishPanes()
	}
	p.ID = sessionID
	s.touchPane(p)
	s.panes[sessionID] = p
	s.ActivePaneID.Set(sessionID)
}
