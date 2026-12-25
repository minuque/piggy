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
	Answers        map[string][]session.BoardAnswer
	Step           map[string]int
	Done           map[string]bool
	Custom         *ui.Signal[string]
	InputKey       string
	FocusIdx       *ui.Signal[int]
	Active         *ui.Signal[ActiveSnapshot]
	Rev            *ui.Signal[uint64]
	Banner         *ui.Signal[Banner]
	BannerExpanded *ui.Signal[bool]
	Collapsed      *ui.Signal[bool]
	Outdated       *ui.Signal[Outdated]
	dismissed      map[string]string
	external       *ui.Signal[bool]
	hasAttachments *ui.Signal[bool]
	Subagents      *SubagentBar
	Attention      *AttentionBar
	KeysLive       func() bool
	Genui          *ui.Signal[session.WaitingQuestion]
}

func NewState() *State {
	return &State{
		Answers:        make(map[string][]session.BoardAnswer),
		Step:           make(map[string]int),
		Done:           make(map[string]bool),
		Custom:         ui.NewSignal(""),
		FocusIdx:       ui.NewSignal(0),
		Active:         ui.NewSignalFunc(ActiveSnapshot{}, nil),
		Rev:            ui.NewSignal(uint64(0)),
		Banner:         ui.NewSignalFunc(Banner{}, sameBanner),
		BannerExpanded: ui.NewSignal(false),
		Collapsed:      ui.NewSignal(false),
		Outdated:       ui.NewSignal(Outdated{}),
		dismissed:      make(map[string]string),
		external:       ui.NewSignal(false),
		hasAttachments: ui.NewSignal(false),
		Subagents:      newSubagentBar(),
		Attention:      newAttentionBar(),
		Genui:          ui.NewSignal(session.WaitingQuestion{}),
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
		s.Collapsed.Set(false)
		if b != nil {
			step := s.Step[b.ID]
			if step < 0 || step >= len(b.Questions) {
				step = 0
				s.Step[b.ID] = 0
			}
			s.SyncStepInput(b, step)
		}
	}
	s.Genui.Set(hub.WaitingGenui())
	s.external.Set(hub.ActiveExternalTurn())
	s.Subagents.Sync(hub)
	s.Attention.Sync(hub)
	s.hasAttachments.Set(len(hub.Attachments) > 0 || len(hub.Pasted) > 0)
	s.Outdated.Set(Outdated{
		Show: hub.ExtensionsOutdated && hub.ActiveSessionID != "",
		Busy: hub.CurrentPhase() != "idle",
	})
	s.syncBanner(hub.ActiveSessionID, BannerItems(hub.ExtWidgets, hub.ExtStatus))
}

func AttachmentOwner(boardID string, step int) string {
	return fmt.Sprintf("%s:%d", boardID, step)
}

func (s *State) HasActive() bool {
	return s.Active.Get().Board != nil
}

func (s *State) SyncStepInput(b *session.Board, step int) {
	if b == nil || step < 0 || step >= len(b.Questions) {
		return
	}
	inputKey := AttachmentOwner(b.ID, step)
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

func (s *State) PendingRequestIDs(hub *session.Hub) []string {
	if hub == nil {
		return nil
	}
	var ids []string
	for _, d := range hub.ExtDialogs {
		if d.SessionID != hub.ActiveSessionID || session.ExtensionBoard(d.Request) == nil {
			continue
		}
		ids = append(ids, d.Request.ID)
	}
	if ask := session.AskBoard(hub.TranscriptItems); ask != nil && !s.Done[ask.ID] {
		ids = append(ids, ask.ID)
	}
	return ids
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
	if !session.AllAnswered(answers) && !s.hasAttachments.Peek() {
		return
	}
	s.Done[b.ID] = true
	files := make([][]string, len(b.Questions))
	for i := range b.Questions {
		owner := AttachmentOwner(b.ID, i)
		for _, att := range hub.Attachments {
			if att.Owner == owner {
				files[i] = append(files[i], att.Name)
			}
		}
	}
	formatted := session.FormatAskAnswers(b.Questions, answers, files)
	structured := session.BuildAskAnswers(b.Questions, answers)
	s.Custom.Set("")
	s.InputKey = ""
	hub.SubmitAskAnswers(b.ID, formatted, structured)
	s.SyncHub(hub)
	s.bump()
}

func (s *State) DismissAskBoard(hub *session.Hub, id string) {
	s.Done[id] = true
	s.Custom.Set("")
	s.InputKey = ""
	hub.DeclineAsk(id)
	s.SyncHub(hub)
	s.bump()
}

type Answer struct {
	Key              string
	RequestID        string
	Text             string
	Placeholder      string
	Editable         bool
	AllowAttachments bool
	Next             bool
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
	a := Answer{
		Key:              AttachmentOwner(b.ID, step),
		RequestID:        b.ID,
		Text:             s.Custom.Peek(),
		Editable:         q.Reply != "none",
		AllowAttachments: b.Source == "ask" && q.Reply != "none",
	}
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
	return session.AllAnswered(s.AnswersFor(b)) || s.Answer().Next || s.hasAttachments.Get()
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
	picked := answers[step].Picked
	if strings.TrimSpace(txt) != "" && !b.Questions[step].Multiple {
		picked = nil
	}
	answers[step] = session.BoardAnswer{Picked: picked, Text: txt}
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
	step := s.Step[b.ID]
	if next := session.NextUnanswered(answers, step); next >= 0 && next != step {
		s.SetStep(b, next)
		return
	}
	if s.hasAttachments.Peek() {
		s.SubmitAskBoard(hub, b)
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
