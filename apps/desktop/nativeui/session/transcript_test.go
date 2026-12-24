package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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

func userTextCount(items []gateway.TranscriptItem, text string) int {
	n := 0
	for _, it := range items {
		if it.Role == "user" && len(it.Content) > 0 && it.Content[0].Text == text {
			n++
		}
	}
	return n
}

func TestTranscriptStateUserMessageShowsOnce(t *testing.T) {
	user := func(id string) *gateway.TranscriptItem {
		return &gateway.TranscriptItem{ID: id, Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "清理"}}}
	}

	steered := NewTranscriptState(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 1})
	steered.ApplySnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 2, Queue: []gateway.QueuedMessage{{ID: "q1", Kind: "steer", Text: "清理"}}})
	steered.ApplySnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 3})
	steered.ApplyProgress(gateway.TranscriptProgress{Type: "item_started", Item: user("m5")})
	if n := userTextCount(steered.Items(), "清理"); n != 1 {
		t.Fatalf("steered message shows %d times", n)
	}

	reloaded := NewTranscriptState(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 1})
	reloaded.ApplyProgress(gateway.TranscriptProgress{Type: "item_started", Item: user("m1")})
	reloaded.ApplyProgress(gateway.TranscriptProgress{Type: "item_finished", Replaces: "m1", Item: user("entry-1")})
	reloaded.SetHistory([]gateway.TranscriptItem{*user("entry-1")})
	reloaded.ApplySnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle", Revision: 2})
	if n := userTextCount(reloaded.Items(), "清理"); n != 1 {
		t.Fatalf("reloaded message shows %d times", n)
	}
}

func TestQueueTimelineRowsNumberFollowUpsAfterSteers(t *testing.T) {
	rows := QueueTimelineRows([]gateway.QueuedMessage{
		{ID: "s", Kind: "steer", Text: "先别改协议"},
		{ID: "a", Kind: "follow_up", Text: "一"},
		{ID: "b", Kind: "follow_up", Text: "二", Held: true},
	})
	got := make([]string, 0, len(rows))
	for _, r := range rows {
		got = append(got, fmt.Sprintf("%s:%s:%d/%d", r.ID, r.Role, r.QueueIndex, r.QueueCount))
	}
	want := []string{"queued:s:queued:0/2", "queued:a:queued:1/2", "queued:b:queued:2/2"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	moved := rows[2]
	moved.QueueIndex = 1
	if SameQueuedRow(rows[2], moved) {
		t.Fatal("a moved row must re-render")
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
			Details:    json.RawMessage(`{"answers":[{"questionIndex":0,"question":"是否继续？","kind":"option","answer":"继续"}]}`),
		},
		{
			ID:        "u2",
			Role:      "user",
			Timestamp: 4000,
			Content:   []gateway.ContentPart{{Type: "text", Text: "确认：继续"}},
		},
	}

	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
	if len(rows) != 5 {
		t.Fatalf("expected 5 rows (user, tools, assistant, ask tool, ask), got %d: %+v", len(rows), rows)
	}
	if rows[0].Role != "user" || rows[1].Role != "tools" || rows[2].Role != "assistant" || rows[3].Role != "tools" || rows[4].Role != "ask" {
		t.Fatalf("unexpected row roles: %q %q %q %q %q", rows[0].Role, rows[1].Role, rows[2].Role, rows[3].Role, rows[4].Role)
	}
	if rows[1].Added != 2 || rows[1].Removed != 1 || len(rows[1].Steps) != 3 {
		t.Fatalf("unexpected tool group metrics: added=%d removed=%d steps=%d", rows[1].Added, rows[1].Removed, len(rows[1].Steps))
	}
	if ask := rows[3].Steps; len(ask) != 1 || ask[0].Tool == nil || ask[0].Tool.ToolName != gateway.AskToolName {
		t.Fatalf("ask call should show as a plain tool row, got %+v", ask)
	}
	if len(rows[4].AskLines) != 1 || !slices.Equal(rows[4].AskLines[0].Picked, []string{"继续"}) {
		t.Fatalf("unexpected ask record: %+v", rows[4].AskLines)
	}
}

func TestBuildTimelineRowsStreamingThinkingNoDuplicateStatus(t *testing.T) {
	thinkingOnly := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "分析问题"}}},
		{ID: "a1", Role: "assistant", Status: "streaming", Timestamp: 2000, Content: []gateway.ContentPart{{Type: "thinking", Thinking: "正在思考"}}},
	}
	rows := BuildTimelineRows(thinkingOnly, nil, nil, nil, true, false, false)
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
	rows = BuildTimelineRows(thinkingThenText, nil, nil, nil, true, false, false)
	if len(rows) != 3 || rows[1].Role != "tools" || rows[1].Live || rows[2].Role != "assistant" || !rows[2].Streaming {
		t.Fatalf("expected [user, settled tools, streaming assistant], got %+v", rows)
	}
}

