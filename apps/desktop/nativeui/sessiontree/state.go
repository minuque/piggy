package sessiontree

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type State struct {
	Open        *ui.Signal[bool]
	Query       *ui.Signal[string]
	Filter      *ui.Signal[int]
	Chosen      *ui.Signal[string]
	Summarize   *ui.Signal[bool]
	Tree        *ui.Signal[gateway.SessionTreeView]
	Loading     *ui.Signal[bool]
	Busy        *ui.Signal[bool]
	ConfirmOpen *ui.Signal[bool]
	hub         *session.Hub
	sessionID   string
	loadSeq     uint64
}

func NewState() *State {
	return &State{
		Open:        ui.NewSignal(false),
		Query:       ui.NewSignal(""),
		Filter:      ui.NewSignal(int(FilterDefault)),
		Chosen:      ui.NewSignal(""),
		Summarize:   ui.NewSignal(false),
		Tree:        ui.NewSignalFunc(gateway.SessionTreeView{}, nil),
		Loading:     ui.NewSignal(false),
		Busy:        ui.NewSignal(false),
		ConfirmOpen: ui.NewSignal(false),
	}
}

func (s *State) Show(hub *session.Hub) {
	id := hub.ActiveSessionID
	if id == "" || session.IsDraftSessionID(id) {
		return
	}
	s.hub = hub
	s.sessionID = id
	s.loadSeq++
	seq := s.loadSeq
	s.Query.Set("")
	s.Filter.Set(int(FilterDefault))
	s.Busy.Set(false)
	s.Loading.Set(true)
	s.Open.Set(true)
	hub.LoadTree(id, func(tree gateway.SessionTreeView, err error) {
		if seq != s.loadSeq {
			return
		}
		s.Loading.Set(false)
		if err != nil {
			s.Open.Set(false)
			hub.Notify("error", locales.ErrLoadTree(err.Error()))
			return
		}
		s.Tree.Set(tree)
		s.Chosen.Set(tree.LeafID)
	})
}

func (s *State) Close() {
	s.loadSeq++
	s.hub = nil
	s.ConfirmOpen.Set(false)
	s.Open.Set(false)
	s.Busy.Set(false)
}

func (s *State) SyncActive(hub *session.Hub) {
	if s.Open.Peek() && (s.hub == nil || s.hub == hub) && hub.ActiveSessionID != s.sessionID {
		s.Close()
	}
}

func (s *State) CanNavigate() bool {
	entryID := s.Chosen.Peek()
	return entryID != "" && !s.Busy.Peek() && entryID != s.Tree.Peek().LeafID
}

func (s *State) AskNavigate() {
	if s.CanNavigate() {
		s.ConfirmOpen.Set(true)
	}
}

func (s *State) Navigate(hub *session.Hub) {
	if !s.CanNavigate() {
		return
	}
	target := s.hub
	if target == nil {
		target = hub
	}
	entryID := s.Chosen.Peek()
	s.Busy.Set(true)
	target.NavigateTree(s.sessionID, entryID, s.Summarize.Peek(), func(err error) {
		s.Busy.Set(false)
		if err == nil {
			s.Close()
		}
	})
}
