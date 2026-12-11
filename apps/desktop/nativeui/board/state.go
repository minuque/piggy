package board

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type ActiveSnapshot struct {
	Board *session.Board
	Ext   *session.PendingExtensionDialog
}

type State struct {
	Answers       map[string][]session.BoardAnswer
	Step          map[string]int
	Done          map[string]bool
	Custom        *ui.Signal[string]
	InputKey      string
	FocusIdx      *ui.Signal[int]
	Active        *ui.Signal[ActiveSnapshot]
	Rev           *ui.Signal[uint64]
	ExtRev        *ui.Signal[uint64]
	hasExtInfo    *ui.Signal[bool]
	hasUnfinished *ui.Signal[bool]
}

func NewState() *State {
	return &State{
		Answers:       make(map[string][]session.BoardAnswer),
		Step:          make(map[string]int),
		Done:          make(map[string]bool),
		Custom:        ui.NewSignal(""),
		FocusIdx:      ui.NewSignal(0),
		Active:        ui.NewSignalFunc(ActiveSnapshot{}, nil),
		Rev:           ui.NewSignal(uint64(0)),
		ExtRev:        ui.NewSignal(uint64(0)),
		hasExtInfo:    ui.NewSignal(false),
		hasUnfinished: ui.NewSignal(false),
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
	hasExt := len(hub.ExtStatus) > 0 || len(hub.ExtWidgets) > 0
	s.hasExtInfo.Set(hasExt)
	s.hasUnfinished.Set(hub.ActiveExternalTurn() && hub.ActiveSessionID != "")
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

type Answer struct {
	Key         string
	Text        string
	Placeholder string
	Editable    bool
	Next        bool
}

func (s *State) Answer() Answer {
	s.Rev.Get()
	b := s.Active.Get().Board
	if b == nil {
		return Answer{}
	}
	step := s.Step[b.ID]
	if step < 0 || step >= len(b.Questions) {
		step = 0
	}
	q := b.Questions[step]
	a := Answer{Key: fmt.Sprintf("%s:%d", b.ID, step), Text: s.Custom.Peek(), Editable: q.Reply != "none"}
	switch {
	case !a.Editable:
		a.Placeholder = locales.ComposerPlaceholderBoard()
	case q.Placeholder != "":
		a.Placeholder = q.Placeholder
	case len(q.Options) == 0:
		a.Placeholder = locales.BoardAnswerPlaceholder()
	default:
		a.Placeholder = locales.BoardCustomPlaceholder()
	}
	if b.Source == "ask" {
		answers := s.AnswersFor(b)
		a.Next = !session.AllAnswered(answers) && answers[step].Answered()
	}
	return a
}

func (s *State) SubmitLabel() string {
	b := s.Active.Get().Board
	switch {
	case b == nil:
		return locales.ComposerSend()
	case b.Source != "ask":
		return locales.CommonSubmit()
	case s.Answer().Next:
		return locales.BoardNext()
	default:
		return locales.BoardSubmitAnswers()
	}
}

func (s *State) CanSubmit() bool {
	s.Rev.Get()
	snap := s.Active.Get()
	b := snap.Board
	if b == nil {
		return false
	}
	if b.Source == "extension" {
		return snap.Ext != nil && strings.TrimSpace(s.Custom.Get()) != ""
	}
	return session.AllAnswered(s.AnswersFor(b)) || s.Answer().Next
}

func (s *State) SetCustom(txt string) {
	b := s.Active.Peek().Board
	if b == nil {
		return
	}
	s.Custom.Set(txt)
	if b.Source != "ask" {
		s.bump()
		return
	}
	step := s.Step[b.ID]
	answers := s.AnswersFor(b)
	if strings.TrimSpace(txt) != "" {
		answers[step] = session.BoardAnswer{Text: txt}
	} else {
		answers[step] = session.BoardAnswer{Picked: answers[step].Picked}
	}
	s.bump()
}

func (s *State) Submit(hub *session.Hub) {
	snap := s.Active.Peek()
	b := snap.Board
	if b == nil || !s.CanSubmit() {
		return
	}
	if b.Source == "extension" {
		val := s.Custom.Peek()
		s.RespondExtDialog(hub, snap.Ext, gateway.ExtensionUIResponse{ID: b.ID, Value: &val})
		return
	}
	answers := s.AnswersFor(b)
	if session.AllAnswered(answers) {
		s.SubmitAskBoard(hub, b)
		return
	}
	if next := session.NextUnanswered(answers, s.Step[b.ID]); next >= 0 {
		s.SetStep(b, next)
	}
}

func (s *State) SetStep(b *session.Board, step int) {
	if b == nil || step < 0 || step >= len(b.Questions) {
		return
	}
	s.Step[b.ID] = step
	s.SyncStepInput(b, step)
	s.bump()
}
