package session

import (
	"encoding/json"
	"testing"

	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
)

func TestTranscriptStateStreamingAndReplaces(t *testing.T) {
	st := NewTranscriptState(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 1})
	st.ApplyProgress(gateway.TranscriptProgress{
		Type: "item_started",
		Item: &gateway.TranscriptItem{
			ID:      "tmp-1",
			Role:    "assistant",
			Status:  "streaming",
			Content: []gateway.ContentPart{{Type: "text", Text: "你好"}},
		},
	})
	st.ApplyProgress(gateway.TranscriptProgress{
		Type:         "assistant_delta",
		MessageID:    "tmp-1",
		ContentIndex: 0,
		Kind:         "text",
		Delta:        "，世界",
	})
	items := st.Items()
	if len(items) != 1 || items[0].Content[0].Text != "你好，世界" {
		t.Fatalf("unexpected streaming items: %+v", items)
	}
	st.ApplyProgress(gateway.TranscriptProgress{
		Type:     "item_finished",
		Replaces: "tmp-1",
		Item: &gateway.TranscriptItem{
			ID:         "persisted-1",
			Role:       "assistant",
			Status:     "complete",
			StopReason: "stop",
			Content:    []gateway.ContentPart{{Type: "text", Text: "你好，世界"}},
		},
	})
	items = st.Items()
	if len(items) != 1 || items[0].ID != "persisted-1" || items[0].Status != "complete" {
		t.Fatalf("unexpected finished items: %+v", items)
	}
}

func TestBuildTimelineRowsGroupingAndAskRecord(t *testing.T) {
	items := []gateway.TranscriptItem{
		{
			ID:        "u1",
			Role:      "user",
			Timestamp: 1000,
			Content:   []gateway.ContentPart{{Type: "text", Text: "读取并修改"}},
		},
		{
			ID:        "a1",
			Role:      "assistant",
			Timestamp: 2000,
			Content: []gateway.ContentPart{
				{Type: "thinking", Thinking: "先读再改"},
				{Type: "toolCall", ToolCallID: "tc-1", ToolName: "read", Input: json.RawMessage(`{"path":"a.go"}`)},
				{Type: "toolCall", ToolCallID: "tc-2", ToolName: "edit", Input: json.RawMessage(`{"path":"a.go","oldText":"old","newText":"new1\nnew2"}`)},
			},
		},
		{
			ID:         "t1",
			Role:       "tool",
			ToolCallID: "tc-1",
			ToolName:   "read",
			Status:     "complete",
			Timestamp:  2500,
		},
		{
			ID:         "t2",
			Role:       "tool",
			ToolCallID: "tc-2",
			ToolName:   "edit",
			Status:     "complete",
			Timestamp:  3000,
		},
		{
			ID:        "a2",
			Role:      "assistant",
			Timestamp: 3500,
			Content:   []gateway.ContentPart{{Type: "text", Text: "已完成"}},
		},
		{
			ID:        "a3",
			Role:      "assistant",
			Timestamp: 3800,
			Content: []gateway.ContentPart{
				{
					Type:       "toolCall",
					ToolCallID: "tc-ask",
					ToolName:   "ask_user_question",
					Input:      json.RawMessage(`{"questions":[{"header":"确认","question":"是否继续？","options":[{"label":"继续"},{"label":"取消"}]}]}`),
				},
			},
		},
		{
			ID:         "t-ask",
			Role:       "tool",
			ToolCallID: "tc-ask",
			ToolName:   "ask_user_question",
			Status:     "complete",
			Timestamp:  3900,
			Details:    json.RawMessage(`{"answers":[{"questionIndex":0,"question":"是否继续？","kind":"choice","answer":"继续","selected":["继续"]}]}`),
		},
		{
			ID:        "u2",
			Role:      "user",
			Timestamp: 4000,
			Content:   []gateway.ContentPart{{Type: "text", Text: "确认：继续"}},
		},
	}

	rows := BuildTimelineRows(items, nil, nil, nil, false)
	if len(rows) != 4 {
		t.Fatalf("expected 4 rows (user, tools, assistant, ask), got %d: %+v", len(rows), rows)
	}
	if rows[0].Role != "user" || rows[1].Role != "tools" || rows[2].Role != "assistant" || rows[3].Role != "ask" {
		t.Fatalf("unexpected row roles: %q %q %q %q", rows[0].Role, rows[1].Role, rows[2].Role, rows[3].Role)
	}
	if rows[1].Added != 2 || rows[1].Removed != 1 || len(rows[1].Steps) != 3 {
		t.Fatalf("unexpected tool group metrics: added=%d removed=%d steps=%d", rows[1].Added, rows[1].Removed, len(rows[1].Steps))
	}
	if len(rows[3].AskLines) != 1 || rows[3].AskLines[0].Chosen != "继续" {
		t.Fatalf("unexpected ask record: %+v", rows[3].AskLines)
	}
}

func TestBuildTimelineRowsStreamingThinkingNoDuplicateStatus(t *testing.T) {
	thinkingOnly := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "分析问题"}}},
		{ID: "a1", Role: "assistant", Status: "streaming", Timestamp: 2000, Content: []gateway.ContentPart{{Type: "thinking", Thinking: "正在思考"}}},
	}
	rows := BuildTimelineRows(thinkingOnly, nil, nil, nil, true)
	if len(rows) != 2 || rows[1].Role != "tools" || !rows[1].Live || rows[1].RunningLabel != "正在思考…" {
		t.Fatalf("expected [user, live tools] without empty streaming assistant, got %+v", rows)
	}

	thinkingThenText := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "分析问题"}}},
		{
			ID:        "a1",
			Role:      "assistant",
			Status:    "streaming",
			Timestamp: 2000,
			Content: []gateway.ContentPart{
				{Type: "thinking", Thinking: "思考完毕"},
				{Type: "text", Text: "结论如下"},
			},
		},
	}
	rows = BuildTimelineRows(thinkingThenText, nil, nil, nil, true)
	if len(rows) != 3 || rows[1].Role != "tools" || rows[1].Live || rows[2].Role != "assistant" || !rows[2].Streaming {
		t.Fatalf("expected [user, settled tools, streaming assistant], got %+v", rows)
	}
}

func TestReadToolTargetIncludesOffsetRange(t *testing.T) {
	target, path := toolTarget("read", "read", json.RawMessage(`{"path":"g:/aicode/pig/README.md","offset":1,"limit":100}`))
	if target != "README.md (1-100)" || path != "g:/aicode/pig/README.md" {
		t.Fatalf("unexpected read target/path: %q / %q", target, path)
	}
	target, _ = toolTarget("read", "read", json.RawMessage(`{"path":"g:/aicode/pig/README.md","offset":51,"limit":50}`))
	if target != "README.md (51-100)" {
		t.Fatalf("unexpected offset+limit target: %q", target)
	}
	target, _ = toolTarget("read", "read", json.RawMessage(`{"path":"g:/aicode/pig/README.md","offset":20}`))
	if target != "README.md (20-)" {
		t.Fatalf("unexpected offset-only target: %q", target)
	}
	target, _ = toolTarget("read", "read", json.RawMessage(`{"path":"g:/aicode/pig/README.md"}`))
	if target != "README.md" {
		t.Fatalf("unexpected plain read target: %q", target)
	}
}
