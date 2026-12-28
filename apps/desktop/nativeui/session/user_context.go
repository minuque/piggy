package session

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

type contextRef struct {
	kind      string
	sessionID string
	entryID   string
	text      string
	label     string
	comment   string
	code      CodeQuote
}

const (
	contextEnvelopeOpen  = "\n\n<piggy_context version=\"1\">\n"
	contextEnvelopeClose = "\n</piggy_context>"
	contextHrefPrefix    = "piggy-context://v1/"
	contextLabelMax      = 200
	replyQuoteMax        = 8000
	replyCommentMax      = 4000
	terminalQuoteMax     = 8000
	browserQuoteMax      = 8000
	boardQuoteMax        = 8000
	replyLabelMax        = 48
)

var (
	reContextID          = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)
	reContextEntry       = regexp.MustCompile(`<context kind="(session|reply|terminal|browser|board|code)" id="(ctx-\d+)">\n([\s\S]*?)\n</context>`)
	reContextMarker      = regexp.MustCompile(`\[(Session|Reply|Terminal|Browser|Board|Code): ([^\[\]\n]*); ref=(ctx-\d+)\]`)
	reContextLink        = regexp.MustCompile(`\[([^\[\]\n]{0,512})\]\((piggy-context://v1/[^\s)]+)\)`)
	reContextUnescape    = regexp.MustCompile(`(?i)&lt;(/?(?:piggy_context|context)\b)`)
	reImageNotesSuffix   = regexp.MustCompile(`(?:\A|\n\n)\[Image[ :][^\n]*\](?:\n\[Image[ :][^\n]*\])*\z`)
	reMentionBlockSuffix = regexp.MustCompile(`\n\n(?:<file name="[^"]*">[\s\S]*?</file>\n?)+\z`)
	reAttachedSuffix     = regexp.MustCompile(`(?:\A|\n\n)<attached_files>\n([\s\S]*?)\n</attached_files>\z`)
	reAttachedLine       = regexp.MustCompile(`^- (.+?) — (\S+) — \d+(?: — (.+))?$`)
	reSkillPrefix        = regexp.MustCompile(`\A<skill name="([^"]+)"[^>]*>[\s\S]*?</skill>(?:\n\n)?`)
	reWhitespace         = regexp.MustCompile(`\s+`)
)

func splitContextEnvelope(text string) (string, map[string]contextRef, bool) {
	if !strings.HasSuffix(text, contextEnvelopeClose) {
		return text, nil, false
	}
	openIdx := strings.LastIndex(text, contextEnvelopeOpen)
	if openIdx < 0 {
		return text, nil, false
	}
	body := text[:openIdx]
	envelope := text[openIdx+len(contextEnvelopeOpen) : len(text)-len(contextEnvelopeClose)]
	refs := make(map[string]contextRef)
	for _, m := range reContextEntry.FindAllStringSubmatch(envelope, -1) {
		if parsed, ok := parseEnvelopeEntry(m[1], m[3]); ok {
			refs[m[2]] = parsed
		}
	}
	return body, refs, true
}

func unescapeContextPayload(s string) string {
	return reContextUnescape.ReplaceAllString(s, "<$1")
}

func clipRunes(s string, maxLen int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	n := 0
	for i := range s {
		if n == maxLen {
			return s[:i]
		}
		n++
	}
	return s
}

func sanitizeContextLabel(label, fallback string) string {
	var b strings.Builder
	b.Grow(len(label))
	for _, r := range label {
		switch r {
		case '[', ']', '\\', '\r', '\n':
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	clean := strings.TrimSpace(reWhitespace.ReplaceAllString(b.String(), " "))
	if clean == "" {
		return fallback
	}
	return clipRunes(clean, contextLabelMax)
}

func makeReplyLabel(text string) string {
	preview := sanitizeContextLabel(text, "reply")
	if utf8.RuneCountInString(preview) > replyLabelMax {
		return clipRunes(preview, replyLabelMax) + "…"
	}
	return preview
}

func markerLabel(label string) string {
	repl := strings.NewReplacer(";", " ", "]", " ")
	return strings.TrimSpace(reWhitespace.ReplaceAllString(repl.Replace(label), " "))
}

func dedentTwoSpaces(lines []string) string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = strings.TrimPrefix(line, "  ")
	}
	return strings.Join(out, "\n")
}

