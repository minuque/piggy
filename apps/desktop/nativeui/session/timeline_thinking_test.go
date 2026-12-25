package session

import (
	"encoding/json"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestAbortedReplyDoesNotMarkTheNextTurnStopped(t *testing.T) {
	say := func(s string) []gateway.ContentPart { return []gateway.ContentPart{{Type: "text", Text: s}} }
	for _, status := range []string{"aborted", "error"} {
		rows := BuildTimelineRows([]gateway.TranscriptItem{
			{ID: "u1", Role: "user", Timestamp: 1000, Content: say("一")},
			{ID: "a1", Role: "assistant", Status: status, Timestamp: 2000, Content: say("说到一半")},
			{ID: "u2", Role: "user", Timestamp: 3000, Content: say("二")},
			{ID: "a2", Role: "assistant", Status: "complete", Timestamp: 4000, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: json.RawMessage(`{"command":"ls"}`)}}},
			{ID: "t1", Role: "tool", Status: "complete", ToolCallID: "c1", ToolName: "bash", Timestamp: 5000, Content: say("ok")},
		}, nil, nil, nil, false, false, false)
		tools := rows[len(rows)-1]
		if tools.Role != "tools" || tools.Aborted || tools.IsError {
			t.Fatalf("%s: next turn group = %+v", status, tools)
		}
	}
}
