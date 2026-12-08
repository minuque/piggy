package board

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type ActiveSnapshot struct {
	Board *session.Board
	Ext   *session.PendingExtensionDialog
}

type State struct {
	Answers     map[string][]session.BoardAnswer
	Step        map[string]int
	Done        map[string]bool
	Custom      *ui.Signal[string]
	InputKey    string
	FocusIdx    *ui.Signal[int]
	Active      *ui.Signal[ActiveSnapshot]
	LockedByExt *ui.Signal[bool]
	Rev         *ui.Signal[uint64]
	ExtRev      *ui.Signal[uint64]
	hasExtInfo  *ui.Signal[bool]
}

func NewState() *State {
	return &State{
		Answers:     make(map[string][]session.BoardAnswer),
		Step:        make(map[string]int),
		Done:        make(map[string]bool),
		Custom:      ui.NewSignal(""),
		FocusIdx:    ui.NewSignal(0),
		Active:      ui.NewSignalFunc(ActiveSnapshot{}, nil),
		LockedByExt: ui.NewSignal(false),
		Rev:         ui.NewSignal(uint64(0)),
		ExtRev:      ui.NewSignal(uint64(0)),
		hasExtInfo:  ui.NewSignal(false),
	}
}

func (s *State) bump() {
	s.Rev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) SyncHub(hub *session.Hub) {
	b, ext := s.ActiveBoard(hub)
	cur := s.Active.Peek()
	changed := (cur.Board == nil) != (b == nil) ||
		(b != nil && cur.Board != nil && (cur.Board.ID != b.ID || cur.Board.Source != b.Source)) ||
		(cur.Ext == nil) != (ext == nil)
	if changed {
		s.Active.Set(ActiveSnapshot{Board: b, Ext: ext})
		if b != nil {
			step := s.Step[b.ID]
			if step < 0 || step >= len(b.Questions) {
				step = 0
				s.Step[b.ID] = 0
			}
			s.SyncStepInput(b, step)
		}
	}
	s.LockedByExt.Set(b != nil && b.Source == "extension")
	hasExt := len(hub.ExtStatus) > 0 || len(hub.ExtWidgets) > 0
	s.hasExtInfo.Set(hasExt)
	if hasExt {
		s.ExtRev.Update(func(v uint64) uint64 { return v + 1 })
	}
}

func (s *State) HasActive() bool {
	return s.Active.Get().Board != nil
}

func (s *State) SyncStepInput(b *session.Board, step int) {
	if b == nil || step < 0 || step >= len(b.Questions) {
		return
	}
	inputKey := fmt.Sprintf("%s:%d", b.ID, step)
	if s.InputKey == inputKey {
		return
	}
	s.InputKey = inputKey
	s.FocusIdx.Set(0)
	ans := s.AnswersFor(b)[step]
	if ans.Text != "" {
		s.Custom.Set(ans.Text)
	} else {
		s.Custom.Set(b.Questions[step].Prefill)
	}
}

func (s *State) ActiveBoard(hub *session.Hub) (*session.Board, *session.PendingExtensionDialog) {
	for i := range hub.ExtDialogs {
		if hub.ExtDialogs[i].SessionID == hub.ActiveSessionID {
			d := &hub.ExtDialogs[i]
			if b := session.ExtensionBoard(d.Request); b != nil {
				return b, d
			}
		}
	}
	if hub.CurrentPhase() != "idle" {
		return nil, nil
	}
	ask := session.AskBoard(hub.TranscriptItems)
	if ask != nil && !s.Done[ask.ID] {
		return ask, nil
	}
	return nil, nil
}

func (s *State) AnswersFor(b *session.Board) []session.BoardAnswer {
	ans := s.Answers[b.ID]
	if len(ans) != len(b.Questions) {
		ans = make([]session.BoardAnswer, len(b.Questions))
		s.Answers[b.ID] = ans
	}
	return ans
}

func (s *State) RespondExtDialog(hub *session.Hub, d *session.PendingExtensionDialog, resp gateway.ExtensionUIResponse) {
	s.Custom.Set("")
	s.InputKey = ""
	hub.RespondExtDialog(d, resp)
	s.SyncHub(hub)
	s.bump()
}

func (s *State) SubmitAskBoard(hub *session.Hub, b *session.Board) {
	answers := s.AnswersFor(b)
	if !session.AllAnswered(answers) {
		return
	}
	s.Done[b.ID] = true
	formatted := session.FormatAskAnswers(b.Questions, answers)
	structured := session.BuildAskAnswers(b.Questions, answers)
	s.Custom.Set("")
	s.InputKey = ""
	hub.SubmitAskAnswers(b.ID, formatted, structured)
	s.SyncHub(hub)
	s.bump()
}

func (s *State) DismissAskBoard(hub *session.Hub, id string) {
	s.Done[id] = true
	s.SyncHub(hub)
	s.bump()
}

func (s *State) SetStep(b *session.Board, step int) {
	if b == nil || step < 0 || step >= len(b.Questions) {
		return
	}
	s.Step[b.ID] = step
	s.SyncStepInput(b, step)
	s.bump()
}
