package session

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

const DraftChipMark = "\U0010F8F0"

type DraftChip interface {
	Href() string
	ChipLabel() string
}

type BoardQuote struct {
	SessionID string
	Label     string
	Text      string
}

func NewBoardQuote(sessionID, label, text string) (BoardQuote, bool) {
	ref, ok := boardContextRef(strings.TrimSpace(sessionID), label, clipRunes(strings.TrimSpace(text), boardQuoteMax))
	return BoardQuote{SessionID: ref.sessionID, Label: ref.label, Text: ref.text}, ok
}

func (q BoardQuote) Href() string {
	return contextHrefPrefix + "board/" + q.SessionID + "?" + url.Values{"text": {q.Text}}.Encode()
}

func (q BoardQuote) ChipLabel() string { return q.Label }

func (q ReplyQuote) ChipLabel() string { return q.Label }

func ParseDraftChip(href, label string) (DraftChip, bool) {
	if escaped, ok := strings.CutPrefix(href, fileChipPrefix); ok {
		p, err := url.PathUnescape(escaped)
		return FileChip{Path: p}, err == nil && p != ""
	}
	ref, ok := parseContextHref(href, label)
	if !ok {
		return nil, false
	}
	switch ref.kind {
	case "code":
		return ref.code, true
	case "reply":
		return ReplyQuote{SessionID: ref.sessionID, EntryID: ref.entryID, Quote: ref.text, Comment: ref.comment, Label: ref.label}, true
	case "board":
		return BoardQuote{SessionID: ref.sessionID, Label: ref.label, Text: ref.text}, true
	}
	return LinkChip{Kind: ref.kind, Label: ref.label, URL: href}, true
}

func SplitDraftChips(text string) (string, []DraftChip) {
	return splitChips(text, draftMentions(text))
}

func SplitContextChips(text string) (string, []DraftChip) {
	return splitChips(text, nil)
}

func splitChips(text string, mentions []draftMention) (string, []DraftChip) {
	var b strings.Builder
	var chips []DraftChip
	last := 0
	put := func(start, end int, chip DraftChip) {
		b.WriteString(text[last:start])
		b.WriteString(DraftChipMark)
		chips = append(chips, chip)
		last = end
	}
	for _, loc := range reContextLink.FindAllStringSubmatchIndex(text, -1) {
		chip, ok := ParseDraftChip(text[loc[4]:loc[5]], text[loc[2]:loc[3]])
		if !ok {
			continue
		}
		for len(mentions) > 0 && mentions[0].end <= loc[0] {
			put(mentions[0].start, mentions[0].end, mentions[0].chip)
			mentions = mentions[1:]
		}
		for len(mentions) > 0 && mentions[0].start < loc[1] {
			mentions = mentions[1:]
		}
		put(loc[0], loc[1], chip)
	}
	for _, m := range mentions {
		put(m.start, m.end, m.chip)
	}
	b.WriteString(text[last:])
	return b.String(), chips
}

func DraftChipLink(chip DraftChip) string {
	if file, ok := chip.(FileChip); ok {
		return file.token()
	}
	return "[" + chip.ChipLabel() + "](" + chip.Href() + ")"
}

func JoinDraftChips(text string, chips []DraftChip) string {
	if len(chips) == 0 {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	rest := text
	for _, chip := range chips {
		before, after, found := strings.Cut(rest, DraftChipMark)
		if !found {
			break
		}
		b.WriteString(before)
		link := DraftChipLink(chip)
		if _, isFile := chip.(FileChip); isFile {
			if written := b.String(); written != "" {
				if r, _ := utf8.DecodeLastRuneInString(written); !unicode.IsSpace(r) {
					b.WriteByte(' ')
				}
			}
			b.WriteString(link)
			if after != "" {
				if r, _ := utf8.DecodeRuneInString(after); !unicode.IsSpace(r) {
					b.WriteByte(' ')
				}
			}
		} else {
			b.WriteString(link)
		}
		rest = after
	}
	b.WriteString(rest)
	return b.String()
}