func TestBuildTimelineRowsSettlesOrphanToolCalls(t *testing.T) {
	bash := json.RawMessage(`{"command":"pnpm check:touched"}`)
	items := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "跑检查"}}},
		{ID: "a1", Role: "assistant", Timestamp: 2000, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: bash}}},
		{ID: "u2", Role: "user", Timestamp: 9000, Content: []gateway.ContentPart{{Type: "text", Text: "继续"}}},
		{ID: "a2", Role: "assistant", Status: "streaming", Timestamp: 9500, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c2", ToolName: "bash", Input: bash}}},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, true, false, false)
	if len(rows) != 4 || rows[1].Live || rows[1].Steps[0].Tool.Running || !rows[3].Live || !rows[3].Steps[0].Tool.Running {
		t.Fatalf("expected settled orphan group and live current group, got %+v", rows)
	}
	if !strings.HasPrefix(rows[1].SummaryLabel, "已中断") || strings.HasPrefix(rows[3].SummaryLabel, "已中断") {
		t.Fatalf("expected only the orphan group marked interrupted, got %q / %q", rows[1].SummaryLabel, rows[3].SummaryLabel)
	}
	rows = BuildTimelineRows(items, nil, nil, nil, false, false, false)
	if rows[3].Live || rows[3].Steps[0].Tool.Running || !strings.HasPrefix(rows[3].SummaryLabel, "已中断") {
		t.Fatalf("expected idle dangling call marked interrupted, got %+v", rows[3])
	}
	rows = BuildTimelineRows(items, nil, nil, nil, false, true, false)
	if !strings.HasPrefix(rows[1].SummaryLabel, "已中断") || strings.HasPrefix(rows[3].SummaryLabel, "已中断") {
		t.Fatalf("expected external unfinished turn left unmarked, got %q / %q", rows[1].SummaryLabel, rows[3].SummaryLabel)
	}
}

func TestBuildTimelineRowsKeepsLiveTurnUnmarked(t *testing.T) {
	bash := json.RawMessage(`{"command":"pnpm check:touched"}`)
	items := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "跑检查"}}},
		{ID: "a1", Role: "assistant", Timestamp: 2000, Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: bash}}},
		{ID: "a2", Role: "assistant", Status: "streaming", Timestamp: 3000, Content: []gateway.ContentPart{{Type: "text", Text: "检查还在跑"}}},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, true, false, false)
	if len(rows) != 3 || rows[1].Role != "tools" || strings.HasPrefix(rows[1].SummaryLabel, "已中断") {
		t.Fatalf("expected live turn group left unmarked, got %+v", rows)
	}
	rows = BuildTimelineRows(items, nil, nil, nil, false, false, false)
	if !strings.HasPrefix(rows[1].SummaryLabel, "已中断") {
		t.Fatalf("expected settled turn group marked interrupted, got %q", rows[1].SummaryLabel)
	}
}

func TestFormatDurationShortHours(t *testing.T) {
	cases := map[int64]string{
		59_000:                        "59s",
		60_000:                        "1m",
		(19*60 + 59) * 1000:           "19m59s",
		3_600_000:                     "1h",
		(3600 + 60) * 1000:            "1h1m",
		(19*3600 + 59*60 + 59) * 1000: "19h59m59s",
	}
	for ms, want := range cases {
		if got := FormatDurationShort(ms); got != want {
			t.Errorf("FormatDurationShort(%d) = %q, want %q", ms, got, want)
		}
	}
}

func TestBuildTimelineRowsMarksLastAssistantInTurn(t *testing.T) {
	items := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Timestamp: 1000, Content: []gateway.ContentPart{{Type: "text", Text: "问题一"}}},
		{
			ID:        "a1",
			Role:      "assistant",
			Timestamp: 2000,
			Content: []gateway.ContentPart{
				{Type: "text", Text: "中间说明"},
				{Type: "toolCall", ToolCallID: "c1", ToolName: "read", Input: json.RawMessage(`{"path":"README.md"}`)},
			},
		},
		{ID: "t1", Role: "tool", ToolCallID: "c1", ToolName: "read", Timestamp: 3000, Content: []gateway.ContentPart{{Type: "text", Text: "文件内容"}}},
		{ID: "a2", Role: "assistant", Timestamp: 4000, Content: []gateway.ContentPart{{Type: "text", Text: "最终答复"}}},
		{ID: "u2", Role: "user", Timestamp: 5000, Content: []gateway.ContentPart{{Type: "text", Text: "问题二"}}},
		{ID: "a3", Role: "assistant", Timestamp: 6000, Content: []gateway.ContentPart{{Type: "text", Text: "第二轮答复"}}},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
	byText := map[string]bool{}
	for _, r := range rows {
		if r.Role == "assistant" {
			byText[r.Text] = r.LastInTurn
		}
	}
	if byText["中间说明"] {
		t.Errorf("mid-turn assistant segment must not be marked last in turn: %+v", rows)
	}
	if !byText["最终答复"] || !byText["第二轮答复"] {
		t.Errorf("final assistant segment of each turn must be marked: %+v", rows)
	}
}

