package session

import (
	"net/url"
	"strings"
)

func SessionContextLink(sessionID, title string) (label, href string, ok bool) {
	sid := strings.TrimSpace(sessionID)
	if !reContextID.MatchString(sid) {
		return "", "", false
	}
	return sanitizeContextLabel(title, "session"), contextHrefPrefix + "session/" + sid, true
}

func FormatTerminalContextRef(sessionID, terminalID, title, text string) string {
	sid := strings.TrimSpace(sessionID)
	tid := strings.TrimSpace(terminalID)
	if !reContextID.MatchString(sid) {
		sid = "draft"
	}
	if !reContextID.MatchString(tid) {
		tid = "term-1"
	}
	cleanTitle := sanitizeContextLabel(title, "terminal")
	quote := clipRunes(strings.TrimSpace(text), terminalQuoteMax)
	if quote == "" {
		return ""
	}
	q := url.Values{}
	q.Set("title", cleanTitle)
	q.Set("text", quote)
	return "[" + cleanTitle + "](" + contextHrefPrefix + "terminal/" + sid + "/" + tid + "?" + q.Encode() + ")"
}

func FormatBrowserContextRef(sessionID, tabID, pageURL, selector, summary string) string {
	sid := strings.TrimSpace(sessionID)
	tid := strings.TrimSpace(tabID)
	if !reContextID.MatchString(sid) {
		sid = "draft"
	}
	if !reContextID.MatchString(tid) {
		tid = "tab-1"
	}
	cleanSel := sanitizeContextLabel(selector, "element")
	quote := clipRunes(strings.TrimSpace(summary), browserQuoteMax)
	if quote == "" {
		return ""
	}
	q := url.Values{}
	q.Set("url", clipRunes(strings.TrimSpace(pageURL), 2000))
	q.Set("selector", cleanSel)
	q.Set("text", quote)
	return "[" + cleanSel + "](" + contextHrefPrefix + "browser/" + sid + "/" + tid + "?" + q.Encode() + ")"
}

func FormatBoardContextRef(sessionID, label, text string) string {
	ref, ok := boardContextRef(strings.TrimSpace(sessionID), label, clipRunes(strings.TrimSpace(text), boardQuoteMax))
	if !ok {
		return ""
	}
	q := url.Values{"text": {ref.text}}
	return "[" + ref.label + "](" + contextHrefPrefix + "board/" + ref.sessionID + "?" + q.Encode() + ")"
}