func parseEnvelopeEntry(kind, body string) (contextRef, bool) {
	lines := strings.Split(body, "\n")
	if kind == "code" {
		code, ok := parseCodeEnvelope(lines)
		return codeContextRef(code), ok
	}
	if kind == "session" {
		var titleLine, idLine string
		for _, line := range lines {
			if titleLine == "" && strings.HasPrefix(line, "title: ") {
				titleLine = line
			}
			if idLine == "" && strings.HasPrefix(line, "sessionId: ") {
				idLine = line
			}
		}
		if titleLine == "" || idLine == "" {
			return contextRef{}, false
		}
		sid := strings.TrimSpace(strings.TrimPrefix(idLine, "sessionId: "))
		if !reContextID.MatchString(sid) {
			return contextRef{}, false
		}
		label := sanitizeContextLabel(unescapeContextPayload(strings.TrimPrefix(titleLine, "title: ")), "session")
		return contextRef{kind: "session", sessionID: sid, label: label}, true
	}

	if kind == "terminal" {
		var titleLine, sid, tid string
		outputIdx := -1
		for i, line := range lines {
			if titleLine == "" && strings.HasPrefix(line, "title: ") {
				titleLine = line
			}
			if sid == "" && strings.HasPrefix(line, "sessionId: ") {
				sid = strings.TrimSpace(strings.TrimPrefix(line, "sessionId: "))
			}
			if tid == "" && strings.HasPrefix(line, "terminalId: ") {
				tid = strings.TrimSpace(strings.TrimPrefix(line, "terminalId: "))
			}
			if outputIdx < 0 && line == "output:" {
				outputIdx = i
			}
		}
		tailIdx := len(lines) - 1
		if titleLine == "" || !reContextID.MatchString(sid) || !reContextID.MatchString(tid) || outputIdx < 0 || tailIdx <= outputIdx+1 {
			return contextRef{}, false
		}
		quoteText := unescapeContextPayload(dedentTwoSpaces(lines[outputIdx+1 : tailIdx]))
		if strings.TrimSpace(quoteText) == "" || utf8.RuneCountInString(quoteText) > terminalQuoteMax {
			return contextRef{}, false
		}
		label := sanitizeContextLabel(unescapeContextPayload(strings.TrimPrefix(titleLine, "title: ")), "terminal")
		return contextRef{kind: "terminal", sessionID: sid, entryID: tid, text: quoteText, label: label}, true
	}

	if kind == "browser" {
		var selectorLine, sid, tid string
		detailsIdx := -1
		for i, line := range lines {
			if selectorLine == "" && strings.HasPrefix(line, "selector: ") {
				selectorLine = line
			}
			if sid == "" && strings.HasPrefix(line, "sessionId: ") {
				sid = strings.TrimSpace(strings.TrimPrefix(line, "sessionId: "))
			}
			if tid == "" && strings.HasPrefix(line, "tabId: ") {
				tid = strings.TrimSpace(strings.TrimPrefix(line, "tabId: "))
			}
			if detailsIdx < 0 && line == "details:" {
				detailsIdx = i
			}
		}
		tailIdx := len(lines) - 1
		if selectorLine == "" || !reContextID.MatchString(sid) || !reContextID.MatchString(tid) || detailsIdx < 0 || tailIdx <= detailsIdx+1 {
			return contextRef{}, false
		}
		quoteText := unescapeContextPayload(dedentTwoSpaces(lines[detailsIdx+1 : tailIdx]))
		if strings.TrimSpace(quoteText) == "" || utf8.RuneCountInString(quoteText) > browserQuoteMax {
			return contextRef{}, false
		}
		label := sanitizeContextLabel(unescapeContextPayload(strings.TrimPrefix(selectorLine, "selector: ")), "element")
		return contextRef{kind: "browser", sessionID: sid, entryID: tid, text: quoteText, label: label}, true
	}

	if kind == "board" {
		var title, sid string
		start := -1
		for i, line := range lines {
			if v, ok := strings.CutPrefix(line, "title: "); ok && title == "" {
				title = v
			}
			if v, ok := strings.CutPrefix(line, "sessionId: "); ok && sid == "" {
				sid = strings.TrimSpace(v)
			}
			if line == "elements:" {
				start = i + 1
				break
			}
		}
		if start < 0 || start >= len(lines)-1 {
			return contextRef{}, false
		}
		text := unescapeContextPayload(dedentTwoSpaces(lines[start : len(lines)-1]))
		return boardContextRef(sid, unescapeContextPayload(title), text)
	}

	var sid, eid string
	quoteIdx := -1
	for i, line := range lines {
		if sid == "" && strings.HasPrefix(line, "sessionId: ") {
			sid = strings.TrimSpace(strings.TrimPrefix(line, "sessionId: "))
		}
		if eid == "" && strings.HasPrefix(line, "entryId: ") {
			eid = strings.TrimSpace(strings.TrimPrefix(line, "entryId: "))
		}
		if quoteIdx < 0 && line == "quote:" {
			quoteIdx = i
		}
	}
	if !reContextID.MatchString(sid) || !reContextID.MatchString(eid) || quoteIdx < 0 {
		return contextRef{}, false
	}
	tailIdx := len(lines) - 1
	if tailIdx <= quoteIdx+1 || !strings.HasPrefix(lines[tailIdx], "Read the full response with read_session(") {
		return contextRef{}, false
	}
	commentIdx := -1
	for i := quoteIdx + 1; i < len(lines); i++ {
		if lines[i] == "comment:" {
			commentIdx = i
			break
		}
	}
	if commentIdx != -1 && (commentIdx <= quoteIdx+1 || commentIdx >= tailIdx-1) {
		return contextRef{}, false
	}
	quoteEnd := tailIdx
	if commentIdx != -1 {
		quoteEnd = commentIdx
	}
	quoteText := unescapeContextPayload(dedentTwoSpaces(lines[quoteIdx+1 : quoteEnd]))
	if strings.TrimSpace(quoteText) == "" || utf8.RuneCountInString(quoteText) > replyQuoteMax {
		return contextRef{}, false
	}
	var comment string
	if commentIdx != -1 {
		comment = strings.TrimSpace(unescapeContextPayload(dedentTwoSpaces(lines[commentIdx+1 : tailIdx])))
		if comment == "" || utf8.RuneCountInString(comment) > replyCommentMax {
			return contextRef{}, false
		}
	}
	labelSrc := quoteText
	if comment != "" {
		labelSrc = comment
	}
	return contextRef{
		kind:      "reply",
		sessionID: sid,
		entryID:   eid,
		text:      quoteText,
		label:     makeReplyLabel(labelSrc),
		comment:   comment,
	}, true
}

