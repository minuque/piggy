package nativeui

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type fakeGatewayClient struct {
	mu           sync.Mutex
	serverSnap   ServerSnapshot
	cards        []SessionCard
	sessions     map[string]SessionSnapshot
	onEvent      func(ServerEvent)
	onDisconnect func(error)

	prompts          []string
	steers           []string
	aborts           int
	recordedAskID    string
	recordedAnswers  []AskAnswer
	extResponses     []ExtensionUIResponse
	createdSessionNo int
}

func (f *fakeGatewayClient) Connect(_ context.Context) (*ServerSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	snap := f.serverSnap
	return &snap, nil
}

func (f *fakeGatewayClient) Close() error { return nil }

func (f *fakeGatewayClient) SessionCards(_ context.Context) ([]SessionCard, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]SessionCard(nil), f.cards...), nil
}

func (f *fakeGatewayClient) TranscriptPage(_ context.Context, sessionID string) (*TranscriptPageResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s, ok := f.sessions[sessionID]; ok {
		return &TranscriptPageResponse{Items: s.Transcript}, nil
	}
	return &TranscriptPageResponse{}, nil
}

func (f *fakeGatewayClient) CreateSession(_ context.Context, cwd string) (*SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.createdSessionNo++
	id := fmt.Sprintf("created-%d", f.createdSessionNo)
	snap := SessionSnapshot{
		ID:       id,
		Cwd:      cwd,
		Phase:    "idle",
		Model:    ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Revision: 1,
	}
	f.sessions[id] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) AttachSession(_ context.Context, sessionID string, _ bool) (*SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) DetachSession(_ context.Context, _ string) error { return nil }

func (f *fakeGatewayClient) Prompt(_ context.Context, sessionID, message string) (*SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompts = append(f.prompts, message)
	snap := f.sessions[sessionID]
	snap.Revision++
	snap.Transcript = append(snap.Transcript, TranscriptItem{
		ID:      fmt.Sprintf("user-%d", len(f.prompts)),
		Role:    "user",
		Content: []ContentPart{{Type: "text", Text: message}},
	})
	f.sessions[sessionID] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) Steer(_ context.Context, sessionID, message string) (*SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.steers = append(f.steers, message)
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) Abort(_ context.Context, sessionID string) (*SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.aborts++
	snap := f.sessions[sessionID]
	snap.Phase = "idle"
	snap.Revision++
	f.sessions[sessionID] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) RecordAskAnswers(_ context.Context, sessionID, toolCallID string, answers []AskAnswer) (*SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recordedAskID = toolCallID
	f.recordedAnswers = append([]AskAnswer(nil), answers...)
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) RespondExtensionUI(_ context.Context, _ string, resp ExtensionUIResponse) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.extResponses = append(f.extResponses, resp)
	return nil
}

func (f *fakeGatewayClient) OnEvent(fn func(ServerEvent)) {
	f.mu.Lock()
	f.onEvent = fn
	f.mu.Unlock()
}

func (f *fakeGatewayClient) OnDisconnect(fn func(error)) {
	f.mu.Lock()
	f.onDisconnect = fn
	f.mu.Unlock()
}

func (f *fakeGatewayClient) emit(ev ServerEvent) {
	f.mu.Lock()
	fn := f.onEvent
	f.mu.Unlock()
	if fn != nil {
		fn(ev)
	}
}

