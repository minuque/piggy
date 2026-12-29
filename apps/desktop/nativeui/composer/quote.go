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
	quoteAscentEms = 0.85
)

type draftChip struct {
	ref    session.DraftChip
	bounds ui.Rect
	pencil ui.Rect
}

type quoteEdit struct {
	chip    *draftChip
	text    *ui.Signal[string]
	open    *ui.Signal[bool]
	at      *ui.Signal[ui.Point]
	pointer ui.Point
}

func newQuoteEdit() quoteEdit {
	return quoteEdit{text: ui.NewSignal(""), open: ui.NewSignal(false), at: ui.NewSignal(ui.Point{})}
}

func chipComment(ref session.DraftChip) (string, bool) {
	switch q := ref.(type) {
	case session.ReplyQuote:
		return q.Comment, true
	case session.CodeQuote:
		return q.Comment, true
	}
	return "", false
}

func withChipComment(ref session.DraftChip, comment string) (session.DraftChip, bool) {
	switch q := ref.(type) {
	case session.ReplyQuote:
		return session.NewReplyQuote(q.SessionID, q.EntryID, q.Quote, quotePreview(q.Quote), comment)
	case session.CodeQuote:
		return session.NewCodeQuote(q.Path, q.StartLine, q.EndLine, q.Text, q.DiffSide, comment)
	}
	return nil, false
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

func (st *State) chipAttributes(ref session.DraftChip) richtext.Attributes {
	size, family := float32(15), ""
	if st.Theme != nil {
		size, family = st.Theme.MarkdownSize.Peek(), st.Theme.BodyFont()
	}
	face := s.Of(s.Font(family), s.FontSize(size), s.SingleLine(true))
	label := ui.ShapeText(fitOneLine(ref.ChipLabel(), face, size*quoteLabelEms), face, 0)
	gap, icon := size*kit.RefGapEms, theme.InlineIconSize(size)
	glyph, width := chipIcon(ref), icon+gap+label.Width
	_, editable := chipComment(ref)
	if editable {
		width += gap + icon
	}
	chip := &draftChip{ref: ref}
	href := ref.Href()
	return richtext.Attributes{Link: href, Attachment: &richtext.Attachment{
		Name:   ref.ChipLabel(),
		URL:    href,
		Width:  width,
		Height: size * quoteAscentEms,
		Data:   chip,
		Draw: func(p *ui.Painter, r ui.Rect) {
			chip.bounds = r
			baseline := r.Y + r.H
			top := baseline - size*kit.RefMiddleEms - icon/2
			p.Icon(glyph, ui.Rect{X: r.X, Y: top, W: icon, H: icon}, theme.Cyan)
			p.Text(label, r.X+icon+gap, baseline-label.Lines[0].Baseline, theme.Cyan)
			if !editable {
				return
			}
			chip.pencil = ui.Rect{X: r.X + r.W - icon, Y: top, W: icon, H: icon}
			p.Icon(theme.StaticSVG("pencil"), chip.pencil, theme.Cyan)
		},
	}}
}

func chipIcon(ref session.DraftChip) *ui.SVG {
	switch q := ref.(type) {
	case session.FileChip:
		if q.IsDir() {
			return kit.RefIcon("dir", "")
		}
		return kit.RefIcon("file", q.Path)
	case session.LinkChip:
		return kit.RefIcon(q.Kind, "")
	case session.CodeQuote:
		return kit.RefIcon("code", "")
	case session.ReplyQuote:
		return kit.RefIcon("reply", "")
	}
	return kit.RefIcon("board", "")
}

func (st *State) plainText() bool {
	return st.shellBang != "" || !st.RichText.Peek()
}

func (st *State) Draft() string {
	text, chips := markChips(st.Doc.Text())
	if st.plainText() {
		return session.JoinDraftChips(st.shellBang+text.String(), chips)
	}
	return session.JoinDraftChips(text.Markdown(), chips)
}

func (st *State) draftText(draft string) richtext.Text {
	if st.shellBang != "" {
		return st.shellText(draft)
	}
	body, chips := session.SplitDraftChips(draft)
	if st.plainText() {
		return st.chipText(richtext.NewText(body), chips)
	}
	return st.chipText(richtext.ParseMarkdown(body), chips)
}

func (st *State) shellText(command string) richtext.Text {
	body, chips := session.SplitContextChips(command)
	return st.chipText(richtext.NewText(body), chips)
}

func (st *State) chipText(text richtext.Text, chips []session.DraftChip) richtext.Text {
	if len(chips) == 0 {
		return text
	}
	return mapRuns(text, func(run richtext.Run) []richtext.Run {
		var out []richtext.Run
		rest := run.Text
		for len(chips) > 0 {
			before, after, found := strings.Cut(rest, session.DraftChipMark)
			if !found {
				break
			}
			if before != "" {
				out = append(out, richtext.Run{Text: before, Attributes: run.Attributes})
			}
			out = append(out, richtext.Run{Text: string(richtext.ObjectReplacement), Attributes: st.chipAttributes(chips[0])})
			chips, rest = chips[1:], after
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

func attachedChip(a richtext.Attributes) (session.DraftChip, bool) {
	if a.Attachment == nil {
		return nil, false
	}
	return session.ParseDraftChip(a.Attachment.URL, a.Attachment.Name)
}

func markChips(text richtext.Text) (richtext.Text, []session.DraftChip) {
	if !strings.ContainsRune(text.String(), richtext.ObjectReplacement) {
		return text, nil
	}
	var chips []session.DraftChip
	marked := mapRuns(text, func(run richtext.Run) []richtext.Run {
		if ref, ok := attachedChip(run.Attributes); ok {
			chips = append(chips, ref)
			return []richtext.Run{{Text: session.DraftChipMark}}
		}
		return []richtext.Run{run}
	})
	return marked, chips
}

func (st *State) claimPastedChips() {
	text := st.Doc.Text()
	if !strings.ContainsRune(text.String(), richtext.ObjectReplacement) {
		return
	}
	seen := map[*draftChip]bool{}
	fresh := map[int]richtext.Attributes{}
	for at, run := range text.Runs(0, text.Len()) {
		ref, ok := attachedChip(run.Attributes)
		if !ok {
			continue
		}
		chip, _ := run.Attributes.Attachment.Data.(*draftChip)
		for i := range []rune(run.Text) {
			if chip == nil || seen[chip] {
				fresh[at+i] = st.chipAttributes(ref)
			}
			seen[chip] = true
		}
	}
	st.setAttributes(fresh)
}

func (st *State) typeOutsideChip(link string) {
	if _, ok := session.ParseDraftChip(link, ""); !ok {
		return
	}
	attrs := st.Doc.TypingAttributes()
	attrs.Link = ""
	st.Doc.SetTypingAttributes(attrs)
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

func (st *State) chipWidth() float32 {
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
	st.appendDraftToken(hub, session.DraftChipLink(q))
	hub.SaveActiveToBucket()
	return true
}

func (st *State) AppendChip(hub *session.Hub, chip session.DraftChip) {
	if st.Answering() {
		return
	}
	st.appendDraftToken(hub, session.DraftChipLink(chip))
	hub.SaveActiveToBucket()
}

func (st *State) AppendBoardReference(hub *session.Hub, sessionID, label, text string) {
	if q, ok := session.NewBoardQuote(sessionID, label, text); ok {
		st.appendDraftToken(hub, session.DraftChipLink(q))
	}
}

func (st *State) openLink(url string) {
	ref, ok := session.ParseDraftChip(url, "")
	if !ok {
		if ui.SafeToOpen(url) {
			ui.Current().OpenURL(url)
		}
		return
	}
	switch q := ref.(type) {
	case session.FileChip:
		if q.IsDir() {
			if st.OnOpenDir != nil {
				st.OnOpenDir(q.Path)
			}
			return
		}
		if st.OnOpenFile != nil {
			st.OnOpenFile(q.Path, 0)
		}
		return
	case session.BoardQuote:
		if st.OnOpenBoard != nil {
			st.OnOpenBoard()
		}
		return
	case session.LinkChip:
		return
	}
	text := st.Doc.Text()
	for _, run := range text.Runs(0, text.Len()) {
		if run.Attributes.Link != url || run.Attributes.Attachment == nil {
			continue
		}
		chip, ok := run.Attributes.Attachment.Data.(*draftChip)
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
	switch q := ref.(type) {
	case session.ReplyQuote:
		if st.OnOpenQuote != nil {
			st.OnOpenQuote(q)
		}
	case session.CodeQuote:
		if st.OnOpenCode != nil {
			st.OnOpenCode(q)
		}
	}
}

func (st *State) editQuote(chip *draftChip) {
	comment, ok := chipComment(chip.ref)
	if !ok {
		return
	}
	st.quoteEdit.chip = chip
	st.quoteEdit.text.Set(comment)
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
		quote, ok := withChipComment(chip.ref, st.quoteEdit.text.Peek())
		if !ok {
			return
		}
		st.setAttributes(map[int]richtext.Attributes{at: st.chipAttributes(quote)})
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
