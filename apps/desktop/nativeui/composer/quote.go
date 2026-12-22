package composer

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	quoteLabelEms  = 16
	quoteGapEms    = 0.25
	quoteAscentEms = 0.85
	quoteMiddleEms = 0.36
	quoteIconEms   = 1.4
	quoteIconInset = 0.15
)

type quoteChip struct {
	quote  session.ReplyQuote
	bounds ui.Rect
	pencil ui.Rect
}

type quoteEdit struct {
	chip    *quoteChip
	text    *ui.Signal[string]
	open    *ui.Signal[bool]
	at      *ui.Signal[ui.Point]
	pointer ui.Point
}

func newQuoteEdit() quoteEdit {
	return quoteEdit{text: ui.NewSignal(""), open: ui.NewSignal(false), at: ui.NewSignal(ui.Point{})}
}

func drawQuoteMarks(p *ui.Painter, r ui.Rect) {
	p.Icon(theme.GlyphSVG("quote"), r, s.Palette.Accent)
	unit := r.W / 24
	for _, x := range []float32{7, 17} {
		p.Fill(ui.Rect{X: r.X + (x-3.25)*unit, Y: r.Y + (13.5-3.25)*unit, W: 6.5 * unit, H: 6.5 * unit}, s.Palette.Accent, 3.25*unit)
	}
}

func plainQuoteSpans(_ int, _ richtext.ParagraphStyle, spans []ui.Span) []ui.Span {
	for i, span := range spans {
		if strings.ContainsRune(span.Text, richtext.ObjectReplacement) {
			spans[i].Style = s.Of(span.Style, s.Underline(false))
		}
	}
	return spans
}

func quotePreview(quote string) string {
	return richtext.ParseMarkdown(quote).PlainText()
}

func (st *State) quoteAttributes(quote session.ReplyQuote) richtext.Attributes {
	size, family := float32(14), ""
	if st.Theme != nil {
		size, family = st.Theme.UISize.Peek(), st.Theme.UIFont.Peek()
	}
	face := s.Of(s.Font(family), s.FontSize(size), s.SingleLine(true))
	label := ui.ShapeText(fitOneLine(quote.Label, face, size*quoteLabelEms), face, 0)
	gap, icon := size*quoteGapEms, size*0.95
	chip := &quoteChip{quote: quote}
	href := quote.Href()
	return richtext.Attributes{Link: href, Attachment: &richtext.Attachment{
		Name:   quote.Label,
		URL:    href,
		Width:  icon + gap + label.Width + gap*1.5 + icon,
		Height: size * quoteAscentEms,
		Data:   chip,
		Draw: func(p *ui.Painter, r ui.Rect) {
			chip.bounds = r
			baseline := r.Y + r.H
			mark := size * quoteIconEms
			top := baseline - size*quoteMiddleEms - icon/2
			drawQuoteMarks(p, ui.Rect{X: r.X - mark*quoteIconInset, Y: baseline - size*quoteMiddleEms - mark/2, W: mark, H: mark})
			p.Text(label, r.X+icon+gap, baseline-label.Lines[0].Baseline, s.Palette.Accent)
			chip.pencil = ui.Rect{X: r.X + r.W - icon, Y: top, W: icon, H: icon}
			p.Icon(theme.GlyphSVG("pencil"), chip.pencil, s.Palette.Accent)
		},
	}}
}

func (st *State) Draft() string {
	text, quotes := markQuotes(st.Doc.Text())
	if !st.RichText.Peek() {
		return session.JoinReplyQuotes(text.String(), quotes)
	}
	return session.JoinReplyQuotes(text.Markdown(), quotes)
}

func (st *State) draftText(draft string) richtext.Text {
	body, quotes := session.SplitReplyQuotes(draft)
	if !st.RichText.Peek() {
		return st.chipText(richtext.NewText(body), quotes)
	}
	return st.chipText(richtext.ParseMarkdown(body), quotes)
}

func (st *State) chipText(text richtext.Text, quotes []session.ReplyQuote) richtext.Text {
	if len(quotes) == 0 {
		return text
	}
	return mapRuns(text, func(run richtext.Run) []richtext.Run {
		var out []richtext.Run
		rest := run.Text
		for len(quotes) > 0 {
			before, after, found := strings.Cut(rest, session.ReplyQuoteMark)
			if !found {
				break
			}
			if before != "" {
				out = append(out, richtext.Run{Text: before, Attributes: run.Attributes})
			}
			out = append(out, richtext.Run{Text: string(richtext.ObjectReplacement), Attributes: st.quoteAttributes(quotes[0])})
			quotes, rest = quotes[1:], after
		}
		if rest != "" {
			out = append(out, richtext.Run{Text: rest, Attributes: run.Attributes})
		}
		return out
	})
}

func mapRuns(text richtext.Text, fn func(richtext.Run) []richtext.Run) richtext.Text {
	var paragraphs []richtext.Paragraph
	for _, p := range text.Paragraphs() {
		var runs []richtext.Run
		for _, run := range p.Runs {
			runs = append(runs, fn(run)...)
		}
		paragraphs = append(paragraphs, richtext.Paragraph{Style: p.Style, Runs: runs})
	}
	return richtext.TextOf(paragraphs...)
}

func attachedQuote(a richtext.Attributes) (session.ReplyQuote, bool) {
	if a.Attachment == nil {
		return session.ReplyQuote{}, false
	}
	return session.ParseReplyQuote(a.Attachment.URL, a.Attachment.Name)
}

