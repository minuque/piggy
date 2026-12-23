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

func mergeInto(doc *richtext.Document, base, theirs richtext.Text) (conflict bool) {
	oursList, theirsList := paragraphs(doc.Text()), paragraphs(theirs)
	ours, incoming := keysOf(oursList), keysOf(theirsList)
	changes := rebase(keysOf(paragraphs(base)), ours, incoming)
	type patch struct {
		at, end int
		with    []richtext.Paragraph
	}
	var patches []patch
	for _, c := range changes {
		p := patch{at: c.at, end: c.end}
		for i := c.from; i < c.to; i++ {
			if c.conflict && (isBlank(theirsList[i]) || slices.Contains(ours, incoming[i])) {
				continue
			}
			p.with = append(p.with, theirsList[i])
		}
		if c.conflict && len(p.with) == 0 {
			continue
		}
		conflict = conflict || c.conflict
		patches = append(patches, p)
	}
	if len(patches) == 0 {
		return false
	}
	doc.BreakUndoCoalescing()
	doc.Edit(func(e *richtext.Edit) {
		anchor, caret := e.Selection()
		from, to := placeOf(e.Text(), anchor), placeOf(e.Text(), caret)
		for _, p := range slices.Backward(patches) {
			before := paragraphs(e.Text().Slice(rangeOf(e.Text(), p.at, p.end)))
			replaceParagraphs(e, p.at, p.end, p.with)
			from = from.moved(p.at, p.end, before, p.with)
			to = to.moved(p.at, p.end, before, p.with)
		}
		wantAnchor, wantCaret := from.offset(e.Text()), to.offset(e.Text())
		if a, c := e.Selection(); a != wantAnchor || c != wantCaret {
			e.Select(wantAnchor, wantCaret)
		}
	})
	doc.BreakUndoCoalescing()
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
