package dailynotes

import (
	"context"
	"strings"

	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type excerpt struct {
	text string
	last int
	key  paragraphKey
}

func excerptOf(doc *richtext.Document) excerpt {
	anchor, caret := doc.Selection()
	text := doc.Text()
	list := paragraphs(text)
	lay := layoutOf(list)
	from, to := min(anchor, caret), max(anchor, caret)
	first, last := lay.paragraphAt(from), lay.paragraphAt(to)
	part := text.Slice(from, to)
	if from == to {
		first, last = blockAround(list, first)
		part = richtext.TextOf(list[first : last+1]...)
	}
	return excerpt{strings.TrimSpace(part.Markdown()), last, keyOf(list[last])}
}

func blockAround(list []richtext.Paragraph, at int) (first, last int) {
	st := list[at].Style
	joins := func(next, prev richtext.ParagraphStyle) bool {
		return st.CodeBlock && next.CodeBlock && next.CodeInfo == st.CodeInfo ||
			st.Row != richtext.NoRow && next.Row == richtext.BodyRow && prev.Row != richtext.NoRow
	}
	first, last = at, at
	for first > 0 && joins(list[first].Style, list[first-1].Style) && list[first-1].Style.CodeBlock == st.CodeBlock {
		first--
	}
	for last+1 < len(list) && joins(list[last+1].Style, list[last].Style) {
		last++
	}
	return first, last
}

func insertSessionLink(doc *richtext.Document, target excerpt, id string) {
	list := paragraphs(doc.Text())
	at := -1
	for i, key := range keysOf(list) {
		if key == target.key && (at < 0 || distance(i, target.last) < distance(at, target.last)) {
			at = i
		}
	}
	if at < 0 {
		at = min(target.last, len(list)-1)
	}
	link := sessionURL(id)
	for _, r := range list[at].Runs {
		if r.Attributes.Link == link {
			return
		}
	}
	run := richtext.Run{Text: "→ " + locales.DispatcherTitle(), Attributes: richtext.Attributes{Link: link}}
	doc.BreakUndoCoalescing()
	doc.Edit(func(e *richtext.Edit) {
		anchor, caret := e.Selection()
		if st := list[at].Style; st.CodeBlock || st.Row != richtext.NoRow {
			_, last := blockAround(list, at)
			replaceParagraphs(e, list, layoutOf(list), last+1, last+1, []richtext.Paragraph{{Runs: []richtext.Run{run}}})
		} else {
			_, end := layoutOf(list).bounds(at)
			e.ReplaceString(end, end, " ", richtext.Attributes{})
			e.ReplaceString(end+1, end+1, run.Text, run.Attributes)
		}
		if a, c := e.Selection(); a != anchor || c != caret {
			e.Select(anchor, caret)
		}
	})
	doc.BreakUndoCoalescing()
}

func distance(a, b int) int {
	return max(a-b, b-a)
}

func (s *State) dispatch() {
	n := s.current.Peek()
	if n == nil || n.load.Peek() != Ready || s.sending.Peek() {
		return
	}
	target := excerptOf(n.doc)
	if target.text == "" {
		return
	}
	s.sending.Set(true)
	s.hub.SendToDispatcher(locales.DailyDispatchMessage(n.date, target.text), func(id string, err error) {
		s.sending.Set(false)
		if err != nil {
			s.hub.Notify("error", locales.ErrDailyDispatch(session.ErrorText(err.Error())))
			return
		}
		s.whenSettled(n, func() {
			insertSessionLink(n.doc, target, id)
			n.dirty = true
			s.save(n)
			if s.Open.Peek() && s.current.Peek() == n {
				s.Actions.OpenSession(id)
			}
		})
	})
}

func (s *State) dispatchComment(c gateway.DailyComment) {
	quote := "> " + strings.ReplaceAll(c.Quote, "\n", "\n> ")
	s.hub.SendToDispatcher(locales.DailyCommentMessage(c.Date, quote, c.Body, c.ID), func(id string, err error) {
		if err != nil {
			s.hub.Notify("error", locales.ErrDailyDispatch(session.ErrorText(err.Error())))
			return
		}
		if s.hub.Hooks.OnActionNotice != nil {
			s.hub.Hooks.OnActionNotice("success", locales.DailyCommentSent(), locales.DispatchOpen(), func() { s.Actions.OpenSession(id) })
		}
		s.runComment(func(ctx context.Context, client gateway.JSONPort) error {
			_, err := gateway.DailyPatchComment(ctx, client, c.Date, c.ID, map[string]any{"sessionId": id})
			return err
		}, nil, nil)
	})
}