func markQuotes(text richtext.Text) (richtext.Text, []session.ReplyQuote) {
	if !strings.ContainsRune(text.String(), richtext.ObjectReplacement) {
		return text, nil
	}
	var quotes []session.ReplyQuote
	marked := mapRuns(text, func(run richtext.Run) []richtext.Run {
		if quote, ok := attachedQuote(run.Attributes); ok {
			quotes = append(quotes, quote)
			return []richtext.Run{{Text: session.ReplyQuoteMark}}
		}
		return []richtext.Run{run}
	})
	return marked, quotes
}

func (st *State) claimPastedQuotes() {
	text := st.Doc.Text()
	if !strings.ContainsRune(text.String(), richtext.ObjectReplacement) {
		return
	}
	seen := map[*quoteChip]bool{}
	fresh := map[int]richtext.Attributes{}
	for at, run := range text.Runs(0, text.Len()) {
		quote, ok := attachedQuote(run.Attributes)
		if !ok {
			continue
		}
		chip, _ := run.Attributes.Attachment.Data.(*quoteChip)
		for i := range []rune(run.Text) {
			if chip == nil || seen[chip] {
				fresh[at+i] = st.quoteAttributes(quote)
			}
			seen[chip] = true
		}
	}
	st.setAttributes(fresh)
}

func (st *State) setAttributes(at map[int]richtext.Attributes) {
	if len(at) == 0 {
		return
	}
	st.Doc.Edit(func(e *richtext.Edit) {
		anchor, caret := e.Selection()
		for i, attrs := range at {
			e.ReplaceString(i, i+1, string(richtext.ObjectReplacement), attrs)
		}
		e.Select(anchor, caret)
	})
}

func (st *State) quoteWidth() float32 {
	var width float32
	text := st.Doc.Text()
	for _, run := range text.Runs(0, text.Len()) {
		if run.Attributes.Attachment != nil {
			width += run.Attributes.Attachment.Width
		}
	}
	return width
}

func (st *State) AppendQuote(hub *session.Hub, entryID, quote, comment string) bool {
	q, ok := session.NewReplyQuote(hub.ActiveSessionID, entryID, quote, quotePreview(quote), comment)
	if !ok || st.Answering() {
		return false
	}
	st.appendDraftToken(hub, session.JoinReplyQuotes(session.ReplyQuoteMark, []session.ReplyQuote{q}))
	hub.SaveActiveToBucket()
	return true
}

func (st *State) openLink(url string) {
	if _, ok := session.ParseReplyQuote(url, ""); !ok {
		if ui.SafeToOpen(url) {
			ui.Current().OpenURL(url)
		}
		return
	}
	text := st.Doc.Text()
	for _, run := range text.Runs(0, text.Len()) {
		if run.Attributes.Link != url || run.Attributes.Attachment == nil {
			continue
		}
		chip, ok := run.Attributes.Attachment.Data.(*quoteChip)
		if !ok {
			continue
		}
		hit := chip.pencil
		hit.X, hit.Y, hit.W, hit.H = hit.X-theme.Space1, hit.Y-theme.Space2, hit.W+2*theme.Space1, hit.H+2*theme.Space2
		if hit.Contains(st.quoteEdit.pointer) {
			st.editQuote(chip)
			return
		}
	}
	if quote, ok := session.ParseReplyQuote(url, ""); ok && st.OnOpenQuote != nil {
		st.OnOpenQuote(quote)
	}
}

func (st *State) editQuote(chip *quoteChip) {
	st.quoteEdit.chip = chip
	st.quoteEdit.text.Set(chip.quote.Comment)
	st.quoteEdit.at.Set(ui.Point{X: chip.bounds.X, Y: chip.pencil.Y})
	st.quoteEdit.open.Set(true)
}

func (st *State) saveQuote(ts *theme.ThemeState, hub *session.Hub, send bool) {
	chip := st.quoteEdit.chip
	st.quoteEdit.chip = nil
	if chip == nil || st.Answering() {
		return
	}
	text := st.Doc.Text()
	for at, run := range text.Runs(0, text.Len()) {
		if run.Attributes.Attachment == nil || run.Attributes.Attachment.Data != any(chip) {
			continue
		}
		old := chip.quote
		quote, ok := session.NewReplyQuote(old.SessionID, old.EntryID, old.Quote, quotePreview(old.Quote), st.quoteEdit.text.Peek())
		if !ok {
			return
		}
		st.setAttributes(map[int]richtext.Attributes{at: st.quoteAttributes(quote)})
		syncDraft(ts, st, hub)
		if send && !st.DisabledSig.Peek() && !hub.HasFailedAttachments() {
			hub.SubmitTextWithMode(st.Draft(), false)
			st.GuardSend()
		} else {
			st.Input.Focus()
		}
		return
	}
}

func viewQuoteEditor(ts *theme.ThemeState, st *State, hub *session.Hub, host ui.Element) {
	host.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			x, y := host.LocalToWindow(ev.X, ev.Y)
			st.quoteEdit.pointer = ui.Point{X: x, Y: y}
		}
	})
	kit.NoteEditor(ts, kit.PointAnchor(host, st.quoteEdit.at.Get), kit.NoteEditorSpec{
		Open:    st.quoteEdit.open,
		Text:    st.quoteEdit.text,
		Place:   ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: theme.Space2},
		Fits:    session.ReplyCommentFits,
		Save:    func(send bool) { st.saveQuote(ts, hub, send) },
		Cancel:  func() { st.quoteEdit.chip = nil; st.Input.Focus() },
		Dismiss: func() { st.saveQuote(ts, hub, false) },
	})
}
