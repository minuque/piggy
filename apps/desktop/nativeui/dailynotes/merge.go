package dailynotes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui/richtext"
)

func paragraphs(t richtext.Text) []richtext.Paragraph {
	out := make([]richtext.Paragraph, 0, t.ParagraphCount())
	for _, p := range t.Paragraphs() {
		out = append(out, p)
	}
	return out
}

type runMark struct {
	bold, italic, underline, strikethrough, code, attached bool
	link, url, name                                        string
}

func markOf(a richtext.Attributes) runMark {
	m := runMark{
		bold:          a.Bold(),
		italic:        a.Italic,
		underline:     a.Underline,
		strikethrough: a.Strikethrough,
		code:          a.Code,
		link:          a.Link,
	}
	if a.Attachment != nil {
		m.attached, m.url, m.name = true, a.Attachment.URL, a.Attachment.Name
	}
	return m
}

type paragraphKey struct {
	style   richtext.ParagraphStyle
	content string
}

func keyOf(p richtext.Paragraph) paragraphKey {
	key := paragraphKey{style: p.Style}
	key.style.ID, key.style.Align = "", 0
	if len(p.Runs) == 1 && markOf(p.Runs[0].Attributes) == (runMark{}) {
		key.content = trimTrailing(p.Runs[0].Text)
		return key
	}
	var b strings.Builder
	var last runMark
	for _, r := range p.Runs {
		if r.Text == "" {
			continue
		}
		if m := markOf(r.Attributes); m != last {
			fmt.Fprintf(&b, "\x01%v\x01", m)
			last = m
		}
		b.WriteString(r.Text)
	}
	key.content = trimTrailing(b.String())
	return key
}

func trimTrailing(content string) string {
	if kept := strings.TrimRight(content, " "); kept != "" || content == "" {
		return kept
	}
	return " "
}

func keysOf(list []richtext.Paragraph) []paragraphKey {
	out := make([]paragraphKey, len(list))
	for i, p := range list {
		out[i] = keyOf(p)
	}
	return out
}

func isBlank(p richtext.Paragraph) bool {
	for _, r := range p.Runs {
		if r.Attributes.Attachment != nil || strings.TrimSpace(r.Text) != "" {
			return false
		}
	}
	return true
}

type span [2]int

type revision struct {
	text   richtext.Text
	list   []richtext.Paragraph
	lay    layout
	keys   []paragraphKey
	arrive span
	depart span
	now    span
}

func newRevision(t richtext.Text) revision {
	list := paragraphs(t)
	return revision{text: t, list: list, lay: layoutOf(list), keys: keysOf(list)}
}

func (r revision) next(t richtext.Text) revision {
	list := paragraphs(t)
	head, tail := commonEnds(r.list, list)
	keys := slices.Concat(r.keys[:head], keysOf(list[head:len(list)-tail]), r.keys[len(r.keys)-tail:])
	return revision{text: t, list: list, lay: layoutOf(list), keys: keys}
}

func sameParagraph(a, b richtext.Paragraph) bool {
	return a.Style == b.Style && slices.Equal(a.Runs, b.Runs)
}

func commonEnds(a, b []richtext.Paragraph) (head, tail int) {
	for head < len(a) && head < len(b) && sameParagraph(a[head], b[head]) {
		head++
	}
	for tail < len(a)-head && tail < len(b)-head && sameParagraph(a[len(a)-1-tail], b[len(b)-1-tail]) {
		tail++
	}
	return head, tail
}

func selectionOf(doc *richtext.Document) span {
	anchor, caret := doc.Selection()
	return span{anchor, caret}
}

func editHistory(doc *richtext.Document) (history []revision, current int) {
	now, ahead := selectionOf(doc), 0
	for ; doc.CanRedo(); ahead++ {
		doc.Redo()
	}
	var departs []span
	for doc.CanUndo() {
		doc.Undo()
		departs = append(departs, selectionOf(doc))
	}
	current = len(departs) - ahead
	history = []revision{newRevision(doc.Text())}
	for _, depart := range slices.Backward(departs) {
		last := &history[len(history)-1]
		last.depart = depart
		doc.Redo()
		r := last.next(doc.Text())
		r.arrive = selectionOf(doc)
		history = append(history, r)
	}
	history[current].now = now
	return history, current
}

