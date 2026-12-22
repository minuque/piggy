package session

import (
	"net/url"
	"strings"
	"unicode/utf16"
)

const ReplyQuoteMark = "\U0010F8F0"

type ReplyQuote struct {
	SessionID string
	EntryID   string
	Quote     string
	Comment   string
	Label     string
}

func ReplyCommentFits(comment string) bool {
	return len(utf16.Encode([]rune(strings.TrimSpace(comment)))) <= replyCommentMax
}

func clipReplyQuote(quote string) string {
	units := utf16.Encode([]rune(strings.TrimSpace(quote)))
	if len(units) <= replyQuoteMax {
		return strings.TrimSpace(quote)
	}
	end := replyQuoteMax
	if utf16.IsSurrogate(rune(units[end-1])) && units[end-1] < 0xDC00 {
		end--
	}
	return strings.TrimSpace(string(utf16.Decode(units[:end])))
}

func NewReplyQuote(sessionID, entryID, quote, preview, comment string) (ReplyQuote, bool) {
	quote, comment = clipReplyQuote(quote), strings.TrimSpace(comment)
	if IsDraftSessionID(sessionID) || !reContextID.MatchString(sessionID) || !reContextID.MatchString(entryID) || quote == "" || !ReplyCommentFits(comment) {
		return ReplyQuote{}, false
	}
	label := comment
	if label == "" {
		label = preview
	}
	return ReplyQuote{SessionID: sessionID, EntryID: entryID, Quote: quote, Comment: comment, Label: makeReplyLabel(label)}, true
}

func (q ReplyQuote) Href() string {
	params := url.Values{"text": {q.Quote}}
	if q.Comment != "" {
		params.Set("comment", q.Comment)
	}
	return contextHrefPrefix + "reply/" + q.SessionID + "/" + q.EntryID + "?" + params.Encode()
}

func ParseReplyQuote(href, label string) (ReplyQuote, bool) {
	ref, ok := parseContextHref(href, label)
	if !ok || ref.kind != "reply" {
		return ReplyQuote{}, false
	}
	return ReplyQuote{SessionID: ref.sessionID, EntryID: ref.entryID, Quote: ref.text, Comment: ref.comment, Label: ref.label}, true
}

func SplitReplyQuotes(text string) (string, []ReplyQuote) {
	var b strings.Builder
	var quotes []ReplyQuote
	last := 0
	for _, loc := range reContextLink.FindAllStringSubmatchIndex(text, -1) {
		quote, ok := ParseReplyQuote(text[loc[4]:loc[5]], text[loc[2]:loc[3]])
		if !ok {
			continue
		}
		b.WriteString(text[last:loc[0]])
		b.WriteString(ReplyQuoteMark)
		quotes = append(quotes, quote)
		last = loc[1]
	}
	b.WriteString(text[last:])
	return b.String(), quotes
}

func JoinReplyQuotes(text string, quotes []ReplyQuote) string {
	for _, quote := range quotes {
		text = strings.Replace(text, ReplyQuoteMark, "["+quote.Label+"]("+quote.Href()+")", 1)
	}
	return text
}