func TestReadToolTargetIncludesOffsetRange(t *testing.T) {
	target, path := toolTarget("read", json.RawMessage(`{"path":"g:/aicode/piggy/README.md","offset":1,"limit":100}`))
	if target != "README.md (1-100)" || path != "g:/aicode/piggy/README.md" {
		t.Fatalf("unexpected read target/path: %q / %q", target, path)
	}
	target, _ = toolTarget("read", json.RawMessage(`{"path":"g:/aicode/piggy/README.md","offset":51,"limit":50}`))
	if target != "README.md (51-100)" {
		t.Fatalf("unexpected offset+limit target: %q", target)
	}
	target, _ = toolTarget("read", json.RawMessage(`{"path":"g:/aicode/piggy/README.md","offset":20}`))
	if target != "README.md (20-)" {
		t.Fatalf("unexpected offset-only target: %q", target)
	}
	target, _ = toolTarget("read", json.RawMessage(`{"path":"g:/aicode/piggy/README.md"}`))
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
			Timestamp: 3800,
			Event:     &gateway.SystemEvent{Kind: "extension_notice", Level: "info", Message: "已重命名会话 · 自动标题"},
		},
		{
			ID:        "e8",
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

	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
	if len(rows) != 7 {
		t.Fatalf("expected 7 rows after merging model+thinking, got %d: %+v", len(rows), rows)
	}
	if rows[0].Role != "event" || rows[0].EventKind != "setting_change" || rows[0].EventDetail == "" {
		t.Fatalf("expected merged setting_change event, got %+v", rows[0])
	}
	if rows[0].ModelSwitch == nil ||
		rows[0].ModelSwitch.From.Model == nil || rows[0].ModelSwitch.From.Model.Provider != "openai" || rows[0].ModelSwitch.From.Model.ID != "gpt-5" ||
		rows[0].ModelSwitch.To.Model == nil || rows[0].ModelSwitch.To.Model.Provider != "anthropic" || rows[0].ModelSwitch.To.Model.ID != "claude-4" ||
		rows[0].ModelSwitch.From.ThinkingLevel != "low" || rows[0].ModelSwitch.To.ThinkingLevel != "high" {
		t.Fatalf("unexpected merged ModelSwitch: %+v", rows[0].ModelSwitch)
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
	if rows[5].Role != "extension" || rows[5].EventLevel != "info" || rows[5].EventTitle != "扩展通知" || rows[5].EventDetail != "已重命名会话 · 自动标题" {
		t.Fatalf("unexpected info extension_notice row: %+v", rows[5])
	}
	if rows[6].Role != "extension" || rows[6].EventTitle != "git-status" || len(rows[6].Images) != 1 {
		t.Fatalf("unexpected extension_message row: %+v", rows[6])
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

	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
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
	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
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

func TestParseUserMessageRichPartsAndStripping(t *testing.T) {
	raw := "<skill name=\"review\" location=\"/s\">full skill body</skill>\n\n" +
		"请看 @apps/desktop/main.go 和 @\"docs/my guide.md\" 以及 @apps/desktop/nativeui ，" +
		"保留 `@not/mention` 原文，参考 https://github.com/egoist/mygo/pull/42. " +
		"[Session: 历史讨论; ref=ctx-1] [Reply: 引用片段; ref=ctx-2] " +
		"同时查看 report.pdf\n\n" +
		"<attached_files>\n- report.pdf — application/pdf — 1024 — /tmp/report.pdf\n- extra.csv — text/csv — 512 — /tmp/extra.csv\n</attached_files>\n\n" +
		"<file name=\"apps/desktop/main.go\">package main\n</file>\n\n" +
		"[Image #1: 800x600]\n\n" +
		"<piggy_context version=\"1\">\n" +
		"<context kind=\"session\" id=\"ctx-1\">\n" +
		"title: 历史讨论\n" +
		"sessionId: sess-prev\n" +
		"The user attached this session as reference material.\n" +
		"</context>\n" +
		"<context kind=\"reply\" id=\"ctx-2\">\n" +
		"The user is replying to this excerpt.\n" +
		"sessionId: sess-cur\n" +
		"entryId: a-10\n" +
		"quote:\n" +
		"  这是被引用的原文内容\n" +
		"comment:\n" +
		"  帮我展开说明这点\n" +
		"Read the full response with read_session({\"sessionId\":\"sess-cur\",\"entryId\":\"a-10\"}).\n" +
		"</context>\n" +
		"</piggy_context>"

	parsed := ParseUserMessage(raw, 0)
	if parsed.LikelyOverflow {
		t.Fatalf("short message should not likely overflow")
	}
	if len(parsed.ExtraFiles) != 1 || parsed.ExtraFiles[0].Name != "extra.csv" {
		t.Fatalf("expected 1 unmatched extra file extra.csv, got %+v", parsed.ExtraFiles)
	}
	if parsed.CopyText == "" ||
		len(parsed.Parts) == 0 ||
		containsAny(parsed.CopyText, "<file name=", "<attached_files>", "<piggy_context", "[Image #1:") {
		t.Fatalf("expansion blocks should be stripped from CopyText: %q", parsed.CopyText)
	}

	var hasCmd, hasFileMention, hasQuotedMention, hasDirMention, hasLink, hasSession, hasReply, hasAttachment, hasCodeText bool
	for _, p := range parsed.Parts {
		switch p.Kind {
		case UserPartCommand:
			if p.Skill && p.Label == "skill:review" {
				hasCmd = true
			}
		case UserPartMention:
			if p.Path == "apps/desktop/main.go" && p.Label == "main.go" && !p.IsDir {
				hasFileMention = true
			}
			if p.Path == "docs/my guide.md" && p.Label == "my guide.md" && !p.IsDir {
				hasQuotedMention = true
			}
			if p.Path == "apps/desktop/nativeui" && p.Label == "nativeui" && p.IsDir {
				hasDirMention = true
			}
		case UserPartLink:
			if p.URL == "https://github.com/egoist/mygo/pull/42" && p.Label == "egoist/mygo#42" && p.Site == "github" {
				hasLink = true
			}
		case UserPartSessionRef:
			if p.SessionID == "sess-prev" && p.Label == "历史讨论" {
				hasSession = true
			}
		case UserPartReplyRef:
			if p.SessionID == "sess-cur" && p.EntryID == "a-10" && p.Quote == "这是被引用的原文内容" && p.Comment == "帮我展开说明这点" {
				hasReply = true
			}
		case UserPartAttachment:
			if p.Label == "report.pdf" && p.Path == "/tmp/report.pdf" {
				hasAttachment = true
			}
		case UserPartText:
			if containsAny(p.Text, "`@not/mention`") {
				hasCodeText = true
			}
		}
	}
	if !hasCmd || !hasFileMention || !hasQuotedMention || !hasDirMention || !hasLink || !hasSession || !hasReply || !hasAttachment || !hasCodeText {
		t.Fatalf("missing expected user parts: cmd=%v file=%v quoted=%v dir=%v link=%v session=%v reply=%v att=%v code=%v parts=%+v",
			hasCmd, hasFileMention, hasQuotedMention, hasDirMention, hasLink, hasSession, hasReply, hasAttachment, hasCodeText, parsed.Parts)
	}

	var longLines string
	for i := 0; i < 15; i++ {
		if i > 0 {
			longLines += "\n"
		}
		longLines += "line"
	}
	if !ParseUserMessage(longLines, 0).LikelyOverflow {
		t.Fatalf("expected 15-line message to trigger LikelyOverflow")
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if len(sub) > 0 && indexString(s, sub) >= 0 {
			return true
		}
	}
	return false
}

func indexString(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

type stubCreateClient struct {
	gateway.GatewayClient
	mu             sync.Mutex
	onEarlyEvent   func(gateway.SessionSnapshot)
	detached       []string
	attached       []string
	external       bool
	promptAttempts int
	modelAttempts  int
	pageAttempts   int
	syncAttempts   int
	failNotAttach  bool
	promptErr      error
	requestIDs     []string
	promptName     string
	calls          []string
}

func (c *stubCreateClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *stubCreateClient) OnDisconnect(func(error)) {}

func (c *stubCreateClient) WatchSession(context.Context, string) error { return nil }

func (c *stubCreateClient) UnwatchSession(context.Context, string) error { return nil }

func (c *stubCreateClient) DetachSession(_ context.Context, sessionID string) error {
	c.mu.Lock()
	c.detached = append(c.detached, sessionID)
	c.mu.Unlock()
	return nil
}

func (c *stubCreateClient) CreateSession(_ context.Context, cwd string) (*gateway.SessionSnapshot, error) {
	snap := gateway.SessionSnapshot{
		ID:        "sess-new",
		Cwd:       cwd,
		Phase:     "idle",
		Attached:  true,
		CreatedAt: 5000,
		UpdatedAt: 5000,
		Model:     gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision:  1,
	}
	if c.onEarlyEvent != nil {
		c.onEarlyEvent(snap)
	}
	return &snap, nil
}

func (c *stubCreateClient) AttachSession(_ context.Context, sessionID, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.attached = append(c.attached, sessionID)
	locked := c.external
	c.failNotAttach = false
	c.mu.Unlock()
	if locked {
		return nil, &gateway.ProtocolError{Code: gateway.CodeSessionLocked, Message: "unfinished turn elsewhere"}
	}
	return &gateway.SessionSnapshot{
		ID:       sessionID,
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 2,
	}, nil
}

func (c *stubCreateClient) Prompt(_ context.Context, sessionID, message, _, requestID string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.promptAttempts++
	c.calls = append(c.calls, "prompt")
	c.requestIDs = append(c.requestIDs, requestID)
	fail := c.failNotAttach
	promptErr := c.promptErr
	c.mu.Unlock()
	if promptErr != nil {
		return nil, promptErr
	}
	if fail {
		return nil, errors.New("invalid_request: Connection is not attached to session " + sessionID)
	}
	return &gateway.SessionSnapshot{
		ID:       sessionID,
		Name:     c.promptName,
		Phase:    "turn",
		Attached: true,
		Revision: 3,
	}, nil
}

func (c *stubCreateClient) SetModel(_ context.Context, sessionID string, model gateway.ModelRef) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.modelAttempts++
	c.calls = append(c.calls, "model:"+model.ID)
	fail := c.failNotAttach
	c.mu.Unlock()
	if fail {
		return nil, errors.New("invalid_request: Connection is not attached to session " + sessionID)
	}
	return &gateway.SessionSnapshot{
		ID:       sessionID,
		Phase:    "idle",
		Attached: true,
		Model:    model,
		Revision: 4,
	}, nil
}

func (c *stubCreateClient) SyncHistory(context.Context, string, string) error {
	c.mu.Lock()
	c.syncAttempts++
	c.mu.Unlock()
	return nil
}

func (c *stubCreateClient) TranscriptPage(_ context.Context, _, _, _ string) (*gateway.TranscriptPageResponse, error) {
	c.mu.Lock()
	c.pageAttempts++
	c.mu.Unlock()
	return &gateway.TranscriptPageResponse{Unchanged: true}, nil
}

func (c *stubCreateClient) WorkspaceCommands(_ context.Context, _, _ string) (*gateway.WorkspaceCommandsResponse, error) {
	return &gateway.WorkspaceCommandsResponse{}, nil
}

func (c *stubCreateClient) ContextUsage(_ context.Context, _ string) (*gateway.ContextUsageEstimate, error) {
	return nil, nil
}

func (c *stubCreateClient) ContextPreview(_ context.Context, _ string) (*gateway.ContextUsagePreview, error) {
	return nil, nil
}

func TestCreateSessionDoesNotDetachOnEarlySnapshotAndRetriesOnNotAttached(t *testing.T) {
	var notices []string
	var mu sync.Mutex
	doneCreate := make(chan struct{}, 4)

	stub := &stubCreateClient{}
	hub := NewHub(stub, "/repo/piggy", HubHooks{
		RunUI: func(fn func()) {
			mu.Lock()
			defer mu.Unlock()
			fn()
		},
		OnActiveChange: func(id string, _ bool) {
			if id == "sess-new" {
				select {
				case doneCreate <- struct{}{}:
				default:
				}
			}
		},
		OnNotice: func(_, text string) {
			notices = append(notices, text)
		},
	})
	hub.Connected = true
	hub.ActiveSessionID = "sess-old"
	oldBucket := hub.Bucket("sess-old")
	oldBucket.Attached = true
	stub.onEarlyEvent = func(snap gateway.SessionSnapshot) {
		hub.RunUI(func() {
			hub.ApplySessionSnapshot(snap)
		})
	}

	hub.CreateSession("/repo/piggy")
	select {
	case <-doneCreate:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for CreateSession")
	}
	time.Sleep(30 * time.Millisecond)

	mu.Lock()
	active := hub.ActiveSessionID
	newAttached := hub.Bucket("sess-new").Attached
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{{ID: "sess-old", Cwd: "/repo/piggy", UpdatedAt: 1000}},
	})
	hasNewAfterStale := false
	for _, s := range hub.Sessions {
		if s.ID == "sess-new" {
			hasNewAfterStale = true
		}
	}
	mu.Unlock()

	if active != "sess-new" || !newAttached {
		t.Fatalf("expected active sess-new attached, got active=%q attached=%v", active, newAttached)
	}
	if !hasNewAfterStale {
		t.Fatalf("expected active attached new session to survive stale server_snapshot")
	}
	stub.mu.Lock()
	for _, id := range stub.detached {
		if id == "sess-new" {
			stub.mu.Unlock()
			t.Fatalf("newly created session sess-new must never be detached on early snapshot")
		}
	}
	stub.failNotAttach = true
	stub.mu.Unlock()

	mu.Lock()
	hub.SetModel(gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"})
	mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		ok := stub.modelAttempts >= 2
		stub.mu.Unlock()
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	gotModelAttempts := stub.modelAttempts
	stub.failNotAttach = true
	stub.mu.Unlock()
	if gotModelAttempts != 2 {
		t.Fatalf("expected SetModel to auto-reattach and retry once, got %d attempts", gotModelAttempts)
	}
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		ok := stub.syncAttempts >= 1
		stub.mu.Unlock()
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	gotSyncAttempts := stub.syncAttempts
	stub.mu.Unlock()
	if gotSyncAttempts < 1 {
		t.Fatalf("expected SetModel to refresh transcript history for the switch divider")
	}

	mu.Lock()
	hub.SubmitText("hello")
	mu.Unlock()

	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		ok := stub.promptAttempts >= 2
		stub.mu.Unlock()
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	gotPromptAttempts := stub.promptAttempts
	stub.mu.Unlock()
	if gotPromptAttempts != 2 {
		t.Fatalf("expected Prompt to auto-reattach and retry once, got %d attempts", gotPromptAttempts)
	}
	mu.Lock()
	gotNotices := len(notices)
	mu.Unlock()
	if gotNotices != 0 {
		t.Fatalf("expected zero error notices after transparent reattach, got %v", notices)
	}
}

func TestDraftModelPickedBeforeCreateAppliesBeforeFirstPrompt(t *testing.T) {
	var mu sync.Mutex
	stub := &stubCreateClient{}
	hub := NewHub(stub, "/repo/piggy", HubHooks{
		RunUI: func(fn func()) {
			mu.Lock()
			defer mu.Unlock()
			fn()
		},
	})
	hub.Connected = true
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Models:       []gateway.ModelMetadata{{Provider: "openai", ID: "gpt-5"}, {Provider: "anthropic", ID: "claude-sonnet-4"}},
		DefaultModel: &gateway.DefaultModelView{Provider: "openai", ID: "gpt-5", ThinkingLevel: "high"},
	})
	draftID := hub.OpenDraftSession("/repo/piggy")
	hub.ActiveSessionID = draftID

	if model, thinking, ok := hub.ActiveModel(); !ok || model.ID != "gpt-5" || thinking != "high" {
		t.Fatalf("expected draft to show default model and thinking, got %+v %q ok=%v", model, thinking, ok)
	}
	hub.SetModel(gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"})
	if model, _, _ := hub.ActiveModel(); model.ID != "claude-sonnet-4" {
		t.Fatalf("expected draft to show picked model, got %+v", model)
	}

	mu.Lock()
	hub.SubmitText("hello")
	mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		n := stub.promptAttempts
		stub.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	calls := slices.Clone(stub.calls)
	stub.mu.Unlock()
	if !slices.Equal(calls, []string{"model:claude-sonnet-4", "prompt"}) {
		t.Fatalf("expected picked model applied before first prompt, got %v", calls)
	}
}

func TestSubmitEchoLifecycle(t *testing.T) {
	var mu sync.Mutex
	stub := &stubCreateClient{}
	hub := NewHub(stub, "/repo/piggy", HubHooks{
		RunUI: func(fn func()) {
			mu.Lock()
			defer mu.Unlock()
			fn()
		},
	})
	hub.Connected = true
	hub.ActiveSessionID = "sess-echo"

	mu.Lock()
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "sess-echo",
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 1,
	})
	hub.SubmitText("hello")
	echoNow := len(hub.TranscriptItems) == 1 && hub.TranscriptItems[0].Role == "user"
	mu.Unlock()
	if !echoNow {
		t.Fatalf("expected optimistic echo right after submit, got %+v", hub.TranscriptItems)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		n := stub.promptAttempts
		stub.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	mu.Lock()
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "sess-echo",
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 4,
		Queue:    []gateway.QueuedMessage{{ID: "q1", Kind: "follow_up", Text: "hello"}},
	})
	mu.Unlock()
	mu.Lock()
	queuedEchoes := len(hub.PeekBucket("sess-echo").PendingEchoes)
	mu.Unlock()
	if queuedEchoes != 0 {
		t.Fatalf("expected echo to yield to queued ghost, got %d echoes", queuedEchoes)
	}

	mu.Lock()
	hub.ApplySessionProgress("sess-echo", gateway.TranscriptProgress{
		Type: "item_started",
		Item: &gateway.TranscriptItem{
			ID:      "real-1",
			Role:    "user",
			Content: []gateway.ContentPart{{Type: "text", Text: "hello"}},
		},
	})
	mu.Unlock()
	mu.Lock()
	gotReal := false
	for _, it := range hub.TranscriptItems {
		if it.ID == "real-1" {
			gotReal = true
		}
	}
	mu.Unlock()
	if !gotReal {
		t.Fatalf("expected real user item after progress, got %+v", hub.TranscriptItems)
	}

	stub.mu.Lock()
	stub.promptErr = errors.New("busy: Session is busy")
	stub.mu.Unlock()
	mu.Lock()
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "sess-echo",
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 5,
	})
	hub.SubmitText("world")
	mu.Unlock()
	deadline = time.Now().Add(2 * time.Second)
	restored := false
	for time.Now().Before(deadline) {
		mu.Lock()
		restored = hub.Draft == "world"
		mu.Unlock()
		if restored {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !restored {
		mu.Lock()
		draft := hub.Draft
		mu.Unlock()
		t.Fatalf("expected draft restored after send failure, got %q", draft)
	}
}

func TestExternalSessionIsFollowedUntilItSettles(t *testing.T) {
	var mu sync.Mutex
	locked := func(fn func()) {
		mu.Lock()
		defer mu.Unlock()
		fn()
	}
	stub := &stubCreateClient{external: true}
	hub := NewHub(stub, "/repo/piggy", HubHooks{RunUI: locked})
	hub.Connected = true
	hub.ActiveSessionID = "ext"
	waitFor := func(label string, done func() bool) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			ok := false
			locked(func() { ok = done() })
			if ok {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("timed out: %s", label)
	}

	locked(func() {
		hub.reattachAfterHistory("ext")
	})
	waitFor("follow", func() bool { return hub.ActiveExternalTurn() && hub.WatchedSessionID == "ext" })

	stub.mu.Lock()
	stub.external = false
	stub.mu.Unlock()
	locked(func() {
		hub.Bucket("ext").ExternalTurn = false
		hub.reattachAfterHistory("ext")
	})
	waitFor("attach", func() bool { return hub.Bucket("ext").Attached })
}

func TestReleasedSessionStopsAndRestoresQueuedDraft(t *testing.T) {
	hub := NewHub(nil, "", HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Attached: true, Revision: 9, Queue: []gateway.QueuedMessage{{ID: "q1", Text: "排队的话"}}})
	hub.setRunningSince("s1", 100)

	hub.HandleServerEvent(gateway.ServerEvent{Type: "session_released", SessionID: "s1", Interrupted: true, Restored: &gateway.RestoredDraft{Text: "排队的话"}})

	b := hub.PeekBucket("s1")
	if b.Attached || hub.CurrentPhase() != "idle" || hub.IsSessionRunning("s1") || len(hub.Transcript.Snapshot.Queue) != 0 {
		t.Fatalf("attached=%v phase=%q running=%v queue=%v", b.Attached, hub.CurrentPhase(), hub.IsSessionRunning("s1"), hub.Transcript.Snapshot.Queue)
	}
	if hub.Draft != "排队的话" {
		t.Fatalf("draft=%q", hub.Draft)
	}
}

