package transcript

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/markdown/parser"
)

const quoteAnchor = "piggy-quote"

type quoteMark struct {
	entryID string
	quote   string
	before  string
}

type sourceSpan struct{ start, end int }

func sourceLetters(src string) (string, []sourceSpan) {
	var b strings.Builder
	var at []sourceSpan
	for i, r := range src {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		b.WriteRune(r)
		for range utf8.RuneLen(r) {
			at = append(at, sourceSpan{i, i + utf8.RuneLen(r)})
		}
	}
	return b.String(), at
}

func locateQuote(src string, m quoteMark) (sourceSpan, bool) {
	quote, _ := sourceLetters(m.quote)
	if quote == "" {
		return sourceSpan{}, false
	}
	before, _ := sourceLetters(m.before)
	letters, at := sourceLetters(src)
	i := strings.Index(letters, before+quote)
	if i >= 0 {
		i += len(before)
	} else if i = strings.Index(letters, quote); i < 0 {
		return sourceSpan{}, false
	}
	return sourceSpan{at[i].start, at[i+len(quote)-1].end}, true
}

func quoteRuns(d *parser.Document, span sourceSpan) []sourceSpan {
	var runs []sourceSpan
	for i := range d.Len() {
		switch d.Block(i).Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
		default:
			continue
		}
		run := sourceSpan{-1, -1}
		inl := d.Inlines(i)
		for k := 0; k < len(inl); k = max(inl[k].Next, k+1) {
			start, end := inl[k].Start, inl[k].End
			if inl[k].Kind == parser.Text {
				start, end = max(start, span.start), min(end, span.end)
			}
			if start >= end || end <= span.start || start >= span.end {
				continue
			}
			if run.start < 0 {
				run.start = start
			}
			run.end = end
		}
		if run.start >= 0 {
			runs = append(runs, run)
		}
	}
	return runs
}

func markQuote(d *parser.Document, src string, m quoteMark) string {
	span, ok := locateQuote(src, m)
	if !ok {
		return src
	}
	d.Set(src)
	runs := quoteRuns(d, span)
	slices.SortFunc(runs, func(a, b sourceSpan) int { return a.start - b.start })
	var b strings.Builder
	last := 0
	for _, run := range runs {
		b.WriteString(src[last:run.start] + "<mark>" + src[run.start:run.end] + "</mark>")
		last = run.end
	}
	b.WriteString(src[last:])
	return b.String()
}

func (s *State) markedSource(slot *RowSlot) func() string {
	doc := parser.New(parser.Default)
	return fileLinkedSource(func() string {
		src, m := slot.Text.Get(), s.quoteMark.Get()
		if item := slot.Row.Peek().Item; m.quote == "" || item == nil || item.ID != m.entryID {
			return src
		}
		return markQuote(doc, src, m)
	})
}

func (s *State) quoteBlock(d *parser.Document, name string) int {
	if name != quoteAnchor {
		return -1
	}
	at := strings.Index(d.Source(), "<mark>")
	if at < 0 {
		span, ok := locateQuote(d.Source(), s.quoteMark.Peek())
		if !ok {
			return -1
		}
		at = span.start
	}
	found := -1
	for i := 1; i < d.Len(); i++ {
		if b := d.Block(i); b.Start <= at && at < b.End {
			found = i
		}
	}
	return found
}