func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestTranscriptStateStreamingAndReplaces(t *testing.T) {
	st := NewTranscriptState(SessionSnapshot{ID: "s1", Phase: "turn", Revision: 1})
	st.ApplyProgress(TranscriptProgress{
		Type: "item_started",
		Item: &TranscriptItem{
			ID:      "tmp-1",
			Role:    "assistant",
			Status:  "streaming",
			Content: []ContentPart{{Type: "text", Text: "你好"}},
		},
	})
	st.ApplyProgress(TranscriptProgress{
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
	st.ApplyProgress(TranscriptProgress{
		Type:     "item_finished",
		Replaces: "tmp-1",
		Item: &TranscriptItem{
			ID:         "persisted-1",
			Role:       "assistant",
			Status:     "complete",
			StopReason: "stop",
			Content:    []ContentPart{{Type: "text", Text: "你好，世界"}},
		},
	})
	items = st.Items()
	if len(items) != 1 || items[0].ID != "persisted-1" || items[0].Status != "complete" {
		t.Fatalf("unexpected finished items: %+v", items)
	}
}

func TestWorkbenchChineseIMEAndStreamingMarkdown(t *testing.T) {
	client := &fakeGatewayClient{
		serverSnap: ServerSnapshot{
			ServerID:        "srv-1",
			ProtocolVersion: 1,
			Sessions: []SessionMetadata{
				{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\pig-mygo`, UpdatedAt: 200},
				{ID: "s2", SessionName: "第二个会话", Cwd: `G:\AICode\other`, UpdatedAt: 100},
			},
		},
		cards: []SessionCard{
			{ID: "s1", MessageCount: 2, FirstMessage: "帮我检查性能"},
		},
		sessions: map[string]SessionSnapshot{
			"s1": {
				ID:       "s1",
				Name:     "主会话",
				Cwd:      `G:\AICode\pig-mygo`,
				Phase:    "idle",
				Model:    ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
				Revision: 1,
				Transcript: []TranscriptItem{
					{
						ID:      "u1",
						Role:    "user",
						Content: []ContentPart{{Type: "text", Text: "你好"}},
					},
				},
			},
			"s2": {
				ID:       "s2",
				Name:     "第二个会话",
				Cwd:      `G:\AICode\other`,
				Phase:    "idle",
				Revision: 1,
			},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.connected = true
	wb.applyServerSnapshot(client.serverSnap)
	wb.activeSessionID = "s1"
	wb.applySessionSnapshot(client.sessions["s1"])

	tt := ui.NewTester(wb.View, 1100, 720)
	if !tt.HasText("主会话") || !tt.HasText("你好") {
		t.Fatalf("expected session and transcript text, got %v", tt.Texts())
	}

	if err := tt.Click("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Compose("zhongwen", 8)
	tt.Key(0, ui.KeyEnter)
	if len(client.prompts) != 0 {
		t.Fatalf("IME Enter during composition must not submit, got prompts=%v", client.prompts)
	}
	tt.Compose("", 0)
	tt.Type("中文输入测试")
	tt.Key(0, ui.KeyEnter)

	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return len(client.prompts) == 1 && client.prompts[0] == "中文输入测试"
	})

	client.emit(ServerEvent{
		Type:      "session_progress",
		SessionID: "s1",
		Progress: &TranscriptProgress{
			Type: "item_started",
			Item: &TranscriptItem{
				ID:      "a1",
				Role:    "assistant",
				Status:  "streaming",
				Content: []ContentPart{{Type: "text", Text: "## 原生渲染\n\n支持 **流式 Markdown**"}},
			},
		},
	})
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("原生渲染") || !tt.HasText("流式 Markdown") {
		t.Fatalf("expected streamed markdown text, got %v", tt.Texts())
	}
}

func TestWorkbenchAskQuestionBoardAndExtensionDialog(t *testing.T) {
	askInput := json.RawMessage(`{
		"questions": [
			{
				"header": "渲染引擎",
				"question": "优先用哪种渲染方式？",
				"options": [
					{"label": "纯原生 GPU", "description": "Direct3D 11 绘制，无 WebView2"},
					{"label": "混合模式", "description": "局部内嵌 WebView"}
				]
			},
			{
				"header": "保留项",
				"question": "需要保留哪些模块？",
				"multiSelect": true,
				"options": [
					{"label": "网关单测", "description": "保护本机会话资产"},
					{"label": "自动化插件", "description": "用于端到端测试"}
				]
			}
		]
	}`)

	client := &fakeGatewayClient{
		sessions: map[string]SessionSnapshot{
			"s1": {
				ID:       "s1",
				Name:     "Ask测试",
				Phase:    "idle",
				Revision: 1,
				Transcript: []TranscriptItem{
					{
						ID:     "a1",
						Role:   "assistant",
						Status: "complete",
						Content: []ContentPart{{
							Type:       "toolCall",
							ToolCallID: "call-ask-1",
							ToolName:   AskToolName,
							Input:      askInput,
						}},
					},
					{
						ID:         "t1",
						Role:       "tool",
						ToolCallID: "call-ask-1",
						ToolName:   AskToolName,
						Status:     "complete",
					},
				},
			},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.connected = true
	wb.activeSessionID = "s1"
	wb.applySessionSnapshot(client.sessions["s1"])

	tt := ui.NewTester(wb.View, 1100, 760)
	if !tt.HasText("优先用哪种渲染方式？") {
		t.Fatalf("expected ask question 1 visible, got %v", tt.Texts())
	}
	if err := tt.Click("纯原生 GPU"); err != nil {
		t.Fatalf("click option 1: %v", err)
	}
	if !tt.HasText("需要保留哪些模块？") {
		t.Fatalf("expected auto-advance to question 2, got %v", tt.Texts())
	}
	if err := tt.Click("网关单测"); err != nil {
		t.Fatalf("click multi option 1: %v", err)
	}
	if err := tt.Click("自动化插件"); err != nil {
		t.Fatalf("click multi option 2: %v", err)
	}
	if err := tt.Click("提交回答"); err != nil {
		t.Fatalf("click submit ask board: %v", err)
	}

	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return client.recordedAskID == "call-ask-1" && len(client.prompts) == 1
	})
	if len(client.recordedAnswers) != 2 || !strings.Contains(client.prompts[0], "纯原生 GPU") || !strings.Contains(client.prompts[0], "网关单测、自动化插件") {
		t.Fatalf("unexpected ask submission: answers=%+v prompt=%q", client.recordedAnswers, client.prompts[0])
	}

	client.emit(ServerEvent{
		Type:      "extension_ui_request",
		SessionID: "s1",
		Request: &ExtensionUIRequest{
			ID:      "ext-confirm-1",
			Method:  "confirm",
			Title:   "执行命令确认",
			Message: "允许运行测试吗？",
		},
	})
	tt.Frame()
	if !tt.HasText("执行命令确认") {
		t.Fatalf("expected extension confirm dialog, got %v", tt.Texts())
	}
	if err := tt.Click("允许"); err != nil {
		t.Fatalf("click allow: %v", err)
	}
	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return len(client.extResponses) == 1 && client.extResponses[0].Confirmed != nil && *client.extResponses[0].Confirmed
	})
}

func BenchmarkWorkbenchLongSessionFrame(b *testing.B) {
	sessions := make([]SessionMetadata, 120)
	for i := range sessions {
		sessions[i] = SessionMetadata{
			ID:          fmt.Sprintf("sess-%d", i),
			SessionName: fmt.Sprintf("会话项目 #%d — 性能优化探讨", i),
			Cwd:         `G:\AICode\pig-mygo`,
			UpdatedAt:   int64(10000 - i),
		}
	}
	items := make([]TranscriptItem, 0, 200)
	for i := 0; i < 100; i++ {
		items = append(items,
			TranscriptItem{
				ID:      fmt.Sprintf("u-%d", i),
				Role:    "user",
				Content: []ContentPart{{Type: "text", Text: fmt.Sprintf("第 %d 轮提问：分析一下当前虚拟列表与流式 Markdown 的帧耗时。", i)}},
			},
			TranscriptItem{
				ID:     fmt.Sprintf("a-%d", i),
				Role:   "assistant",
				Status: "complete",
				Content: []ContentPart{{
					Type: "text",
					Text: "### 分析结果\n\n1. 使用 `ui.List` 虚拟化后仅构建视口内行。\n2. `markdown.Stream` 只增量解析未闭合块。\n\n```go\nfunc fast(n int) int { return n * 2 }\n```",
				}},
			},
		)
	}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.connected = true
	wb.applyServerSnapshot(ServerSnapshot{Sessions: sessions})
	wb.activeSessionID = "sess-0"
	wb.applySessionSnapshot(SessionSnapshot{
		ID:         "sess-0",
		Name:       "长会话压测",
		Phase:      "idle",
		Model:      ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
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
	wb.connected = true
	wb.activeSessionID = "s1"
	wb.applySessionSnapshot(SessionSnapshot{
		ID:    "s1",
		Name:  "流式压测",
		Phase: "turn",
		Model: ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Transcript: []TranscriptItem{
			{ID: "u1", Role: "user", Content: []ContentPart{{Type: "text", Text: "写一篇架构分析"}}},
		},
	})
	wb.transcript.ApplyProgress(TranscriptProgress{
		Type: "item_started",
		Item: &TranscriptItem{
			ID:      "a1",
			Role:    "assistant",
			Status:  "streaming",
			Content: []ContentPart{{Type: "text", Text: "## 原生流式输出测试\n\n"}},
		},
	})
	wb.transcriptItems = wb.transcript.Items()
	tt := ui.NewTester(wb.View, 1280, 800)
	chunks := []string{"增量解析", "不会重排", "前面的段落，", "保持 **稳定 60fps**。\n"}

	b.ReportAllocs()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		wb.transcript.ApplyProgress(TranscriptProgress{
			Type:         "assistant_delta",
			MessageID:    "a1",
			ContentIndex: 0,
			Kind:         "text",
			Delta:        chunks[i%len(chunks)],
		})
		wb.transcriptItems = wb.transcript.Items()
		tt.Frame()
		i++
	}
}
