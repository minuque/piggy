package nativeui

import "github.com/minuque/piggy/apps/desktop/nativeui/composer"

func (w *Workbench) boardAnswers() composer.AnswerPort {
	return composer.AnswerPort{
		Current: func() composer.Answer {
			a := w.board.Answer()
			return composer.Answer{
				Key:              a.Key,
				RequestID:        a.RequestID,
				Text:             a.Text,
				Placeholder:      a.Placeholder,
				Editable:         a.Editable,
				AllowAttachments: a.AllowAttachments,
			}
		},
		SubmitLabel: w.board.SubmitLabel,
		CanSubmit:   w.board.CanSubmit,
		Change:      w.board.SetCustom,
		Submit:      func() { w.board.Submit(w.hub) },
	}
}

func (w *Workbench) readDraft() string {
	if w.composer.Answering() {
		return w.hub.Draft
	}
	return w.composer.Draft()
}
