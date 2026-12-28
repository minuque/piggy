package session

import (
	"net/url"
	"strings"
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
	return nil, false
}

func SplitDraftChips(text string) (string, []DraftChip) {
	var b strings.Builder
	var chips []DraftChip
	last := 0
	for _, loc := range reContextLink.FindAllStringSubmatchIndex(text, -1) {
		chip, ok := ParseDraftChip(text[loc[4]:loc[5]], text[loc[2]:loc[3]])
		if !ok {
			continue
		}
		b.WriteString(text[last:loc[0]])
		b.WriteString(DraftChipMark)
		chips = append(chips, chip)
		last = loc[1]
	}
	b.WriteString(text[last:])
	return b.String(), chips
}

func DraftChipLink(chip DraftChip) string {
	return "[" + chip.ChipLabel() + "](" + chip.Href() + ")"
}

func JoinDraftChips(text string, chips []DraftChip) string {
	for _, chip := range chips {
		text = strings.Replace(text, DraftChipMark, DraftChipLink(chip), 1)
	}
	return text
}