func parseContextHref(href, label string) (contextRef, bool) {
	rest, ok := strings.CutPrefix(href, contextHrefPrefix)
	if !ok {
		return contextRef{}, false
	}
	pathPart, query, hasQuery := strings.Cut(rest, "?")
	if hasQuery && strings.Contains(query, "?") {
		return contextRef{}, false
	}
	if pathPart == "code" {
		code, ok := parseCodeQuery(query, label)
		return codeContextRef(code), ok && hasQuery
	}
	segs := strings.Split(pathPart, "/")
	if len(segs) < 2 || len(segs) > 3 {
		return contextRef{}, false
	}
	kind, sid, eid := segs[0], segs[1], ""
	if len(segs) == 3 {
		eid = segs[2]
	}
	if !reContextID.MatchString(sid) {
		return contextRef{}, false
	}
	if kind == "session" && eid == "" && !hasQuery {
		return contextRef{kind: "session", sessionID: sid, label: sanitizeContextLabel(label, "session")}, true
	}
	if kind == "board" && eid == "" && hasQuery {
		params, err := url.ParseQuery(query)
		if texts := params["text"]; err == nil && len(params) == 1 && len(texts) == 1 {
			return boardContextRef(sid, label, texts[0])
		}
		return contextRef{}, false
	}
	if kind == "terminal" && reContextID.MatchString(eid) && hasQuery {
		params, err := url.ParseQuery(query)
		if err != nil {
			return contextRef{}, false
		}
		titles := params["title"]
		texts := params["text"]
		if len(params) != 2 || len(titles) != 1 || len(texts) != 1 {
			return contextRef{}, false
		}
		quote := texts[0]
		if strings.TrimSpace(quote) == "" || utf8.RuneCountInString(quote) > terminalQuoteMax {
			return contextRef{}, false
		}
		cleanTitle := sanitizeContextLabel(titles[0], "terminal")
		return contextRef{
			kind:      "terminal",
			sessionID: sid,
			entryID:   eid,
			text:      quote,
			label:     sanitizeContextLabel(label, cleanTitle),
		}, true
	}
	if kind == "browser" && reContextID.MatchString(eid) && hasQuery {
		params, err := url.ParseQuery(query)
		if err != nil {
			return contextRef{}, false
		}
		urls := params["url"]
		selectors := params["selector"]
		texts := params["text"]
		if len(params) != 3 || len(urls) != 1 || len(selectors) != 1 || len(texts) != 1 {
			return contextRef{}, false
		}
		quote := texts[0]
		if strings.TrimSpace(selectors[0]) == "" || strings.TrimSpace(quote) == "" || utf8.RuneCountInString(quote) > browserQuoteMax {
			return contextRef{}, false
		}
		cleanSel := sanitizeContextLabel(selectors[0], "element")
		return contextRef{
			kind:      "browser",
			sessionID: sid,
			entryID:   eid,
			text:      quote,
			label:     sanitizeContextLabel(label, cleanSel),
		}, true
	}
	if kind != "reply" || !reContextID.MatchString(eid) || !hasQuery {
		return contextRef{}, false
	}
	params, err := url.ParseQuery(query)
	if err != nil {
		return contextRef{}, false
	}
	texts := params["text"]
	comments, hasComment := params["comment"]
	expected := 1
	if hasComment {
		expected = 2
	}
	if len(params) != expected || len(texts) != 1 || (hasComment && len(comments) != 1) {
		return contextRef{}, false
	}
	quote := texts[0]
	if strings.TrimSpace(quote) == "" || utf8.RuneCountInString(quote) > replyQuoteMax {
		return contextRef{}, false
	}
	comment := ""
	if hasComment {
		if utf8.RuneCountInString(comments[0]) > replyCommentMax {
			return contextRef{}, false
		}
		comment = strings.TrimSpace(comments[0])
	}
	return contextRef{
		kind:      "reply",
		sessionID: sid,
		entryID:   eid,
		text:      quote,
		label:     sanitizeContextLabel(label, "reply"),
		comment:   comment,
	}, true
}

