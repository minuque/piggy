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

func TestTranscriptStateMergesNoticesChronologically(t *testing.T) {
	st := NewTranscriptState(gateway.SessionSnapshot{
		ID:       "s1",
		Phase:    "idle",
		Revision: 1,
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "first"}}},
			{ID: "a1", Role: "assistant", Timestamp: 3000, Content: []gateway.ContentPart{{Type: "text", Text: "reply"}}},
		},
		Notices: []gateway.TranscriptItem{
			{
				ID:        "n1",
				Role:      "system",
				Timestamp: 2000,
				Event:     &gateway.SystemEvent{Kind: "extension_notice", Level: "warning", Message: "插件提示"},
			},
			{
				ID:        "u1",
				Role:      "system",
				Timestamp: 1500,
				Event:     &gateway.SystemEvent{Kind: "extension_notice", Level: "warning", Message: "duplicate"},
			},
		},
	})
	items := st.Items()
	if len(items) != 3 {
		t.Fatalf("expected 3 merged items, got %d: %+v", len(items), items)
	}
	if items[0].ID != "u1" || items[1].ID != "n1" || items[2].ID != "a1" {
		t.Fatalf("unexpected chronological order: %q %q %q", items[0].ID, items[1].ID, items[2].ID)
	}
}

func TestBuildTimelineRowsSystemEventsAndMerge(t *testing.T) {
	items := []gateway.TranscriptItem{
		{
			ID:        "e1",
			Role:      "system",
			Timestamp: 1000,
			Event: &gateway.SystemEvent{
				Kind:     "model_change",
				Model:    &gateway.ModelRef{Provider: "anthropic", ID: "claude-4"},
				Previous: json.RawMessage(`{"provider":"openai","id":"gpt-5"}`),
			},
		},
		{
			ID:        "e2",
			Role:      "system",
			Timestamp: 1050,
			Event: &gateway.SystemEvent{
				Kind:          "thinking_level_change",
				ThinkingLevel: "high",
				Previous:      json.RawMessage(`"low"`),
			},
		},
		{
			ID:        "e3",
			Role:      "system",
			Timestamp: 2000,
			Event:     &gateway.SystemEvent{Kind: "compaction", TokensBefore: 48200, Summary: "压缩摘要内容"},
		},
		{
			ID:        "e4",
			Role:      "system",
			Timestamp: 2500,
			Event:     &gateway.SystemEvent{Kind: "branch_summary", Summary: "分支概要\n第二行"},
		},
		{
			ID:        "e5",
			Role:      "system",
			Timestamp: 3000,
			Event:     &gateway.SystemEvent{Kind: "compaction_failed", ErrorMessage: "rate limit exceeded"},
		},
		{
			ID:        "e6",
			Role:      "system",
			Timestamp: 3500,
			Event:     &gateway.SystemEvent{Kind: "extension_notice", Level: "error", Message: "扩展加载失败"},
		},
		{
			ID:        "e7",
			Role:      "system",
			Timestamp: 4000,
			Event: &gateway.SystemEvent{
				Kind:       "extension_message",
				CustomType: "git-status",
				Content: []gateway.ContentPart{
					{Type: "text", Text: "干净工作区"},
					{Type: "image", Data: "AAAA", MimeType: "image/png"},
				},
			},
		},
	}

	rows := BuildTimelineRows(items, nil, nil, nil, false)
	if len(rows) != 6 {
		t.Fatalf("expected 6 rows after merging model+thinking, got %d: %+v", len(rows), rows)
	}
	if rows[0].Role != "event" || rows[0].EventKind != "setting_change" || rows[0].EventDetail == "" {
		t.Fatalf("expected merged setting_change event, got %+v", rows[0])
	}
	if rows[1].Role != "event" || rows[1].EventKind != "compaction" || rows[1].EventDetail != "48.2k tokens" || rows[1].EventBody != "压缩摘要内容" {
		t.Fatalf("unexpected compaction row: %+v", rows[1])
	}
	if rows[2].Role != "event" || rows[2].EventKind != "branch_summary" || rows[2].EventDetail != "分支概要" {
		t.Fatalf("unexpected branch_summary row: %+v", rows[2])
	}
	if rows[3].Role != "event" || rows[3].EventLevel != "error" || rows[3].EventBody != "rate limit exceeded" {
		t.Fatalf("unexpected compaction_failed row: %+v", rows[3])
	}
	if rows[4].Role != "alert" || rows[4].EventLevel != "error" || rows[4].EventTitle != "扩展错误" {
		t.Fatalf("unexpected extension_notice row: %+v", rows[4])
	}
	if rows[5].Role != "extension" || rows[5].EventTitle != "git-status" || len(rows[5].Images) != 1 {
		t.Fatalf("unexpected extension_message row: %+v", rows[5])
	}
}

func TestBuildTimelineRowsRedactedThinkingAndToolImages(t *testing.T) {
	items := []gateway.TranscriptItem{
		{
			ID:        "a1",
			Role:      "assistant",
			Timestamp: 1000,
			Content: []gateway.ContentPart{
				{Type: "thinking", Redacted: true},
				{Type: "toolCall", ToolCallID: "tc-img", ToolName: "read", Input: json.RawMessage(`{"path":"shot.png"}`)},
			},
		},
		{
			ID:         "t1",
			Role:       "tool",
			ToolCallID: "tc-img",
			ToolName:   "read",
			Status:     "complete",
			Timestamp:  1200,
			Content: []gateway.ContentPart{
				{Type: "text", Text: "Read image file [image/png]"},
				{Type: "image", Data: "iVBORw0KGgo=", MimeType: "image/png"},
			},
		},
	}

	rows := BuildTimelineRows(items, nil, nil, nil, false)
	if len(rows) != 1 || rows[0].Role != "tools" || len(rows[0].Steps) != 2 {
		t.Fatalf("expected 1 tools row with 2 steps, got %+v", rows)
	}
	if rows[0].Steps[0].Kind != "thinking" || !rows[0].Steps[0].Redacted {
		t.Fatalf("expected redacted thinking step, got %+v", rows[0].Steps[0])
	}
	if rows[0].Steps[1].Tool == nil || len(rows[0].Steps[1].Tool.Images) != 1 {
		t.Fatalf("expected tool image attachment, got %+v", rows[0].Steps[1].Tool)
	}
}

func TestThinkingDurationFromCompletedAtAndSubSecondFormat(t *testing.T) {
	if got := FormatDurationShort(695); got != "<1s" {
		t.Fatalf("expected <1s for sub-second duration, got %q", got)
	}
	if got := FormatDurationShort(1000); got != "1s" {
		t.Fatalf("expected 1s for 1000ms, got %q", got)
	}

	items := []gateway.TranscriptItem{
		{
			ID:          "a1",
			Role:        "assistant",
			Status:      "complete",
			Timestamp:   1000,
			CompletedAt: 3500,
			Content: []gateway.ContentPart{
				{Type: "thinking", Thinking: "先整理思路"},
				{Type: "text", Text: "结论如下"},
			},
		},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, false)
	if len(rows) != 2 || rows[0].Role != "tools" {
		t.Fatalf("expected thinking row + assistant row, got %+v", rows)
	}
	if rows[0].ElapsedMs != 2500 {
		t.Fatalf("expected standalone thinking elapsed 2500ms, got %d", rows[0].ElapsedMs)
	}
	if rows[0].Steps[0].StartedAt != 1000 || rows[0].Steps[0].EndedAt != 3500 {
		t.Fatalf("unexpected thinking step timestamps: %+v", rows[0].Steps[0])
	}
}