func replayHistory(doc *richtext.Document, history []revision, current int) {
	doc.SetText(history[0].text)
	from, ahead := history[0], 0
	for i, r := range history[1:] {
		doc.SetSelection(history[i].depart[0], history[i].depart[1])
		before := doc.Version()
		doc.Edit(func(e *richtext.Edit) {
			advance(e, from, r)
			e.Select(r.arrive[0], r.arrive[1])
		})
		if doc.Version() != before && i >= current {
			ahead++
		}
		from = r
	}
	for range ahead {
		doc.Undo()
	}
	now := history[current].now
	doc.SetSelection(now[0], now[1])
}

type patch struct {
	at, end int
	with    []richtext.Paragraph
}

func keepBoth(base []paragraphKey, ours, theirs revision) (patches []patch, conflict bool) {
	for _, c := range rebase(base, ours.keys, theirs.keys) {
		p := patch{at: c.at, end: c.end}
		for i := c.from; i < c.to; i++ {
			if c.conflict && (isBlank(theirs.list[i]) || slices.Contains(ours.keys, theirs.keys[i])) {
				continue
			}
			p.with = append(p.with, theirs.list[i])
		}
		if c.conflict && len(p.with) == 0 {
			continue
		}
		conflict = conflict || c.conflict
		patches = append(patches, p)
	}
	return patches, conflict
}

func theirsFirst(base []paragraphKey, ours, theirs revision) []patch {
	list, keys := slices.Clone(theirs.list), slices.Clone(theirs.keys)
	for _, c := range slices.Backward(rebase(base, theirs.keys, ours.keys)) {
		if c.conflict {
			continue
		}
		list = slices.Replace(list, c.at, c.end, ours.list[c.from:c.to]...)
		keys = slices.Replace(keys, c.at, c.end, ours.keys[c.from:c.to]...)
	}
	var patches []patch
	for _, h := range diff(ours.keys, keys) {
		patches = append(patches, patch{at: h.a0, end: h.a1, with: list[h.b0:h.b1]})
	}
	return patches
}

func (r revision) patched(patches []patch) revision {
	if len(patches) == 0 {
		return r
	}
	doc := richtext.NewDocument(r.text)
	places := []*int{&r.arrive[0], &r.arrive[1], &r.depart[0], &r.depart[1], &r.now[0], &r.now[1]}
	list, lay := r.list, r.lay
	moved := make([]place, len(places))
	for i, at := range places {
		moved[i] = lay.placeOf(*at)
	}
	doc.Edit(func(e *richtext.Edit) {
		for _, p := range slices.Backward(patches) {
			for i := range moved {
				moved[i] = moved[i].moved(p.at, p.end, list[p.at:p.end], p.with)
			}
			list, lay = replaceParagraphs(e, list, lay, p.at, p.end, p.with)
		}
	})
	for i, at := range places {
		*at = lay.offsetOf(moved[i])
	}
	r.text, r.list, r.lay, r.keys = doc.Text(), list, lay, nil
	return r
}

func advance(e *richtext.Edit, from, to revision) {
	head, tail := commonEnds(from.list, to.list)
	replaceParagraphs(e, from.list, from.lay, head, len(from.list)-tail, to.list[head:len(to.list)-tail])
}

func mergeInto(doc *richtext.Document, base, theirs revision) (conflict bool) {
	if patches, _ := keepBoth(base.keys, base.next(doc.Text()), theirs); len(patches) == 0 {
		return false
	}
	typing := doc.TypingAttributes()
	history, current := editHistory(doc)
	saved := current
	for i := current; i >= 0; i-- {
		if slices.Equal(history[i].keys, base.keys) {
			saved = i
			break
		}
	}
	for i, r := range history {
		if i < saved {
			history[i] = r.patched(theirsFirst(base.keys, r, theirs))
			continue
		}
		patches, clash := keepBoth(base.keys, r, theirs)
		conflict = conflict || clash && i == current
		history[i] = r.patched(patches)
	}
	replayHistory(doc, history, current)
	if doc.TypingAttributes() != typing {
		doc.SetTypingAttributes(typing)
	}
	return conflict
}

