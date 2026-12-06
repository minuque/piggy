package nativeui

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
)

type promptCaptureClient struct {
	gateway.GatewayClient
	mu      sync.Mutex
	prompts []string
}

func (c *promptCaptureClient) Prompt(_ context.Context, _, message, _ string) (*gateway.SessionSnapshot, error) {
	c.mu.Lock()
	c.prompts = append(c.prompts, message)
	c.mu.Unlock()
	return nil, nil
}

func TestWorkbenchChineseIMECompositionDoesNotSubmit(t *testing.T) {
	stub := &promptCaptureClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\pig-mygo`, UpdatedAt: 200},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话",
		Cwd:      `G:\AICode\pig-mygo`,
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Revision: 1,
	})
	wb.hub.Client = stub

	tt := ui.NewTester(wb.View, 1100, 720)
	if err := tt.Click("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}

	tt.Compose("zhongwen", 8)
	tt.Key(0, ui.KeyEnter)
	stub.mu.Lock()
	gotDuringIME := len(stub.prompts)
	stub.mu.Unlock()
	if gotDuringIME != 0 {
		t.Fatalf("IME Enter during composition must not submit, got %d prompts", gotDuringIME)
	}

	tt.Compose("", 0)
	tt.Type("中文输入测试")
	tt.Key(0, ui.KeyEnter)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stub.mu.Lock()
		done := len(stub.prompts) == 1 && stub.prompts[0] == "中文输入测试"
		stub.mu.Unlock()
		if done {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.mu.Lock()
	defer stub.mu.Unlock()
	t.Fatalf("expected committed Chinese prompt to submit, got %v", stub.prompts)
}

func BenchmarkWorkbenchLongSessionFrame(b *testing.B) {
	sessions := make([]gateway.SessionMetadata, 120)
	for i := range sessions {
		sessions[i] = gateway.SessionMetadata{
			ID:          fmt.Sprintf("sess-%d", i),
			SessionName: fmt.Sprintf("会话项目 #%d — 性能优化探讨", i),
			Cwd:         `G:\AICode\pig-mygo`,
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
	wb.hub.Transcript.ApplyProgress(gateway.TranscriptProgress{
		Type: "item_started",
		Item: &gateway.TranscriptItem{
			ID:      "a1",
			Role:    "assistant",
			Status:  "streaming",
			Content: []gateway.ContentPart{{Type: "text", Text: "## 原生流式输出测试\n\n"}},
		},
	})
	wb.hub.TranscriptItems = wb.hub.Transcript.Items()
	tt := ui.NewTester(wb.View, 1280, 800)
	chunks := []string{"增量解析", "不会重排", "前面的段落，", "保持 **稳定 60fps**。\n"}

	b.ReportAllocs()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		wb.hub.Transcript.ApplyProgress(gateway.TranscriptProgress{
			Type:         "assistant_delta",
			MessageID:    "a1",
			ContentIndex: 0,
			Kind:         "text",
			Delta:        chunks[i%len(chunks)],
		})
		wb.hub.TranscriptItems = wb.hub.Transcript.Items()
		tt.Frame()
		i++
	}
}
