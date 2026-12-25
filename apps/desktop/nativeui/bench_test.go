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

func longSessionItems(turns int) []gateway.TranscriptItem {
	items := make([]gateway.TranscriptItem, 0, turns*5)
	source := strings.Repeat("func step(n int) int { return n * 2 }\n", 40)
	for i := range turns {
		ts := int64(1_700_000_000_000 + i*60_000)
		read, write := fmt.Sprintf("read-%d", i), fmt.Sprintf("write-%d", i)
		readInput, _ := json.Marshal(map[string]any{"path": fmt.Sprintf("pkg/mod%d/file.go", i), "offset": 1, "limit": 40})
		writeInput, _ := json.Marshal(map[string]any{"path": fmt.Sprintf("pkg/mod%d/out.go", i), "content": source})
		items = append(items,
			gateway.TranscriptItem{ID: fmt.Sprintf("u-%d", i), Role: "user", Timestamp: ts, Content: []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("第 %d 轮：看一下 @pkg/mod%d/file.go，再参考 https://github.com/minuque/piggy/pull/%d 改掉它。", i, i, i)}}},
			gateway.TranscriptItem{ID: fmt.Sprintf("a-%d", i), Role: "assistant", Status: "complete", Timestamp: ts + 1000, CompletedAt: ts + 2000, Content: []gateway.ContentPart{
				{Type: "thinking", Thinking: "先读文件，再写回去。"},
				{Type: "toolCall", ToolCallID: read, ToolName: "read", Input: readInput},
				{Type: "toolCall", ToolCallID: write, ToolName: "write", Input: writeInput},
			}},
			gateway.TranscriptItem{ID: "t-" + read, Role: "tool", Status: "complete", Timestamp: ts + 3000, ToolCallID: read, ToolName: "read", Input: readInput, Content: []gateway.ContentPart{{Type: "text", Text: source}}},
			gateway.TranscriptItem{ID: "t-" + write, Role: "tool", Status: "complete", Timestamp: ts + 4000, ToolCallID: write, ToolName: "write", Input: writeInput, Content: []gateway.ContentPart{{Type: "text", Text: "ok"}}},
			gateway.TranscriptItem{ID: fmt.Sprintf("r-%d", i), Role: "assistant", Status: "complete", Timestamp: ts + 5000, CompletedAt: ts + 6000, Content: []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("已改好 `pkg/mod%d/out.go`，逻辑不变。", i)}}},
		)
	}
	return items
}

func longSessionWorkbench(b *testing.B, turns int) (*Workbench, *ui.Tester) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: longSessionItems(turns), Version: "v1"})
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:         "s1",
		Name:       "长历史压测",
		Phase:      "turn",
		Model:      gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Transcript: []gateway.TranscriptItem{{ID: "u-live", Role: "user", Timestamp: 1_800_000_000_000, Content: []gateway.ContentPart{{Type: "text", Text: "继续"}}}},
	})
	tt := ui.NewTester(wb.View, 1280, 800)
	b.Cleanup(tt.Close)
	tt.Advance(time.Second)
	return wb, tt
}

func benchmarkLongHistory(b *testing.B, start gateway.TranscriptItem, update func(i int) gateway.TranscriptProgress) {
	for _, turns := range []int{10, 200} {
		for _, frame := range []bool{false, true} {
			b.Run(fmt.Sprintf("turns=%d/frame=%t", turns, frame), func(b *testing.B) {
				wb, tt := longSessionWorkbench(b, turns)
				wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_started", Item: &start})
				tt.Advance(time.Second)
				b.ReportAllocs()
				b.ResetTimer()
				i := 0
				for b.Loop() {
					wb.hub.ApplySessionProgress("s1", update(i))
					if frame {
						tt.Frame()
					}
					i++
				}
			})
		}
	}
}

func BenchmarkWorkbenchLongHistoryStreamingDelta(b *testing.B) {
	benchmarkLongHistory(b, gateway.TranscriptItem{
		ID: "live", Role: "assistant", Status: "streaming", Content: []gateway.ContentPart{{Type: "text", Text: "开始"}},
	}, func(i int) gateway.TranscriptProgress {
		return gateway.TranscriptProgress{Type: "assistant_delta", MessageID: "live", Kind: "text", Delta: "增量"}
	})
}

func BenchmarkWorkbenchLongHistoryToolOutput(b *testing.B) {
	input := json.RawMessage(`{"command":"go test ./..."}`)
	benchmarkLongHistory(b, gateway.TranscriptItem{
		ID: "live", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c-live", ToolName: "bash", Input: input}},
	}, func(i int) gateway.TranscriptProgress {
		return gateway.TranscriptProgress{Type: "item_updated", Item: &gateway.TranscriptItem{
			ID: "t-live", Role: "tool", Status: "running", ToolCallID: "c-live", ToolName: "bash", Input: input,
			Content: []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("ok %d", i)}},
		}}
	})
}

func BenchmarkWorkbenchLongReplyDelta(b *testing.B) {
	for _, paragraphs := range []int{20, 400} {
		b.Run(fmt.Sprintf("paragraphs=%d", paragraphs), func(b *testing.B) {
			wb, tt := longSessionWorkbench(b, 1)
			var text strings.Builder
			for i := range paragraphs {
				fmt.Fprintf(&text, "第 %d 段改动落在 `pkg/mod%d/file.go:12`，其余 **保持不变**，下一段继续说明。\n\n", i, i)
			}
			wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_started", Item: &gateway.TranscriptItem{
				ID: "live", Role: "assistant", Status: "streaming", Content: []gateway.ContentPart{{Type: "text", Text: text.String()}},
			}})
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "assistant_delta", MessageID: "live", Kind: "text", Delta: "增量"})
			}
		})
	}
}

func BenchmarkWorkbenchSwitchSession(b *testing.B) {
	for _, turns := range []int{10, 200} {
		b.Run(fmt.Sprintf("turns=%d", turns), func(b *testing.B) {
			wb, tt := longSessionWorkbench(b, turns)
			ids := []string{"s1", "s2"}
			wb.hub.ApplySessionHistory("s2", gateway.TranscriptPageResponse{Items: longSessionItems(turns), Version: "v1"})
			for _, id := range ids {
				wb.hub.SelectSession(id)
				tt.Advance(time.Second)
			}
			b.ReportAllocs()
			b.ResetTimer()
			i := 0
			for b.Loop() {
				wb.hub.SelectSession(ids[i%2])
				tt.Frame()
				i++
			}
		})
	}
}

func BenchmarkWorkbenchLongTurnToolOutput(b *testing.B) {
	for _, calls := range []int{20, 400} {
		b.Run(fmt.Sprintf("calls=%d", calls), func(b *testing.B) {
			wb, tt := longSessionWorkbench(b, 1)
			items := longSessionItems(calls / 2)
			for i := range items {
				if items[i].Role != "user" {
					wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_finished", Item: &items[i]})
				}
			}
			input := json.RawMessage(`{"command":"go test ./..."}`)
			wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_finished", Item: &gateway.TranscriptItem{
				ID: "live", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c-live", ToolName: "bash", Input: input}},
			}})
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			i := 0
			for b.Loop() {
				wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_updated", Item: &gateway.TranscriptItem{
					ID: "t-live", Role: "tool", Status: "running", ToolCallID: "c-live", ToolName: "bash", Input: input,
					Content: []gateway.ContentPart{{Type: "text", Text: fmt.Sprintf("ok %d", i)}},
				}})
				tt.Frame()
				i++
			}
		})
	}
}
