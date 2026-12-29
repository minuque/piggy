package session

import "testing"

func TestToolSummaryOnlyGrowsAtItsEnd(t *testing.T) {
	step := func(variant string, running bool) ToolStep {
		return ToolStep{Kind: "tool", Tool: &ToolCallEntry{Variant: variant, Running: running, LiveVerb: "正在运行", Target: "go test"}}
	}
	steps := []ToolStep{
		{Kind: "thinking", Streaming: true},
		step("read", true), step("read", false), step("command", true), step("read", true),
	}
	want := []string{"正在思考", "读 1 次文件", "读 2 次文件", "读 2 次文件，运行 1 条命令", "读 3 次文件，运行 1 条命令"}
	for i := range steps {
		if got := formatToolSummaryLabel(steps[:i+1], false, false, true); got != want[i] {
			t.Errorf("after %d steps the live summary is %q, want %q", i+1, got, want[i])
		}
	}
	if got := formatToolSummaryLabel(steps, false, false, false); got != want[len(want)-1] {
		t.Errorf("the summary changed to %q as the group finished", got)
	}
}

func TestToolSummaryRotatesThinkingAndToolCountsWhileLive(t *testing.T) {
	doneRead := ToolStep{Kind: "tool", Tool: &ToolCallEntry{Variant: "read", Running: false, Verb: "读取", Target: "a.go"}}
	liveEdit := ToolStep{Kind: "tool", Tool: &ToolCallEntry{Variant: "edit", Running: true, LiveVerb: "正在编辑", Target: "b.go"}}
	round2Thinking := []ToolStep{
		{Kind: "thinking", Streaming: false},
		doneRead,
		{Kind: "thinking", Streaming: true},
	}
	if got := formatToolSummaryLabel(round2Thinking, false, false, true); got != "正在思考" {
		t.Fatalf("round 2 live thinking summary = %q, want 正在思考", got)
	}

	round2Tool := []ToolStep{
		{Kind: "thinking", Streaming: false},
		doneRead,
		{Kind: "thinking", Streaming: false},
		liveEdit,
	}
	if got := formatToolSummaryLabel(round2Tool, false, false, true); got != "读 1 次文件，编辑 1 个文件" {
		t.Fatalf("round 2 live tool summary = %q, want 读 1 次文件，编辑 1 个文件", got)
	}
	if got := formatToolSummaryLabel(round2Tool, false, false, false); got != "读 1 次文件，编辑 1 个文件" {
		t.Fatalf("finished summary = %q, want 读 1 次文件，编辑 1 个文件", got)
	}
}
