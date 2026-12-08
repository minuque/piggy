package composer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func DraftRanges(src string) []ui.TextRange {
	if src == "" {
		return nil
	}
	runeAt := make([]int, len(src)+1)
	n := 0
	for i := 0; i < len(src); {
		_, size := utf8.DecodeRuneInString(src[i:])
		for j := i; j < i+size; j++ {
			runeAt[j] = n
		}
		n++
		i += size
	}
	runeAt[len(src)] = n
	at := func(b int) int { return runeAt[max(0, min(b, len(src)))] }
	muted := s.Palette.TextMuted
	codeBg := s.Palette.Text.Alpha(0.07)

	var out []ui.TextRange
	add := func(start, end int, r ui.TextRange) {
		if end <= start {
			return
		}
		r.Start, r.End = at(start), at(end)
		out = append(out, r)
	}
	markers := func(start, end int, chars string) {
		open := start
		for open < end && strings.IndexByte(chars, src[open]) >= 0 {
			open++
		}
		close := end
		for close > open && strings.IndexByte(chars, src[close-1]) >= 0 {
			close--
		}
		add(start, open, ui.TextRange{Color: muted})
		add(close, end, ui.TextRange{Color: muted})
	}

	doc := parser.Parse(src)
	for i := 0; i < doc.Len(); i++ {
		b := doc.Block(i)
		switch b.Kind {
		case parser.Heading:
			add(b.Start, b.End, ui.TextRange{Weight: s.Weight(650)})
			hashes := b.Start
			for hashes < b.End && src[hashes] == '#' {
				hashes++
			}
			add(b.Start, hashes, ui.TextRange{Color: muted})
		case parser.CodeBlock:
			add(b.Start, b.End, ui.TextRange{Background: codeBg, Radius: 4})
			continue
		case parser.Quote:
			add(b.Start, b.End, ui.TextRange{Color: muted})
		}
		if b.Kind != parser.Paragraph && b.Kind != parser.Heading && b.Kind != parser.TableCell {
			continue
		}
		for _, in := range doc.Inlines(i) {
			switch in.Kind {
			case parser.Strong:
				add(in.Start, in.End, ui.TextRange{Weight: s.Weight(700)})
				markers(in.Start, in.End, "*_")
			case parser.Emphasis:
				markers(in.Start, in.End, "*_")
			case parser.Strikethrough:
				add(in.Start, in.End, ui.TextRange{Color: muted})
			case parser.Code:
				add(in.Start, in.End, ui.TextRange{Background: codeBg, Radius: 4})
				markers(in.Start, in.End, "`")
			case parser.Link:
				add(in.Start, in.End, ui.TextRange{Color: theme.Cyan})
			}
		}
	}

	start := -1
	for i, r := range src + " " {
		if !unicode.IsSpace(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			tok := src[start:i]
			if len(tok) > 1 && (tok[0] == '@' || tok[0] == '/' && !strings.Contains(tok[1:], "/")) {
				add(start, i, ui.TextRange{Color: theme.Cyan, Background: theme.CyanSubtle, Radius: 4})
			}
			start = -1
		}
	}
	return out
}
