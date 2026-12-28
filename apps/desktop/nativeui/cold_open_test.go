package nativeui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestOpeningLongReplyMeasuresItOnce(t *testing.T) {
	const sections = 40
	var reply strings.Builder
	for i := range sections {
		fmt.Fprintf(&reply, "## 第 %d 节\n\n改动落在配置读取和校验，其余 **保持不变**，失败时返回带上下文的错误，调用方据此决定重试还是放弃。\n\n", i)
	}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	tt := ui.NewTester(wb.View, 1280, 800)
	defer tt.Close()
	tt.Frame()
	before := tt.Stats()
	wb.hub.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Version: "v1", Items: []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "总结"}}},
		{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: reply.String()}}},
	}})
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "长回复", Phase: "idle", Model: gateway.ModelRef{Provider: "p", ID: "m"}})
	tt.Frame()
	if n := tt.Stats().Measured - before.Measured; n > 9*sections {
		t.Fatalf("opening a reply of %d sections measured %d nodes, want at most %d: a centered Row around a row's content measures it all at an endless width first, use chatLane", sections, n, 9*sections)
	}
}
