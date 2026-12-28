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
