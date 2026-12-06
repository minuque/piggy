package board

import (
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

type State struct {
	Answers  map[string][]session.BoardAnswer
	Step     map[string]int
	Done     map[string]bool
	Custom   string
	InputKey string
	FocusIdx int
}

func NewState() *State {
	return &State{
		Answers: make(map[string][]session.BoardAnswer),
		Step:    make(map[string]int),
		Done:    make(map[string]bool),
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
	s.Custom = ""
	s.InputKey = ""
	hub.RespondExtDialog(d, resp)
}

func (s *State) SubmitAskBoard(hub *session.Hub, b *session.Board) {
	answers := s.AnswersFor(b)
	if !session.AllAnswered(answers) {
		return
	}
	s.Done[b.ID] = true
	formatted := session.FormatAskAnswers(b.Questions, answers)
	structured := session.BuildAskAnswers(b.Questions, answers)
	s.Custom = ""
	s.InputKey = ""
	hub.SubmitAskAnswers(b.ID, formatted, structured)
}
