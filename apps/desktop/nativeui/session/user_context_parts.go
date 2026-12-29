package session

import "strings"

type contextKindMeta struct {
	kind     string
	word     string
	partKind UserPartKind
}

var contextKinds = []contextKindMeta{
	{"code", "Code", UserPartCodeRef},
	{"commit", "Commit", UserPartCommitRef},
	{"session", "Session", UserPartSessionRef},
	{"terminal", "Terminal", UserPartTerminalRef},
	{"board", "Board", UserPartBoardRef},
	{"browser", "Browser", UserPartBrowserRef},
	{"reply", "Reply", UserPartReplyRef},
}

func contextRefToPart(ref contextRef) UserPart {
	partKind := UserPartReplyRef
	for _, meta := range contextKinds {
		if meta.kind == ref.kind {
			partKind = meta.partKind
			break
		}
	}
	part := UserPart{
		Kind:      partKind,
		SessionID: ref.sessionID,
		EntryID:   ref.entryID,
		Label:     ref.label,
		Quote:     ref.text,
		Comment:   ref.comment,
	}
	if ref.kind == "code" {
		part.URL = ref.code.Href()
	}
	return part
}

func contextKindForWord(word string) string {
	for _, meta := range contextKinds {
		if meta.word == word {
			return meta.kind
		}
	}
	return "reply"
}

func contextWordForPart(kind UserPartKind) (string, bool) {
	for _, meta := range contextKinds {
		if meta.partKind == kind {
			return meta.word, true
		}
	}
	return "", false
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
		expected := contextKindForWord(body[loc[2]:loc[3]])
		refID := body[loc[6]:loc[7]]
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
		if seg.Kind == UserPartText {
			if stripDangling {
				b.WriteString(reContextMarker.ReplaceAllString(seg.Text, "[$1: $2]"))
			} else {
				b.WriteString(seg.Text)
			}
			continue
		}
		if word, ok := contextWordForPart(seg.Kind); ok {
			b.WriteByte('[')
			b.WriteString(word)
			b.WriteString(": ")
			b.WriteString(markerLabel(seg.Label))
			b.WriteByte(']')
		}
	}
	return b.String()
}