func TestAskReplyWithAttachmentFoldsIntoRecord(t *testing.T) {
	items := []gateway.TranscriptItem{
		{
			ID:   "a1",
			Role: "assistant",
			Content: []gateway.ContentPart{{
				Type:       "toolCall",
				ToolCallID: "tc-ask",
				ToolName:   "ask_user_question",
				Input:      json.RawMessage(`{"questions":[{"header":"目的","question":"提问目的？","options":[{"label":"闲聊"}]},{"header":"形式","question":"回答形式？"}]}`),
			}},
		},
		{ID: "t1", Role: "tool", ToolCallID: "tc-ask", ToolName: "ask_user_question", Status: "complete"},
		{
			ID:   "u1",
			Role: "user",
			Content: []gateway.ContentPart{{
				Type: "text",
				Text: "目的：闲聊\n形式：\n\n<attached_files>\n- vps.text — text/plain — 12 — /tmp/vps.text\n</attached_files>",
			}},
		},
	}
	rows := askRowAfterToolRow(t, BuildTimelineRows(items, nil, nil, nil, false, false, false))
	if len(rows[0].AskLines) != 2 || !slices.Equal(rows[0].AskLines[0].Picked, []string{"闲聊"}) || rows[0].AskLines[1].Answered() {
		t.Fatalf("unexpected ask lines: %+v", rows[0].AskLines)
	}
	if len(rows[0].AskFiles) != 1 || rows[0].AskFiles[0].Name != "vps.text" {
		t.Fatalf("expected attachment on ask row, got %+v", rows[0].AskFiles)
	}
}

