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

func TestHideThinkingDropsThinkingFromTheTimeline(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	h.ActiveSessionID = "s"
	think := gateway.ContentPart{Type: "thinking", Thinking: "想"}
	h.TranscriptItems = []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "问"}}},
		{ID: "a1", Role: "assistant", Status: "complete", Timestamp: 2000, Content: []gateway.ContentPart{think, {Type: "toolCall", ToolCallID: "c1", ToolName: "bash"}}},
		{ID: "t1", Role: "tool", Status: "complete", ToolCallID: "c1", ToolName: "bash", Timestamp: 3000},
		{ID: "a2", Role: "assistant", Status: "complete", Timestamp: 4000, Content: []gateway.ContentPart{{Type: "text", Text: "一"}, think, {Type: "text", Text: "二"}}},
	}
	var tl Timeline
	shape := func() (steps, texts int) {
		rows, _ := tl.Sync(h, "zh")
		for _, r := range rows {
			for _, st := range r.Steps {
				if st.Kind == "thinking" {
					steps++
				}
			}
			if r.Role == "assistant" {
				texts++
			}
		}
		return steps, texts
	}
	for _, want := range []struct {
		hide  bool
		steps int
	}{{false, 2}, {true, 0}, {false, 2}} {
		h.SetHideThinkingBlock(want.hide)
		if steps, texts := shape(); steps != want.steps || texts != 2 {
			t.Fatalf("hide=%v: %d thinking steps, %d replies", want.hide, steps, texts)
		}
	}
}