func codeContextRef(code CodeQuote) contextRef {
	return contextRef{kind: "code", text: code.Text, label: code.Label, comment: code.Comment, code: code}
}

func boardContextRef(sessionID, label, text string) (contextRef, bool) {
	if !reContextID.MatchString(sessionID) || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > boardQuoteMax {
		return contextRef{}, false
	}
	return contextRef{kind: "board", sessionID: sessionID, text: text, label: sanitizeContextLabel(label, "board")}, true
}

func contextRefToPart(ref contextRef) UserPart {
	if ref.kind == "code" {
		return UserPart{Kind: UserPartCodeRef, Label: ref.label, Quote: ref.text, Comment: ref.comment, URL: ref.code.Href()}
	}
	if ref.kind == "session" {
		return UserPart{
			Kind:      UserPartSessionRef,
			SessionID: ref.sessionID,
			Label:     ref.label,
		}
	}
	if ref.kind == "terminal" {
		return UserPart{
			Kind:      UserPartTerminalRef,
			SessionID: ref.sessionID,
			EntryID:   ref.entryID,
			Label:     ref.label,
			Quote:     ref.text,
		}
	}
	if ref.kind == "board" {
		return UserPart{Kind: UserPartBoardRef, SessionID: ref.sessionID, Label: ref.label, Quote: ref.text}
	}
	if ref.kind == "browser" {
		return UserPart{
			Kind:      UserPartBrowserRef,
			SessionID: ref.sessionID,
			EntryID:   ref.entryID,
			Label:     ref.label,
			Quote:     ref.text,
		}
	}
	return UserPart{
		Kind:      UserPartReplyRef,
		SessionID: ref.sessionID,
		EntryID:   ref.entryID,
		Label:     ref.label,
		Quote:     ref.text,
		Comment:   ref.comment,
	}
}