func TestDeclinedAskBecomesRecordAndClosesBoard(t *testing.T) {
	items := []gateway.TranscriptItem{
		{
			ID:   "a1",
			Role: "assistant",
			Content: []gateway.ContentPart{{
				Type:       "toolCall",
				ToolCallID: "tc-ask",
				ToolName:   "ask_user_question",
				Input:      json.RawMessage(`{"questions":[{"header":"目的","question":"提问目的？","options":[{"label":"闲聊"},{"label":"求助"}]}]}`),
			}},
		},
		{
			ID:         "t1",
			Role:       "tool",
			ToolCallID: "tc-ask",
			ToolName:   "ask_user_question",
			Status:     "complete",
			Details:    json.RawMessage(`{"answers":[],"cancelled":true}`),
		},
	}
	if b := AskBoard(items); b != nil {
		t.Fatalf("declined ask should not reopen the board: %+v", b)
	}
	rows := askRowAfterToolRow(t, BuildTimelineRows(items, nil, nil, nil, false, false, false))
	if !rows[0].AskDeclined || len(rows[0].AskLines) != 1 || rows[0].AskLines[0].Answered() {
		t.Fatalf("expected a declined ask record, got %+v", rows)
	}
}

func TestExtensionCommandClearsEchoAndUpdatesSessionName(t *testing.T) {
	var mu sync.Mutex
	stub := &stubCreateClient{promptName: "自动起的标题"}
	hub := NewHub(stub, "/repo/piggy", HubHooks{
		RunUI: func(fn func()) {
			mu.Lock()
			defer mu.Unlock()
			fn()
		},
	})
	hub.Connected = true
	hub.ActiveSessionID = "sess-cmd"

	mu.Lock()
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{{ID: "sess-cmd", Cwd: "/repo/piggy", UpdatedAt: 1000}},
	})
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "sess-cmd",
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 1,
	})
	hub.SubmitText("/auto-rename")
	mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		done := len(hub.PeekBucket("sess-cmd").PendingEchoes) == 0 &&
			len(hub.TranscriptItems) == 0 &&
			len(hub.Sessions) == 1 &&
			hub.Sessions[0].SessionName == "自动起的标题"
		mu.Unlock()
		if done {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	mu.Lock()
	defer mu.Unlock()
	t.Fatalf("command echo/session name not settled: echoes=%d items=%+v sessions=%+v",
		len(hub.PeekBucket("sess-cmd").PendingEchoes), hub.TranscriptItems, hub.Sessions)
}

