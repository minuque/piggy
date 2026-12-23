package session

import (
	"cmp"
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const PeerCustomType = "piggy.a2a"

type PeerSubject struct {
	SessionID string `json:"sessionId"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`
	As        string `json:"as"`
	Inbox     string `json:"inbox"`
	Count     *int   `json:"count"`
}

type peerInput struct {
	Session string `json:"session"`
	Message string `json:"message"`
}

var peerVerbs = map[string][2]func() string{
	"a2a_list":   {locales.ToolPeerListed, locales.ToolPeerListing},
	"a2a_send":   {locales.ToolPeerMessaged, locales.ToolPeerMessaging},
	"a2a_answer": {locales.ToolPeerAnswerRead, locales.ToolPeerAnswerReading},
	"a2a_stop":   {locales.ToolPeerStopped, locales.ToolPeerStopping},
	"a2a_inbox":  {locales.ToolPeerInboxChecked, locales.ToolPeerInboxChecking},
}

func PeerOf(entry *ToolCallEntry) (PeerSubject, bool) {
	if _, ok := peerVerbs[entry.ToolName]; !ok {
		return PeerSubject{}, false
	}
	var details struct {
		Subject PeerSubject `json:"subject"`
	}
	_ = json.Unmarshal(entry.Details, &details)
	subject := details.Subject
	if subject.SessionID == "" {
		var in peerInput
		_ = json.Unmarshal(entry.Input, &in)
		subject.SessionID = in.Session
	}
	return subject, true
}

func PeerInputText(entry *ToolCallEntry) string {
	var in peerInput
	_ = json.Unmarshal(entry.Input, &in)
	return strings.TrimSpace(in.Message)
}

func describePeerTool(entry *ToolCallEntry) *ToolCallEntry {
	subject, ok := PeerOf(entry)
	if !ok {
		return entry
	}
	verbs := peerVerbs[entry.ToolName]
	entry.Verb, entry.LiveVerb = verbs[0](), verbs[1]()
	if subject.As == "reply" {
		entry.Verb = locales.ToolPeerReplied()
	}
	entry.Target = peerTarget(entry, subject)
	return entry
}

func peerTarget(entry *ToolCallEntry, subject PeerSubject) string {
	switch {
	case entry.ToolName == "a2a_list" && subject.Count != nil:
		return locales.PeerCount(*subject.Count)
	case subject.Inbox == "replies":
		return locales.PeerInboxReplies()
	case subject.Inbox == "open":
		return locales.PeerInboxOpen()
	}
	var parts []string
	for _, part := range []string{subject.Title, FirstLine(PeerInputText(entry))} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " · ")
}

func describePeerMessage(row *TimelineRow, ev *gateway.SystemEvent) {
	var subject PeerSubject
	_ = json.Unmarshal(ev.Subject, &subject)
	title := locales.PeerMessage
	if subject.Kind == "reply" {
		title = locales.PeerReply
	}
	row.Role = "extension"
	row.EventTitle = title(cmp.Or(subject.Title, locales.PeerUntitled()))
	row.EventBody = senderBody(JoinTextParts(ev.Content))
	row.EventDetail = FirstLine(row.EventBody)
	row.Peer = &subject
}

func (h *Hub) PeerSession(subject PeerSubject) string {
	if subject.SessionID == "" || subject.SessionID == h.ActiveSessionID {
		return ""
	}
	if _, ok := h.SessionByID(subject.SessionID); !ok {
		return ""
	}
	return subject.SessionID
}
