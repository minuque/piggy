package session

import (
	"net/url"
	"strings"
	"unicode/utf16"
)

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