func stripContextFreeBlocks(text string) (string, []AttachedFile) {
	s := reImageNotesSuffix.ReplaceAllString(text, "")
	s = reMentionBlockSuffix.ReplaceAllString(s, "")
	var files []AttachedFile
	if loc := reAttachedSuffix.FindStringSubmatchIndex(s); loc != nil {
		block := s[loc[2]:loc[3]]
		for _, line := range strings.Split(block, "\n") {
			if m := reAttachedLine.FindStringSubmatch(line); m != nil {
				files = append(files, AttachedFile{
					Name:     m[1],
					MimeType: m[2],
					Path:     m[3],
				})
			}
		}
		s = s[:loc[0]]
	}
	if loc := reSkillPrefix.FindStringSubmatchIndex(s); loc != nil {
		skillName := s[loc[2]:loc[3]]
		rest := s[loc[1]:]
		s = strings.TrimRight("/skill:"+skillName+" "+rest, " \t")
	}
	return s, files
}

func appendContextPart(out []UserPart, next UserPart) []UserPart {
	if next.Kind == UserPartText {
		if next.Text == "" {
			return out
		}
		if len(out) > 0 && out[len(out)-1].Kind == UserPartText {
			out[len(out)-1].Text += next.Text
			return out
		}
	}
	return append(out, next)
}

func splitInlineContextLinks(out []UserPart, text string) []UserPart {
	cursor := 0
	for _, loc := range reContextLink.FindAllStringSubmatchIndex(text, -1) {
		start, end := loc[0], loc[1]
		label := text[loc[2]:loc[3]]
		href := text[loc[4]:loc[5]]
		ref, ok := parseContextHref(href, label)
		if !ok {
			continue
		}
		if start > cursor {
			out = appendContextPart(out, UserPart{Kind: UserPartText, Text: text[cursor:start]})
		}
		out = appendContextPart(out, contextRefToPart(ref))
		cursor = end
	}
	if cursor < len(text) {
		out = appendContextPart(out, UserPart{Kind: UserPartText, Text: text[cursor:]})
	}
	return out
}

func splitContextSegments(body string, refs map[string]contextRef) []UserPart {
	var out []UserPart
	if len(refs) == 0 {
		return splitInlineContextLinks(out, body)
	}
	cursor := 0
	for _, loc := range reContextMarker.FindAllStringSubmatchIndex(body, -1) {
		start, end := loc[0], loc[1]
		kindWord := body[loc[2]:loc[3]]
		refID := body[loc[6]:loc[7]]
		expected := "reply"
		if kindWord == "Session" {
			expected = "session"
		} else if kindWord == "Terminal" {
			expected = "terminal"
		} else if kindWord == "Browser" {
			expected = "browser"
		} else if kindWord == "Board" {
			expected = "board"
		} else if kindWord == "Code" {
			expected = "code"
		}
		ref, ok := refs[refID]
		if !ok || ref.kind != expected {
			continue
		}
		if start > cursor {
			out = splitInlineContextLinks(out, body[cursor:start])
		}
		out = appendContextPart(out, contextRefToPart(ref))
		cursor = end
	}
	if cursor < len(body) {
		out = splitInlineContextLinks(out, body[cursor:])
	}
	return out
}

func formatContextDisplayText(clean string, refs map[string]contextRef, stripDangling bool) string {
	segs := splitContextSegments(clean, refs)
	var b strings.Builder
	for _, seg := range segs {
		switch seg.Kind {
		case UserPartText:
			if stripDangling {
				b.WriteString(reContextMarker.ReplaceAllString(seg.Text, "[$1: $2]"))
			} else {
				b.WriteString(seg.Text)
			}
		case UserPartSessionRef:
			b.WriteString("[Session: ")
			b.WriteString(markerLabel(seg.Label))
			b.WriteByte(']')
		case UserPartReplyRef:
			b.WriteString("[Reply: ")
			b.WriteString(markerLabel(seg.Label))
			b.WriteByte(']')
		case UserPartTerminalRef:
			b.WriteString("[Terminal: ")
			b.WriteString(markerLabel(seg.Label))
			b.WriteByte(']')
		case UserPartBoardRef:
			b.WriteString("[Board: ")
			b.WriteString(markerLabel(seg.Label))
			b.WriteByte(']')
		case UserPartCodeRef:
			b.WriteString("[Code: ")
			b.WriteString(markerLabel(seg.Label))
			b.WriteByte(']')
		case UserPartBrowserRef:
			b.WriteString("[Browser: ")
			b.WriteString(markerLabel(seg.Label))
			b.WriteByte(']')
		}
	}
	return b.String()
}
