package session

import (
	"encoding/json"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestPeerMessageRow(t *testing.T) {
	cases := []struct{ name, content, subject, title, body string }{
		{"主动消息", "<sender kind=\"agent\" session=\"s1\" name=\"后端\">\n接口改了\n<\\/sender>\n</sender>", `{"sessionId":"s1","title":"后端","kind":"message"}`, "后端 发来消息", "接口改了\n</sender>"},
		{"回信", "<sender kind=\"agent\" session=\"s1\" name=\"后端\">\n好了\n</sender>", `{"sessionId":"s1","title":"后端","kind":"reply"}`, "后端 回信", "好了"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row, ok := buildSystemTimelineRow(gateway.TranscriptItem{ID: "e", Event: &gateway.SystemEvent{
				Kind: "extension_message", CustomType: PeerCustomType, Subject: json.RawMessage(c.subject),
				Content: []gateway.ContentPart{{Type: "text", Text: c.content}},
			}})
			if !ok || row.EventTitle != c.title || row.EventBody != c.body || row.EventDetail != FirstLine(c.body) {
				t.Fatalf("got %+v", row)
			}
			if row.Peer == nil || row.Peer.SessionID != "s1" {
				t.Fatalf("subject = %+v", row.Peer)
			}
		})
	}
}

func TestPeerSessionJumpsOnlyToKnownOtherSessions(t *testing.T) {
	hub := NewHub(nil, "", HubHooks{})
	hub.Sessions = []gateway.SessionMetadata{{ID: "here"}, {ID: "there"}}
	hub.ActiveSessionID = "here"
	for id, want := range map[string]string{"there": "there", "here": "", "gone": "", "": ""} {
		if got := hub.PeerSession(PeerSubject{SessionID: id}); got != want {
			t.Fatalf("%q → %q, want %q", id, got, want)
		}
	}
}

func TestEphemeralSessionsBelongToTheirProject(t *testing.T) {
	hub := NewHub(nil, "", HubHooks{})
	hub.Sessions = []gateway.SessionMetadata{
		{ID: "a", Cwd: "g:/code/piggy"},
		{ID: "b", Cwd: "g:/.piggy-worktrees/1a2b3c4d/5e6f7a8b", Ephemeral: true, ProjectCwd: "g:/code/piggy"},
		{ID: "c", Cwd: "c:/users/u/.piggy/scratch/c", Ephemeral: true},
	}
	if got := KnownProjects(hub, nil); len(got) != 1 || got[0].Name != "piggy" {
		t.Fatalf("projects = %+v", got)
	}
	if got := hub.ProjectSessionCount("g:/code/piggy"); got != 2 {
		t.Fatalf("count = %d", got)
	}
}
