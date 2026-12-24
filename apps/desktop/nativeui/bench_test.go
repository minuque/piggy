package nativeui

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func BenchmarkWorkbenchLongSessionFrame(b *testing.B) {
	sessions := make([]gateway.SessionMetadata, 120)
	for i := range sessions {
		sessions[i] = gateway.SessionMetadata{
			ID:          fmt.Sprintf("sess-%d", i),
			SessionName: fmt.Sprintf("会话项目 #%d — 性能优化探讨", i),
			Cwd:         `G:\AICode\piggy-mygo`,
			UpdatedAt:   int64(10000 - i),
		}
	}
	items := make([]gateway.TranscriptItem, 0, 200)
	for i := 0; i < 100; i++ {
		items = append(items,
			gateway.TranscriptItem{
				ID:      fmt.Sprintf("u-%d", i),
				Role:    "user",
				Content: []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("第 %d 轮提问：分析一下当前虚拟列表与流式 Markdown 的帧耗时。", i)}},
			},
			gateway.TranscriptItem{
				ID:     fmt.Sprintf("a-%d", i),
				Role:   "assistant",
				Status: "complete",
				Content: []gateway.ContentPart{{
					Type: "text",
					Text: "### 分析结果\n\n1. 使用 `ui.List` 虚拟化后仅构建视口内行。\n2. `markdown.Stream` 只增量解析未闭合块。\n\n```go\nfunc fast(n int) int { return n * 2 }\n```",
				}},
			},
		)
	}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions})
	wb.hub.ActiveSessionID = "sess-0"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:         "sess-0",
		Name:       "长会话压测",
		Phase:      "idle",
		Model:      gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Transcript: items,
	})
	tt := ui.NewTester(wb.View, 1280, 800)
	tt.Advance(time.Second)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkWorkbenchStreamingDelta(b *testing.B) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:    "s1",
		Name:  "流式压测",
		Phase: "turn",
		Model: gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "写一篇架构分析"}}},
		},
	})
	wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
		Type: "item_started",
		Item: &gateway.TranscriptItem{
			ID:      "a1",
			Role:    "assistant",
			Status:  "streaming",
			Content: []gateway.ContentPart{{Type: "text", Text: "## 原生流式输出测试\n\n"}},
		},
	})
	tt := ui.NewTester(wb.View, 1280, 800)
	chunks := []string{"增量解析", "不会重排", "前面的段落，", "保持 **稳定 60fps**。\n\n"}

	b.ReportAllocs()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
			Type:         "assistant_delta",
			MessageID:    "a1",
			ContentIndex: 0,
			Kind:         "text",
			Delta:        chunks[i%len(chunks)],
		})
		tt.Frame()
		i++
	}
}

func BenchmarkWorkbenchRunningToolOutput(b *testing.B) {
	input := json.RawMessage(`{"command":"go test ./..."}`)
	var out strings.Builder
	benchmarkExpandedTool(b, gateway.ContentPart{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: input}, func(wb *Workbench, i int) {
		if out.Len() > 1_000_000 {
			out.Reset()
		}
		fmt.Fprintf(&out, "ok  \tgithub.com/minuque/piggy/pkg/%d\t0.%03ds\n", i, i%1000)
		text := out.String()
		wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
			Type: "item_updated",
			Item: &gateway.TranscriptItem{
				ID: "t1", Role: "tool", ToolCallID: "c1", ToolName: "bash", Status: "running", Input: input,
				Content: []gateway.ContentPart{{Type: "text", Text: text[max(0, len(text)-16_000):]}},
			},
		})
	})
}

func BenchmarkWorkbenchWritingFile(b *testing.B) {
	var content strings.Builder
	benchmarkExpandedTool(b, gateway.ContentPart{Type: "toolCall", ToolCallID: "c1", ToolName: "write", Input: json.RawMessage(`{"path":"main.go","content":""}`)}, func(wb *Workbench, i int) {
		if content.Len() > 40_000 {
			content.Reset()
		}
		fmt.Fprintf(&content, "func step%d(n int) int { return n * %d }\n", i, i)
		input, _ := json.Marshal(map[string]string{"path": "main.go", "content": content.String()})
		wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
			Type: "item_updated",
			Item: &gateway.TranscriptItem{
				ID: "a1", Role: "assistant", Status: "streaming",
				Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "write", Input: input}},
			},
		})
	})
}

func BenchmarkWorkbenchStreamingBesideExpandedTool(b *testing.B) {
	input := json.RawMessage(`{"command":"go test ./..."}`)
	benchmarkExpandedTool(b, gateway.ContentPart{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: input}, func(wb *Workbench, i int) {
		if i == 0 {
			wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
				Type: "item_finished",
				Item: &gateway.TranscriptItem{
					ID: "t1", Role: "tool", ToolCallID: "c1", ToolName: "bash", Status: "complete", Input: input,
					Content: []gateway.ContentPart{{Type: "text", Text: strings.Repeat("ok  \tgithub.com/minuque/piggy/pkg\n", 300)}},
				},
			})
			wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
				Type: "item_started",
				Item: &gateway.TranscriptItem{ID: "a2", Role: "assistant", Status: "streaming", Content: []gateway.ContentPart{{Type: "text", Text: "结果"}}},
			})
			return
		}
		wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{
			Type: "item_updated",
			Item: &gateway.TranscriptItem{ID: "a2", Role: "assistant", Status: "streaming", Content: []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("结果 %d", i)}}},
		})
	})
}

func benchmarkExpandedTool(b *testing.B, call gateway.ContentPart, update func(wb *Workbench, i int)) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:    "s1",
		Name:  "工具输出压测",
		Phase: "turn",
		Model: gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "跑测试"}}},
			{ID: "a1", Role: "assistant", Status: "streaming", Content: []gateway.ContentPart{call}},
		},
	})
	wb.hub.ExpandedTools["tools:1"] = true
	wb.hub.ExpandedTools["step:tools:1:tl:0"] = true
	for i := range 300 {
		update(wb, i)
	}
	tt := ui.NewTester(wb.View, 1280, 800)
	defer tt.Close()
	tt.Advance(time.Second)

	b.ReportAllocs()
	b.ResetTimer()
	i := 300
	for b.Loop() {
		update(wb, i)
		tt.Frame()
		i++
	}
}
