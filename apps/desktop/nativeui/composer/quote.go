package composer

import (
	"strings"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func (s *State) AppendQuote(hub *session.Hub, quote, comment string) {
	if s.Answering() {
		return
	}
	lines := strings.Split(quote, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight("> "+line, " ")
	}
	next := strings.Join(lines, "\n") + "\n\n" + comment
	if cur := strings.TrimSpace(s.Draft()); cur != "" {
		next = cur + "\n\n" + next
	}
	s.Reset(next)
	if comment == "" && s.RichText.Peek() {
		s.Doc.Edit(func(e *richtext.Edit) {
			end := e.Text().Len()
			e.ReplaceString(end, end, "\n", richtext.Attributes{})
			e.FormatParagraphs(end+1, end+1, func(p *richtext.ParagraphStyle) { *p = richtext.ParagraphStyle{} })
		})
	}
	hub.Draft = s.Draft()
	s.DraftSig.Set(hub.Draft)
	hub.SaveActiveToBucket()
	s.FocusEnd()
}
