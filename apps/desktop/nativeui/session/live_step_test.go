package session

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func liveStepOf(calls []gateway.ContentPart, results []gateway.TranscriptItem, seen, started map[string]int64) LiveStep {
	items := []gateway.TranscriptItem{
		{ID: "u", Role: "user", Timestamp: 1, Content: []gateway.ContentPart{{Type: "text", Text: "做"}}},
		{ID: "a", Role: "assistant", Status: "complete", Timestamp: 10, Content: calls},
	}
	var t Timeline
	t.build(timelineInput{items: append(items, results...), livePhase: true, callSeenAt: seen, toolStartedAt: started}, 0)
	return t.rows[len(t.rows)-1].LiveStep
}

func liveCall(id, name, input string) gateway.ContentPart {
	return gateway.ContentPart{Type: "toolCall", ToolCallID: id, ToolName: name, Input: json.RawMessage(input)}
}

func TestLiveStepSaysWhatTheRunningToolDoes(t *testing.T) {
	for _, tc := range []struct{ name, input, details, want string }{
		{"write", `{"path":"x/christmas.html","content":"a"}`, "", "正在编辑 christmas.html"},
		{"write", `{}`, "", "正在编辑"},
		{"bash", `{"command":"cd \"/g/AI Code\" && cd x; pnpm test\necho done"}`, "", "正在运行 pnpm test"},
		{"bash", `{"command":"cd /g/x\n\npnpm lint"}`, "", "正在运行 pnpm lint"},
		{"bash", `{"command":"cd /g/x"}`, "", "正在运行 cd /g/x"},
		{"mcp__magpie__chrome_devtools__take_screenshot", `{}`, "", "正在执行 take_screenshot"},
		{"codemode", `{"code":"..."}`, "", "正在执行 codemode"},
		{"codemode", `{"code":"..."}`, `{"calls":[{"name":"read","status":"ok"},{"name":"mcp__magpie__browser","status":"running"}]}`, "正在执行 browser"},
		{"generate_images", `{"prompt":"p"}`, "", ""},
		{gateway.AskToolName, `{}`, "", ""},
		{gateway.AskWithUIToolName, `{}`, "", ""},
	} {
		var results []gateway.TranscriptItem
		if tc.details != "" {
			results = append(results, gateway.TranscriptItem{ID: "r", Role: "tool", ToolCallID: "c", ToolName: tc.name, Status: "running", Timestamp: 20, Details: json.RawMessage(tc.details)})
		}
		if got := liveStepOf([]gateway.ContentPart{liveCall("c", tc.name, tc.input)}, results, nil, nil).Text; got != tc.want {
			t.Errorf("%s %s: %q, want %q", tc.name, tc.input, got, tc.want)
		}
	}
}

func TestLiveStepCountsFromTheFirstSightOfTheLatestUnfinishedCall(t *testing.T) {
	calls := []gateway.ContentPart{liveCall("a", "bash", `{"command":"pnpm lint"}`), liveCall("b", "bash", `{"command":"pnpm build"}`)}
	seen := map[string]int64{"a": 100, "b": 200}
	if got := liveStepOf(calls, nil, seen, map[string]int64{"a": 900, "b": 900}); got != (LiveStep{Text: "正在运行 pnpm build", Since: 200}) {
		t.Fatalf("running side by side: %+v", got)
	}
	done := gateway.TranscriptItem{ID: "r", Role: "tool", ToolCallID: "b", ToolName: "bash", Status: "complete", Timestamp: 1000}
	if got := liveStepOf(calls, []gateway.TranscriptItem{done}, seen, nil); got != (LiveStep{Text: "正在运行 pnpm lint", Since: 100}) {
		t.Fatalf("latest one finished: %+v", got)
	}
	if got := liveStepOf(calls, nil, map[string]int64{"b": 5000}, map[string]int64{"b": 700}); got.Since != 700 {
		t.Fatalf("attached to a command already running: %+v", got)
	}

	b := NewBucket("s")
	b.RecordToolStarts([]gateway.TranscriptItem{{Role: "assistant", Status: "streaming", Content: calls}})
	if b.CallSeenAt["a"] == 0 || b.CallSeenAt["b"] == 0 {
		t.Fatalf("a call must be timed from when it starts streaming, got %v", b.CallSeenAt)
	}
}

func TestOnlyTheCallStillBeingWrittenIsAPlaceholder(t *testing.T) {
	items := []gateway.TranscriptItem{{ID: "a1", Role: "assistant", Status: "streaming", Content: []gateway.ContentPart{
		{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: json.RawMessage(`{"command":"pwd"}`)},
		{Type: "toolCall", ToolCallID: "c2", ToolName: "codemode", Input: json.RawMessage(`{"code":"awa"}`)},
	}}}
	timeline := Timeline{}
	timeline.build(timelineInput{items: items, livePhase: true}, 0)
	var writing []bool
	for _, row := range timeline.rows {
		for _, step := range row.Steps {
			if step.Tool != nil {
				writing = append(writing, step.Tool.Writing)
			}
		}
	}
	if !slices.Equal(writing, []bool{false, true}) {
		t.Fatalf("writing = %v, want only the last call of the streaming message", writing)
	}
}