func TestBuildTimelineRowsCommandEvent(t *testing.T) {
	rows := BuildTimelineRows([]gateway.TranscriptItem{{
		ID:        "c1",
		Role:      "system",
		Timestamp: 1000,
		Event:     &gateway.SystemEvent{Kind: "command", Command: "/auto-rename 新标题"},
	}}, nil, nil, nil, false, false, false)
	if len(rows) != 1 {
		t.Fatalf("expected 1 command row, got %+v", rows)
	}
	if rows[0].Role != "event" || rows[0].EventKind != "command" || rows[0].EventTitle != "/auto-rename 新标题" {
		t.Fatalf("unexpected command row: %+v", rows[0])
	}
}

func TestBuildTimelineRowsHidesThinkingOnlySwitch(t *testing.T) {
	items := []gateway.TranscriptItem{
		{
			ID:        "t1",
			Role:      "system",
			Timestamp: 1000,
			Event: &gateway.SystemEvent{
				Kind:          "thinking_level_change",
				Model:         &gateway.ModelRef{Provider: "anthropic", ID: "claude-opus-5-5"},
				ThinkingLevel: "max",
				Previous:      json.RawMessage(`"high"`),
			},
		},
		{
			ID:        "m1",
			Role:      "system",
			Timestamp: 2000,
			Event: &gateway.SystemEvent{
				Kind:     "model_change",
				Model:    &gateway.ModelRef{Provider: "anthropic", ID: "claude-opus-5-5"},
				Previous: json.RawMessage(`{"provider":"anthropic","id":"claude-sonnet-5-5"}`),
			},
		},
		{
			ID:        "t2",
			Role:      "system",
			Timestamp: 2050,
			Event: &gateway.SystemEvent{
				Kind:          "thinking_level_change",
				ThinkingLevel: "high",
				Previous:      json.RawMessage(`"low"`),
			},
		},
		{
			ID:        "u1",
			Role:      "user",
			Timestamp: 2500,
			Content:   []gateway.ContentPart{{Type: "text", Text: "hello"}},
		},
		{
			ID:        "t3",
			Role:      "system",
			Timestamp: 3000,
			Event: &gateway.SystemEvent{
				Kind:          "thinking_level_change",
				ThinkingLevel: "medium",
				Previous:      json.RawMessage(`"high"`),
			},
		},
	}
	rows := BuildTimelineRows(items, nil, nil, nil, false, false, false)
	if len(rows) != 2 {
		t.Fatalf("expected model+thinking merged row and user row, got %d: %+v", len(rows), rows)
	}
	if rows[0].EventKind != "setting_change" || rows[0].ModelSwitch == nil {
		t.Fatalf("unexpected remaining row: %+v", rows[0])
	}
	if rows[0].ModelSwitch.From.Model == nil || rows[0].ModelSwitch.From.Model.ID != "claude-sonnet-5-5" ||
		rows[0].ModelSwitch.To.Model == nil || rows[0].ModelSwitch.To.Model.ID != "claude-opus-5-5" {
		t.Fatalf("expected model switch preserved, got %+v", rows[0].ModelSwitch)
	}
	if rows[0].ModelSwitch.To.ThinkingLevel != "high" {
		t.Fatalf("expected merged thinking level high, got %+v", rows[0].ModelSwitch)
	}
	if rows[1].Role != "user" {
		t.Fatalf("expected user row second, got %+v", rows[1])
	}
}
