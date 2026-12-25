package dailynotes

import (
	"context"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const commentMax = 10_000

type remarkState struct {
	open  *ui.Signal[bool]
	text  *ui.Signal[string]
	note  *note
	quote string
}

func newRemarkState() remarkState {
	return remarkState{open: ui.NewSignal(false), text: ui.NewSignal("")}
}

func selectedQuote(n *note) string {
	anchor, caret := n.doc.Selection()
	if anchor == caret {
		return ""
	}
	return strings.TrimSpace(flatten(n.doc.Text().Slice(min(anchor, caret), max(anchor, caret))))
}

func commentFits(text string) bool {
	return len(utf16.Encode([]rune(text))) <= commentMax
}

func (s *State) startComment() {
	n := s.current.Peek()
	if n == nil {
		return
	}
	quote := selectedQuote(n)
	if quote == "" || !commentFits(quote) {
		return
	}
	s.remark.note, s.remark.quote = n, quote
	s.remark.text.Set("")
	s.remark.open.Set(true)
}

func (s *State) takeRemark() (n *note, quote, body string) {
	n, quote, body = s.remark.note, s.remark.quote, strings.TrimSpace(s.remark.text.Peek())
	s.remark.note, s.remark.quote = nil, ""
	s.remark.text.Set("")
	return n, quote, body
}

func (s *State) restoreRemark(n *note, quote, body string) {
	if s.remark.note != nil {
		return
	}
	s.remark.note, s.remark.quote = n, quote
	s.remark.text.Set(body)
	s.remark.open.Set(s.Open.Peek() && s.current.Peek() == n)
}

func (s *State) settleRemark() {
	if s.remark.open.Peek() && commentFits(s.remark.text.Peek()) {
		s.remark.open.Set(false)
		s.saveComment(false)
	}
}

func (s *State) saveComment(send bool) {
	n, quote, body := s.takeRemark()
	if n == nil || body == "" {
		return
	}
	var added gateway.DailyComment
	s.runComment(func(ctx context.Context, client gateway.JSONPort) (err error) {
		added, err = gateway.DailyAddComment(ctx, client, n.date, quote, body)
		return err
	}, func() {
		list := n.comments.Peek()
		if !slices.ContainsFunc(list, func(c gateway.DailyComment) bool { return c.ID == added.ID }) {
			s.OnComments(n.date, append(slices.Clone(list), added))
		}
		s.CommentsOpen.Set(true)
		if send {
			s.dispatchComment(added)
		}
	}, func() { s.restoreRemark(n, quote, body) })
}

func (s *State) runComment(run func(context.Context, gateway.JSONPort) error, done, failed func()) {
	client := s.hub.Client
	if client == nil {
		if failed != nil {
			s.Actions.RunUI(failed)
		}
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
		defer cancel()
		err := run(ctx, client)
		s.Actions.RunUI(func() {
			switch {
			case err != nil:
				s.hub.Notify("error", locales.ErrDailyComment(session.ErrorText(err.Error())))
				if failed != nil {
					failed()
				}
			case done != nil:
				done()
			}
		})
	}()
}

func (s *State) setResolved(c gateway.DailyComment, resolved bool) {
	s.runComment(func(ctx context.Context, client gateway.JSONPort) error {
		_, err := gateway.DailyPatchComment(ctx, client, c.Date, c.ID, map[string]any{"resolved": resolved})
		return err
	}, func() {
		if resolved && s.hub.Hooks.OnActionNotice != nil {
			s.hub.Hooks.OnActionNotice("success", locales.DailyCommentResolved(), locales.CommonUndo(), func() { s.setResolved(c, false) })
		}
	}, nil)
}

func (s *State) removeComment(c gateway.DailyComment) {
	s.runComment(func(ctx context.Context, client gateway.JSONPort) error {
		return gateway.DailyRemoveComment(ctx, client, c.Date, c.ID)
	}, func() {
		if s.hub.Hooks.OnActionNotice != nil {
			s.hub.Hooks.OnActionNotice("success", locales.DailyCommentRemoved(), locales.CommonUndo(), func() { s.restoreComment(c) })
		}
	}, nil)
}

func (s *State) restoreComment(c gateway.DailyComment) {
	s.runComment(func(ctx context.Context, client gateway.JSONPort) error {
		_, err := gateway.DailyRestoreComment(ctx, client, c)
		return err
	}, nil, nil)
}

func (s *State) revealQuote(n *note, quote string) {
	at, ok := locate(flatten(n.doc.Text()), quote)
	if !ok {
		s.hub.Notify("info", locales.QuoteNotFound())
		return
	}
	n.doc.SetSelection(at.start, at.end)
	n.doc.ScrollToParagraph(n.scanned().lay.paragraphAt(at.start), style.Center)
}

func viewRemarkEditor(ts *theme.ThemeState, s *State, anchor ui.Element) {
	kit.NoteEditor(ts, anchor, kit.NoteEditorSpec{
		Open:    s.remark.open,
		Text:    s.remark.text,
		Place:   ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: theme.Space1},
		Fits:    commentFits,
		Save:    s.saveComment,
		Cancel:  func() { s.takeRemark() },
		Dismiss: func() { s.saveComment(false) },
	})
}
