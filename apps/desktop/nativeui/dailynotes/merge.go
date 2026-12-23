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

func paragraphKey(p richtext.Paragraph) string {
	st := p.Style
	st.ID, st.Align = "", 0
	var b strings.Builder
	fmt.Fprintf(&b, "%v\n", st)
	last := ""
	for _, r := range p.Runs {
		if r.Text == "" {
			continue
		}
		a := r.Attributes
		mark := fmt.Sprint(a.Bold(), a.Italic, a.Underline, a.Strikethrough, a.Code, a.Link)
		if a.Attachment != nil {
			mark += "\x00" + a.Attachment.URL + "\x00" + a.Attachment.Name
		}
		if mark != last {
			b.WriteString("\x01" + mark + "\x01")
			last = mark
		}
		b.WriteString(r.Text)
	}
	return strings.TrimRight(b.String(), " ")
}

func keysOf(list []richtext.Paragraph) []string {
	out := make([]string, len(list))
	for i, p := range list {
		out[i] = paragraphKey(p)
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
	keys   []string
	arrive span
	depart span
	now    span
}

func newRevision(t richtext.Text) revision {
	list := paragraphs(t)
	return revision{text: t, list: list, keys: keysOf(list)}
}

func (r revision) next(t richtext.Text) revision {
	list := paragraphs(t)
	head, tail := commonEnds(r.list, list)
	keys := slices.Concat(r.keys[:head], keysOf(list[head:len(list)-tail]), r.keys[len(r.keys)-tail:])
	return revision{text: t, list: list, keys: keys}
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
	list, ahead := paragraphs(doc.Text()), 0
	for i, r := range history[1:] {
		doc.SetSelection(history[i].depart[0], history[i].depart[1])
		before := doc.Version()
		doc.Edit(func(e *richtext.Edit) {
			advance(e, list, r.list)
			e.Select(r.arrive[0], r.arrive[1])
		})
		if doc.Version() != before && i >= current {
			ahead++
		}
		list = paragraphs(doc.Text())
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

func keepBoth(base []string, ours, theirs revision) (patches []patch, conflict bool) {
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

func theirsFirst(base []string, ours, theirs revision) []patch {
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
	doc.Edit(func(e *richtext.Edit) {
		moved := make([]place, len(places))
		for i, at := range places {
			moved[i] = placeOf(e.Text(), *at)
		}
		for _, p := range slices.Backward(patches) {
			before := paragraphs(e.Text().Slice(rangeOf(e.Text(), p.at, p.end)))
			replaceParagraphs(e, p.at, p.end, p.with)
			for i := range moved {
				moved[i] = moved[i].moved(p.at, p.end, before, p.with)
			}
		}
		for i, at := range places {
			*at = moved[i].offset(e.Text())
		}
	})
	r.text = doc.Text()
	r.list, r.keys = paragraphs(r.text), nil
	return r
}

func advance(e *richtext.Edit, from, to []richtext.Paragraph) {
	head, tail := commonEnds(from, to)
	if at, end := head, len(from)-tail; at < end || head < len(to)-tail {
		replaceParagraphs(e, at, end, to[head:len(to)-tail])
	}
}

func mergeInto(doc *richtext.Document, base, theirs richtext.Text) (conflict bool) {
	baseKeys, incoming := keysOf(paragraphs(base)), newRevision(theirs)
	if patches, _ := keepBoth(baseKeys, newRevision(doc.Text()), incoming); len(patches) == 0 {
		return false
	}
	typing := doc.TypingAttributes()
	history, current := editHistory(doc)
	saved := current
	for i := current; i >= 0; i-- {
		if slices.Equal(history[i].keys, baseKeys) {
			saved = i
			break
		}
	}
	for i, r := range history {
		if i < saved {
			history[i] = r.patched(theirsFirst(baseKeys, r, incoming))
			continue
		}
		patches, clash := keepBoth(baseKeys, r, incoming)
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

func placeOf(t richtext.Text, at int) place {
	i := paragraphAt(t, at)
	start, _ := bounds(t, i)
	return place{i, at - start}
}

func (p place) offset(t richtext.Text) int {
	start, end := bounds(t, min(p.paragraph, t.ParagraphCount()-1))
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

func runeLen(p richtext.Paragraph) int {
	return len([]rune(textOf(p)))
}

func paragraphAt(t richtext.Text, at int) int {
	index := -1
	for start := range t.Paragraphs() {
		if start > at {
			break
		}
		index++
	}
	return max(index, 0)
}

func bounds(t richtext.Text, index int) (start, end int) {
	i := 0
	for at := range t.Paragraphs() {
		if i == index {
			return t.ParagraphRange(at)
		}
		i++
	}
	return t.Len(), t.Len()
}

func rangeOf(t richtext.Text, at, end int) (int, int) {
	if at >= end {
		return 0, 0
	}
	start, _ := bounds(t, at)
	_, stop := bounds(t, end-1)
	return start, stop
}

func replaceParagraphs(e *richtext.Edit, at, end int, with []richtext.Paragraph) {
	t := e.Text()
	count := t.ParagraphCount()
	switch {
	case at < end && len(with) > 0:
		start, stop := rangeOf(t, at, end)
		e.Replace(start, stop, richtext.TextOf(with...))
	case at < end && end < count:
		start, _ := bounds(t, at)
		stop, _ := bounds(t, end)
		style := t.ParagraphStyleAt(stop)
		e.Replace(start, stop, richtext.Text{})
		setStyle(e, at, style)
	case at < end && at > 0:
		_, start := bounds(t, at-1)
		e.Replace(start, t.Len(), richtext.Text{})
	case at < end:
		e.Replace(0, t.Len(), richtext.Text{})
		setStyle(e, 0, richtext.ParagraphStyle{})
	case len(with) == 0:
		return
	case at > 0:
		_, stop := bounds(t, at-1)
		style := t.ParagraphStyleAt(stop)
		e.Replace(stop, stop, richtext.TextOf(append([]richtext.Paragraph{{Style: style}}, with...)...))
		setStyle(e, at-1, style)
	default:
		style := t.ParagraphStyleAt(0)
		e.Replace(0, 0, richtext.TextOf(append(slices.Clone(with), richtext.Paragraph{Style: style})...))
		setStyle(e, len(with), style)
	}
	for i, p := range with {
		setStyle(e, at+i, p.Style)
	}
}

func setStyle(e *richtext.Edit, index int, want richtext.ParagraphStyle) {
	start, end := bounds(e.Text(), index)
	have := e.Text().ParagraphStyleAt(start)
	want.ID = have.ID
	if have != want {
		e.FormatParagraphs(start, end, func(p *richtext.ParagraphStyle) { *p = want })
	}
}
