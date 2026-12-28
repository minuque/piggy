package session

import "strings"

func contextRefToPart(ref contextRef) UserPart {
	if ref.kind == "code" {
		return UserPart{Kind: UserPartCodeRef, Label: ref.label, Quote: ref.text, Comment: ref.comment, URL: ref.code.Href()}
	}
	if ref.kind == "commit" {
		return UserPart{Kind: UserPartCommitRef, EntryID: ref.entryID, Label: ref.label, Quote: ref.text}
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
		} else if kindWord == "Commit" {
			expected = "commit"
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
		case UserPartCommitRef:
			b.WriteString("[Commit: ")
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