type place struct {
	paragraph, rune int
}

func (l layout) placeOf(at int) place {
	i := l.paragraphAt(at)
	start, _ := l.bounds(i)
	return place{i, at - start}
}

func (l layout) offsetOf(p place) int {
	start, end := l.bounds(min(p.paragraph, len(l)-2))
	return min(start+p.rune, end)
}

func (p place) moved(at, end int, before, with []richtext.Paragraph) place {
	switch {
	case p.paragraph < at:
		return p
	case p.paragraph >= end:
		p.paragraph += len(with) - (end - at)
		return p
	case len(with) == 0:
		return place{at, 0}
	}
	i := p.paragraph - at
	if i >= len(with) {
		return place{at + len(with) - 1, runeLen(with[len(with)-1])}
	}
	was, now := []rune(textOf(before[i])), []rune(textOf(with[i]))
	tail := 0
	for tail < len(was)-p.rune && tail < len(now) && was[len(was)-1-tail] == now[len(now)-1-tail] {
		tail++
	}
	if tail == len(was)-p.rune && !slices.Equal(was[:min(p.rune, len(was))], now[:min(p.rune, len(now))]) {
		p.rune = len(now) - tail
	}
	return p
}

func textOf(p richtext.Paragraph) string {
	var b strings.Builder
	for _, r := range p.Runs {
		b.WriteString(r.Text)
	}
	return b.String()
}

func replaceParagraphs(e *richtext.Edit, list []richtext.Paragraph, lay layout, at, end int, with []richtext.Paragraph) ([]richtext.Paragraph, layout) {
	t, count := e.Text(), len(list)
	if at == end && len(with) == 0 {
		return list, lay
	}
	kept := with
	if at == 0 && end == count && len(with) == 0 {
		kept = []richtext.Paragraph{{}}
	}
	list = slices.Concat(list[:at], kept, list[end:])
	next := lay.spliced(at, end, kept)
	restyle := func(index int, want richtext.ParagraphStyle) {
		start, end := next.bounds(index)
		have := e.Text().ParagraphStyleAt(start)
		want.ID = have.ID
		if have != want {
			e.FormatParagraphs(start, end, func(p *richtext.ParagraphStyle) { *p = want })
		}
	}
	switch {
	case at < end && len(with) > 0:
		start, stop := lay.rangeOf(at, end)
		e.Replace(start, stop, richtext.TextOf(with...))
	case at < end && end < count:
		start, _ := lay.bounds(at)
		stop, _ := lay.bounds(end)
		style := t.ParagraphStyleAt(stop)
		e.Replace(start, stop, richtext.Text{})
		restyle(at, style)
	case at < end && at > 0:
		_, start := lay.bounds(at - 1)
		style := t.ParagraphStyleAt(start)
		e.Replace(start, t.Len(), richtext.Text{})
		restyle(at-1, style)
	case at < end:
		e.Replace(0, t.Len(), richtext.Text{})
		restyle(0, richtext.ParagraphStyle{})
	case at > 0:
		_, stop := lay.bounds(at - 1)
		style := t.ParagraphStyleAt(stop)
		e.Replace(stop, stop, richtext.TextOf(append([]richtext.Paragraph{{Style: style}}, with...)...))
		restyle(at-1, style)
	default:
		style := t.ParagraphStyleAt(0)
		e.Replace(0, 0, richtext.TextOf(append(slices.Clone(with), richtext.Paragraph{Style: style})...))
		restyle(len(with), style)
	}
	for i, p := range with {
		restyle(at+i, p.Style)
	}
	return list, next
}
