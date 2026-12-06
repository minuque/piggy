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
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

type fakeGatewayClient struct {
	mu           sync.Mutex
	serverSnap   gateway.ServerSnapshot
	cards        []gateway.SessionCard
	sessions     map[string]gateway.SessionSnapshot
	onEvent      func(gateway.ServerEvent)
	onDisconnect func(error)

	prompts          []string
	promptBatches    []string
	steers           []string
	aborts           int
	compacts         int
	reloads          int
	lastModel        gateway.ModelRef
	lastThinking     string
	renamedTo        string
	archives         map[string]int64
	searchFiles      []gateway.FileSearchEntry
	stagedCount      int
	gitDiff          *gateway.GitDiff
	doJSONHandler    func(method, path string, body any, out any) error
	recordedAskID    string
	recordedAnswers  []gateway.AskAnswer
	extResponses     []gateway.ExtensionUIResponse
	createdSessionNo int
	detachedIDs      []string
	watchedIDs       []string
	unwatchedIDs     []string
	transcriptPages  func(sessionID, known, after string) (*gateway.TranscriptPageResponse, error)
	fullItems        map[string]gateway.TranscriptItem
	prefs            *gateway.UserPreferences
}

func (f *fakeGatewayClient) Connect(_ context.Context) (*gateway.ServerSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	snap := f.serverSnap
	return &snap, nil
}

func (f *fakeGatewayClient) Close() error { return nil }

func (f *fakeGatewayClient) SessionCards(_ context.Context) ([]gateway.SessionCard, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]gateway.SessionCard(nil), f.cards...), nil
}

func (f *fakeGatewayClient) TranscriptPage(_ context.Context, sessionID, known, after string) (*gateway.TranscriptPageResponse, error) {
	f.mu.Lock()
	fn := f.transcriptPages
	f.mu.Unlock()
	if fn != nil {
		return fn(sessionID, known, after)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if s, ok := f.sessions[sessionID]; ok {
		return &gateway.TranscriptPageResponse{Items: s.Transcript}, nil
	}
	return &gateway.TranscriptPageResponse{}, nil
}

func (f *fakeGatewayClient) TranscriptItem(_ context.Context, _ string, itemID string) (*gateway.TranscriptItem, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if item, ok := f.fullItems[itemID]; ok {
		cp := item
		return &cp, nil
	}
	return nil, nil
}

func (f *fakeGatewayClient) FetchBytes(_ context.Context, _ string) ([]byte, string, error) {
	return nil, "", nil
}

func (f *fakeGatewayClient) Preferences(_ context.Context) (*gateway.UserPreferences, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.prefs == nil {
		p := session.DefaultPreferences()
		return &p, false, nil
	}
	p := *f.prefs
	return &p, true, nil
}

func (f *fakeGatewayClient) PatchPreferences(_ context.Context, _ map[string]any) (*gateway.UserPreferences, error) {
	p, _, err := f.Preferences(context.Background())
	return p, err
}

func (f *fakeGatewayClient) CreateSession(_ context.Context, cwd string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.createdSessionNo++
	id := fmt.Sprintf("created-%d", f.createdSessionNo)
	snap := gateway.SessionSnapshot{
		ID:       id,
		Cwd:      cwd,
		Phase:    "idle",
		Model:    gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		Revision: 1,
	}
	f.sessions[id] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) AttachSession(_ context.Context, sessionID string, _ bool) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) DetachSession(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.detachedIDs = append(f.detachedIDs, id)
	return nil
}

func (f *fakeGatewayClient) WatchSession(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.watchedIDs = append(f.watchedIDs, id)
	return nil
}

func (f *fakeGatewayClient) UnwatchSession(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unwatchedIDs = append(f.unwatchedIDs, id)
	return nil
}

func (f *fakeGatewayClient) StopTask(_ context.Context, sessionID, _ string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) RefreshWorkspaceGit(_ context.Context) error { return nil }

func (f *fakeGatewayClient) SessionArchives(_ context.Context) (map[string]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.archives == nil {
		return map[string]int64{}, nil
	}
	out := make(map[string]int64, len(f.archives))
	for k, v := range f.archives {
		out[k] = v
	}
	return out, nil
}

func (f *fakeGatewayClient) PatchSessionArchives(_ context.Context, archive, unarchive []string) (map[string]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.archives == nil {
		f.archives = map[string]int64{}
	}
	for _, id := range archive {
		f.archives[id] = time.Now().UnixMilli()
	}
	for _, id := range unarchive {
		delete(f.archives, id)
	}
	out := make(map[string]int64, len(f.archives))
	for k, v := range f.archives {
		out[k] = v
	}
	return out, nil
}

func (f *fakeGatewayClient) RenameSession(_ context.Context, _ string, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.renamedTo = name
	return nil
}

func (f *fakeGatewayClient) DeleteSession(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.sessions, id)
	return nil
}

func (f *fakeGatewayClient) ContextUsage(_ context.Context, _ string) (*gateway.ContextUsageEstimate, error) {
	return &gateway.ContextUsageEstimate{Used: 18000, Window: 200000}, nil
}

func (f *fakeGatewayClient) SearchFiles(_ context.Context, _, _ string) ([]gateway.FileSearchEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]gateway.FileSearchEntry(nil), f.searchFiles...), nil
}

func (f *fakeGatewayClient) WorkspaceCommands(_ context.Context, _, _ string) (*gateway.WorkspaceCommandsResponse, error) {
	return &gateway.WorkspaceCommandsResponse{Ready: true}, nil
}

func (f *fakeGatewayClient) StageAttachment(_ context.Context, _, _, _ string, _ []byte) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stagedCount++
	return fmt.Sprintf("att-%d", f.stagedCount), nil
}

func (f *fakeGatewayClient) DiscardAttachments(_ context.Context, _ string) error { return nil }

func (f *fakeGatewayClient) GitDiff(_ context.Context, _ string) (*gateway.GitDiff, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.gitDiff, nil
}

func (f *fakeGatewayClient) DoJSON(_ context.Context, method, path string, body any, out any) error {
	if f.doJSONHandler != nil {
		return f.doJSONHandler(method, path, body, out)
	}
	return nil
}

func (f *fakeGatewayClient) Prompt(_ context.Context, sessionID, message, attachmentBatch string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prompts = append(f.prompts, message)
	f.promptBatches = append(f.promptBatches, attachmentBatch)
	snap := f.sessions[sessionID]
	snap.Revision++
	snap.Transcript = append(snap.Transcript, gateway.TranscriptItem{
		ID:      fmt.Sprintf("user-%d", len(f.prompts)),
		Role:    "user",
		Content: []gateway.ContentPart{{Type: "text", Text: message}},
	})
	f.sessions[sessionID] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) Steer(_ context.Context, sessionID, message string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.steers = append(f.steers, message)
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) Abort(_ context.Context, sessionID string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.aborts++
	snap := f.sessions[sessionID]
	snap.Phase = "idle"
	snap.Revision++
	f.sessions[sessionID] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) SetModel(_ context.Context, sessionID string, model gateway.ModelRef) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastModel = model
	snap := f.sessions[sessionID]
	snap.Model = model
	snap.Revision++
	f.sessions[sessionID] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) SetThinkingLevel(_ context.Context, sessionID, level string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastThinking = level
	snap := f.sessions[sessionID]
	snap.ThinkingLevel = level
	snap.Revision++
	f.sessions[sessionID] = snap
	return &snap, nil
}

func (f *fakeGatewayClient) Compact(_ context.Context, sessionID, _ string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.compacts++
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) Reload(_ context.Context, sessionID string) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reloads++
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) RecordAskAnswers(_ context.Context, sessionID, toolCallID string, answers []gateway.AskAnswer) (*gateway.SessionSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recordedAskID = toolCallID
	f.recordedAnswers = append([]gateway.AskAnswer(nil), answers...)
	snap := f.sessions[sessionID]
	return &snap, nil
}

func (f *fakeGatewayClient) RespondExtensionUI(_ context.Context, _ string, resp gateway.ExtensionUIResponse) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.extResponses = append(f.extResponses, resp)
	return nil
}

func (f *fakeGatewayClient) OnEvent(fn func(gateway.ServerEvent)) {
	f.mu.Lock()
	f.onEvent = fn
	f.mu.Unlock()
}

func (f *fakeGatewayClient) OnDisconnect(fn func(error)) {
	f.mu.Lock()
	f.onDisconnect = fn
	f.mu.Unlock()
}

func (f *fakeGatewayClient) emit(ev gateway.ServerEvent) {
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
	st := session.NewTranscriptState(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 1})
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

func TestWorkbenchChineseIMEAndStreamingMarkdown(t *testing.T) {
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ServerID:        "srv-1",
			ProtocolVersion: 1,
			Sessions: []gateway.SessionMetadata{
				{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\pig-mygo`, UpdatedAt: 200},
				{ID: "s2", SessionName: "第二个会话", Cwd: `G:\AICode\other`, UpdatedAt: 100},
			},
		},
		cards: []gateway.SessionCard{
			{ID: "s1", MessageCount: 2, FirstMessage: "帮我检查性能"},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {
				ID:       "s1",
				Name:     "主会话",
				Cwd:      `G:\AICode\pig-mygo`,
				Phase:    "idle",
				Model:    gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
				Revision: 1,
				Transcript: []gateway.TranscriptItem{
					{
						ID:      "u1",
						Role:    "user",
						Content: []gateway.ContentPart{{Type: "text", Text: "你好"}},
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
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(client.serverSnap)
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(client.sessions["s1"])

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

	client.emit(gateway.ServerEvent{
		Type:      "session_progress",
		SessionID: "s1",
		Progress: &gateway.TranscriptProgress{
			Type: "item_started",
			Item: &gateway.TranscriptItem{
				ID:      "a1",
				Role:    "assistant",
				Status:  "streaming",
				Content: []gateway.ContentPart{{Type: "text", Text: "## 原生渲染\n\n支持 **流式 Markdown**"}},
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
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {
				ID:       "s1",
				Name:     "Ask测试",
				Phase:    "idle",
				Revision: 1,
				Transcript: []gateway.TranscriptItem{
					{
						ID:     "a1",
						Role:   "assistant",
						Status: "complete",
						Content: []gateway.ContentPart{{
							Type:       "toolCall",
							ToolCallID: "call-ask-1",
							ToolName:   gateway.AskToolName,
							Input:      askInput,
						}},
					},
					{
						ID:         "t1",
						Role:       "tool",
						ToolCallID: "call-ask-1",
						ToolName:   gateway.AskToolName,
						Status:     "complete",
					},
				},
			},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(client.sessions["s1"])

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

	client.emit(gateway.ServerEvent{
		Type:      "extension_ui_request",
		SessionID: "s1",
		Request: &gateway.ExtensionUIRequest{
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

func TestComposerMentionsSlashModelAndAttachments(t *testing.T) {
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ServerID: "srv-1",
			Sessions: []gateway.SessionMetadata{
				{ID: "s1", SessionName: "工作台", Cwd: `G:\AICode\pig-mygo`, UpdatedAt: 100},
			},
			Models: []gateway.ModelMetadata{
				{Provider: "anthropic", ID: "claude-sonnet-4", Authenticated: true, Reasoning: true, SupportedThinkingLevels: []string{"off", "medium", "high"}},
				{Provider: "openai", ID: "gpt-5", Authenticated: true, Reasoning: true, SupportedThinkingLevels: []string{"off", "high"}},
			},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {
				ID:            "s1",
				Name:          "工作台",
				Cwd:           `G:\AICode\pig-mygo`,
				Phase:         "idle",
				Model:         gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
				ThinkingLevel: "medium",
				Revision:      1,
			},
		},
		searchFiles: []gateway.FileSearchEntry{
			{Path: "apps/desktop/main.go", Kind: "file"},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(client.serverSnap)
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(client.sessions["s1"])

	tt := ui.NewTester(wb.View, 1180, 760)
	if err := tt.Click("anthropic/claude-sonnet-4"); err != nil {
		t.Fatalf("open model picker: %v", err)
	}
	if err := tt.Click("openai/gpt-5"); err != nil {
		t.Fatalf("select gpt-5: %v", err)
	}
	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return client.lastModel.ID == "gpt-5"
	})

	if err := tt.Click("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("看看 @main")
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("apps/desktop/main.go")
	})
	if err := tt.Click("apps/desktop/main.go"); err != nil {
		t.Fatalf("pick mention: %v", err)
	}
	if wb.hub.Draft != "看看 @apps/desktop/main.go " {
		t.Fatalf("unexpected draft after mention pick: %q", wb.hub.Draft)
	}

	wb.hub.StageBytes("shot.png", "image/png", []byte{1, 2, 3, 4})
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("shot.png")
	})
	if err := tt.Click("发送"); err != nil {
		t.Fatalf("send with attachment: %v", err)
	}
	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return len(client.prompts) == 1 && client.promptBatches[0] != ""
	})

	wb.hub.Draft = "/comp"
	wb.composer.UpdateTrigger(wb.hub)
	tt.Frame()
	if !tt.HasText("/compact") {
		t.Fatalf("expected /compact slash candidate, got %v", tt.Texts())
	}
	if err := tt.Click("/compact"); err != nil {
		t.Fatalf("click /compact: %v", err)
	}
	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return client.compacts == 1
	})
}

type fakeRuntimeSetup struct {
	mu       sync.Mutex
	status   RuntimeStatus
	launched bool
}

func (f *fakeRuntimeSetup) Snapshot() RuntimeStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeRuntimeSetup) Check() RuntimeStatus {
	return f.Snapshot()
}

func (f *fakeRuntimeSetup) Install(_ []string, mirror string) RuntimeStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status.OK = true
	f.status.Mirror = mirror
	f.status.Checks = []RuntimeCheck{{ID: "node", OK: true, Summary: "Node.js v24.22.1"}}
	return f.status
}

func (f *fakeRuntimeSetup) Cancel() {}

func (f *fakeRuntimeSetup) Launch() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.launched = true
	return nil
}

func TestOnboardingFlow(t *testing.T) {
	client := &fakeGatewayClient{
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {ID: "s1", Name: "主会话", Cwd: `G:\AICode\pig-mygo`, Phase: "idle", Revision: 1},
		},
	}

	setup := &fakeRuntimeSetup{
		status: RuntimeStatus{
			OK:     false,
			Mirror: "official",
			Checks: []RuntimeCheck{{ID: "node", OK: false, Summary: "缺少 Node.js"}},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client, RuntimeSetup: setup})
	wb.ShowOnboarding(setup.status)
	tt := ui.NewTester(wb.View, 1180, 760)
	if !tt.HasText("缺少 Node.js") {
		t.Fatalf("expected onboarding check text, got %v", tt.Texts())
	}
	if err := tt.Click("一键安装缺失组件"); err != nil {
		t.Fatalf("click install: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("启动工作台")
	})
	if err := tt.Click("启动工作台"); err != nil {
		t.Fatalf("click launch: %v", err)
	}
	waitUntil(t, func() bool {
		setup.mu.Lock()
		defer setup.mu.Unlock()
		return setup.launched
	})

	wb.ExitOnboarding()
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(client.sessions["s1"])
	tt.Frame()
	if !tt.HasText("主会话") {
		t.Fatalf("expected workbench view after exiting onboarding, got %v", tt.Texts())
	}
}

func TestSettingsProvidersAndExtensions(t *testing.T) {
	var toggledExtPath string
	client := &fakeGatewayClient{
		doJSONHandler: func(method, path string, body any, out any) error {
			switch {
			case method == "GET" && path == "/api/v1/platform/preferences":
				raw := `{"preferences":{"theme":"dark","notify":true}}`
				return json.Unmarshal([]byte(raw), out)
			case method == "GET" && path == "/api/v1/platform/providers":
				raw := `{"providers":[{"id":"anthropic","name":"Anthropic","status":{"configured":true},"models":[{"id":"claude-sonnet-4","name":"Claude Sonnet 4","enabled":true}]}]}`
				return json.Unmarshal([]byte(raw), out)
			case method == "GET" && strings.HasPrefix(path, "/api/v1/platform/extensions"):
				raw := `{"builtin":[{"path":"builtin/ask","name":"ask","enabled":true}],"extensions":[{"path":"/ext/my-tool","name":"my-tool","enabled":false}]}`
				return json.Unmarshal([]byte(raw), out)
			case method == "PATCH" && path == "/api/v1/platform/extensions/enabled":
				if m, ok := body.(map[string]any); ok {
					toggledExtPath, _ = m["path"].(string)
				}
				return nil
			}
			return nil
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.hub.Connected = true
	tt := ui.NewTester(wb.View, 1180, 760)
	if err := tt.Click("设置"); err != nil {
		t.Fatalf("open settings: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("界面偏好")
	})
	if err := tt.Click("供应商与模型"); err != nil {
		t.Fatalf("open providers tab: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("Anthropic") && tt.HasText("claude-sonnet-4")
	})
	if err := tt.Click("扩展"); err != nil {
		t.Fatalf("open extensions tab: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("my-tool") && tt.HasText("内置扩展")
	})
	_ = toggledExtPath
}

func TestMultiSessionDraftIsolationAndBackgroundLiveRun(t *testing.T) {
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ProtocolVersion: gateway.ProtocolVersion,
			Sessions: []gateway.SessionMetadata{
				{ID: "s1", SessionName: "会话一", Cwd: `G:\AICode\pig-mygo`, UpdatedAt: 200},
				{ID: "s2", SessionName: "会话二", Cwd: `G:\AICode\pig-mygo`, UpdatedAt: 100},
			},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {
				ID:       "s1",
				Name:     "会话一",
				Cwd:      `G:\AICode\pig-mygo`,
				Phase:    "idle",
				Attached: true,
				Revision: 1,
			},
			"s2": {
				ID:       "s2",
				Name:     "会话二",
				Cwd:      `G:\AICode\pig-mygo`,
				Phase:    "idle",
				Attached: true,
				Revision: 1,
			},
		},
	}

	var closeGuard bool
	wb := NewWorkbench(WorkbenchOptions{
		Client: client,
		OnCloseGuard: func(guarded bool) {
			closeGuard = guarded
		},
	})
	wb.Start()
	tt := ui.NewTester(wb.View, 1200, 760)
	waitUntil(t, func() bool {
		tt.Frame()
		return wb.hub.ActiveSessionID == "s1" && !wb.hub.Attaching
	})

	wb.hub.Draft = "s1 未发草稿"
	wb.hub.SaveActiveToBucket()

	wb.hub.SelectSession("s2")
	waitUntil(t, func() bool {
		tt.Frame()
		return wb.hub.ActiveSessionID == "s2" && !wb.hub.Attaching
	})
	if wb.hub.Draft != "" {
		t.Fatalf("expected empty draft on s2, got %q", wb.hub.Draft)
	}
	wb.hub.Draft = "s2 未发草稿"
	wb.hub.SaveActiveToBucket()

	wb.hub.SelectSession("s1")
	waitUntil(t, func() bool {
		tt.Frame()
		return wb.hub.ActiveSessionID == "s1" && !wb.hub.Attaching
	})
	if wb.hub.Draft != "s1 未发草稿" {
		t.Fatalf("expected restored s1 draft, got %q", wb.hub.Draft)
	}

	rawTurn, _ := json.Marshal(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "会话一",
		Cwd:      `G:\AICode\pig-mygo`,
		Phase:    "turn",
		Attached: true,
		Revision: 2,
	})
	client.emit(gateway.ServerEvent{Type: "session_snapshot", Snapshot: rawTurn})
	if !closeGuard {
		t.Fatalf("expected close guard active during s1 turn")
	}

	client.mu.Lock()
	client.detachedIDs = nil
	client.mu.Unlock()

	wb.hub.SelectSession("s2")
	waitUntil(t, func() bool {
		tt.Frame()
		return wb.hub.ActiveSessionID == "s2" && !wb.hub.Attaching
	})
	client.mu.Lock()
	for _, id := range client.detachedIDs {
		if id == "s1" {
			client.mu.Unlock()
			t.Fatalf("running session s1 must stay attached in background")
		}
	}
	client.mu.Unlock()
	if !closeGuard {
		t.Fatalf("expected close guard to remain active while s1 runs in background")
	}
	if !wb.hub.IsSessionRunning("s1") {
		t.Fatalf("expected s1 reported as running in background")
	}

	client.emit(gateway.ServerEvent{
		Type:      "session_progress",
		SessionID: "s1",
		Progress: &gateway.TranscriptProgress{
			Type: "item_started",
			Item: &gateway.TranscriptItem{
				ID:      "bg-a1",
				Role:    "assistant",
				Status:  "streaming",
				Content: []gateway.ContentPart{{Type: "text", Text: "后台完成的内容"}},
			},
		},
	})

	doneSnap := gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "会话一",
		Cwd:      `G:\AICode\pig-mygo`,
		Phase:    "idle",
		Attached: true,
		Revision: 3,
		Transcript: []gateway.TranscriptItem{
			{ID: "bg-a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "后台完成的内容"}}},
		},
	}
	client.mu.Lock()
	client.sessions["s1"] = doneSnap
	client.mu.Unlock()
	rawDone, _ := json.Marshal(doneSnap)
	client.emit(gateway.ServerEvent{Type: "session_snapshot", Snapshot: rawDone})

	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		for _, id := range client.detachedIDs {
			if id == "s1" {
				return true
			}
		}
		return false
	})
	if closeGuard {
		t.Fatalf("expected close guard cleared after background session finishes")
	}

	wb.hub.SelectSession("s1")
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("后台完成的内容")
	})
}

func TestSessionFileChangedIncrementalAppend(t *testing.T) {
	var seenKnown, seenAfter string
	callCount := 0
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ProtocolVersion: gateway.ProtocolVersion,
			Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "外部同步", Cwd: `G:\AICode\pig-mygo`}},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {ID: "s1", Name: "外部同步", Cwd: `G:\AICode\pig-mygo`, Phase: "idle", Revision: 1},
		},
		transcriptPages: func(sessionID, known, after string) (*gateway.TranscriptPageResponse, error) {
			callCount++
			seenKnown = known
			seenAfter = after
			if callCount == 1 {
				return &gateway.TranscriptPageResponse{
					Items:   []gateway.TranscriptItem{{ID: "m1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "第一条"}}}},
					Version: "v1",
					Timings: []gateway.TurnTiming{{UserID: "m1", StartedAt: 1000, Outcome: "complete", EndedAt: 2500}},
				}, nil
			}
			return &gateway.TranscriptPageResponse{
				Append:  []gateway.TranscriptItem{{ID: "m2", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "外部追加回复"}}}},
				Version: "v2",
				Timings: []gateway.TurnTiming{{UserID: "m1", StartedAt: 1000, Outcome: "complete", EndedAt: 2500}},
			}, nil
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.Start()
	tt := ui.NewTester(wb.View, 1200, 760)
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("第一条")
	})

	client.emit(gateway.ServerEvent{Type: "session_file_changed", SessionID: "s1"})
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("外部追加回复")
	})
	if seenKnown != "v1" || seenAfter != "1:m1" {
		t.Fatalf("expected incremental query known=v1 after=1:m1, got known=%q after=%q", seenKnown, seenAfter)
	}
	if len(wb.hub.ActiveTimings()) != 1 || wb.hub.ActiveTimings()[0].UserID != "m1" {
		t.Fatalf("expected turn timings preserved, got %+v", wb.hub.ActiveTimings())
	}
}

func TestPreferencesSyncAndQueuedPromptDrain(t *testing.T) {
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ProtocolVersion: gateway.ProtocolVersion,
			Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "队列测试", Cwd: `G:\AICode\pig-mygo`}},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {ID: "s1", Name: "队列测试", Cwd: `G:\AICode\pig-mygo`, Phase: "turn", Attached: true, Revision: 1},
		},
	}
	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.Start()
	tt := ui.NewTester(wb.View, 1200, 760)
	waitUntil(t, func() bool {
		tt.Frame()
		return wb.hub.ActiveSessionID == "s1" && !wb.hub.Attaching
	})

	wb.hub.PushPromptHistory("s1", "历史一")
	wb.hub.PushPromptHistory("s1", "历史二")
	wb.hub.Draft = "当前草稿"
	if prev, ok := wb.hub.NavigatePromptHistory(-1); !ok || prev != "历史二" {
		t.Fatalf("expected 历史二, got %q (%v)", prev, ok)
	}
	if prev, ok := wb.hub.NavigatePromptHistory(-1); !ok || prev != "历史一" {
		t.Fatalf("expected 历史一, got %q (%v)", prev, ok)
	}
	if next, ok := wb.hub.NavigatePromptHistory(1); !ok || next != "历史二" {
		t.Fatalf("expected 历史二, got %q (%v)", next, ok)
	}
	if next, ok := wb.hub.NavigatePromptHistory(1); !ok || next != "当前草稿" {
		t.Fatalf("expected restored draft 当前草稿, got %q (%v)", next, ok)
	}

	client.emit(gateway.ServerEvent{
		Type: "preferences_changed",
		Preferences: &gateway.UserPreferences{
			Theme:     "dark",
			ChatWidth: "wide",
		},
	})
	if wb.hub.ThemeOverride != 2 || session.ChatMaxWidth(wb.hub.Prefs.ChatWidth) != 960 {
		t.Fatalf("expected dark theme & wide width, got themeOverride=%d width=%v", wb.hub.ThemeOverride, session.ChatMaxWidth(wb.hub.Prefs.ChatWidth))
	}

	wb.hub.EnqueuePrompt("s1", "排队里的下一条", "", nil)
	rawIdle, _ := json.Marshal(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "队列测试",
		Cwd:      `G:\AICode\pig-mygo`,
		Phase:    "idle",
		Attached: true,
		Revision: 2,
	})
	client.emit(gateway.ServerEvent{Type: "session_snapshot", Snapshot: rawIdle})

	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return len(client.prompts) == 1 && client.prompts[0] == "排队里的下一条"
	})
}

func TestTranscriptGroupedToolsAskRecordAndFullOutput(t *testing.T) {
	now := time.Now().UnixMilli()
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ProtocolVersion: gateway.ProtocolVersion,
			Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "复杂对话", Cwd: `G:\AICode\pig-mygo`}},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {
				ID:       "s1",
				Name:     "复杂对话",
				Cwd:      `G:\AICode\pig-mygo`,
				Phase:    "idle",
				Attached: true,
				Revision: 1,
				Transcript: []gateway.TranscriptItem{
					{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "检查并修改 app.go"}}, Timestamp: now - 5000},
					{
						ID:        "a1",
						Role:      "assistant",
						Status:    "complete",
						Timestamp: now - 4000,
						Content: []gateway.ContentPart{
							{Type: "thinking", Thinking: "先读再改"},
							{Type: "toolCall", ToolCallID: "tc-read", ToolName: "read", Input: json.RawMessage(`{"path":"apps/desktop/nativeui/app.go"}`)},
							{Type: "toolCall", ToolCallID: "tc-edit", ToolName: "edit", Input: json.RawMessage(`{"path":"apps/desktop/nativeui/app.go","oldText":"old","newText":"new1\nnew2"}`)},
						},
					},
					{
						ID:         "tr-read",
						Role:       "tool",
						ToolCallID: "tc-read",
						ToolName:   "read",
						Status:     "complete",
						Truncated:  true,
						Content:    []gateway.ContentPart{{Type: "text", Text: "截断预览"}},
						Timestamp:  now - 3500,
					},
					{
						ID:         "tr-edit",
						Role:       "tool",
						ToolCallID: "tc-edit",
						ToolName:   "edit",
						Status:     "complete",
						Content:    []gateway.ContentPart{{Type: "text", Text: "ok"}},
						Timestamp:  now - 3000,
					},
					{
						ID:        "a2",
						Role:      "assistant",
						Status:    "complete",
						Timestamp: now - 2500,
						Content: []gateway.ContentPart{
							{Type: "text", Text: "已经修改完成。"},
							{Type: "toolCall", ToolCallID: "ask-1", ToolName: gateway.AskToolName, Input: json.RawMessage(`{"questions":[{"header":"库","question":"选哪个库？","options":[{"label":"dayjs"},{"label":"date-fns"}]}]}`)},
						},
					},
					{
						ID:         "tr-ask",
						Role:       "tool",
						ToolCallID: "ask-1",
						ToolName:   gateway.AskToolName,
						Status:     "complete",
						Content:    []gateway.ContentPart{{Type: "text", Text: "Asked"}},
						Timestamp:  now - 2000,
					},
					{
						ID:        "u2",
						Role:      "user",
						Content:   []gateway.ContentPart{{Type: "text", Text: "库：dayjs"}},
						Timestamp: now - 1500,
					},
				},
			},
		},
		fullItems: map[string]gateway.TranscriptItem{
			"tr-read": {
				ID:         "tr-read",
				Role:       "tool",
				ToolCallID: "tc-read",
				ToolName:   "read",
				Status:     "complete",
				Truncated:  false,
				Content:    []gateway.ContentPart{{Type: "text", Text: "这是完整拉取的文件输出正文"}},
				Timestamp:  now - 3500,
			},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.Start()
	tt := ui.NewTester(wb.View, 1240, 800)
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("编辑 1 个文件，读 1 次文件") && tt.HasText("已回答") && tt.HasText("dayjs")
	})
	if !tt.HasText("+2") || !tt.HasText("-1") {
		t.Fatalf("expected +2/-1 diff counts in grouped tool summary, got %v", tt.Texts())
	}
	if !tt.HasText("复制") {
		t.Fatalf("expected copy button on assistant message")
	}

	if err := tt.Click("编辑 1 个文件，读 1 次文件"); err != nil {
		t.Fatalf("expand tool group: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("app.go") {
		t.Fatalf("expected expanded tool target app.go, got %v", tt.Texts())
	}
	if err := tt.Click("app.go"); err != nil {
		t.Fatalf("expand read tool step: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("加载完整输出") {
		t.Fatalf("expected load full output button, got %v", tt.Texts())
	}
	if err := tt.Click("加载完整输出"); err != nil {
		t.Fatalf("click load full output: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("这是完整拉取的文件输出正文")
	})
}

func TestComposerQueueEditSteerFavoritesAndBoardKeyboard(t *testing.T) {
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ProtocolVersion: gateway.ProtocolVersion,
			Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "交互测试", Cwd: `G:\AICode\pig-mygo`}},
			Models: []gateway.ModelMetadata{
				{Provider: "anthropic", ID: "claude-sonnet-4", Authenticated: true, Reasoning: true},
				{Provider: "openai", ID: "gpt-5", Authenticated: true},
			},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {
				ID:       "s1",
				Name:     "交互测试",
				Cwd:      `G:\AICode\pig-mygo`,
				Phase:    "turn",
				Model:    gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
				Attached: true,
				Revision: 1,
			},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.Start()
	tt := ui.NewTester(wb.View, 1240, 800)
	waitUntil(t, func() bool {
		tt.Frame()
		return wb.hub.ActiveSessionID == "s1" && !wb.hub.Attaching
	})

	wb.hub.SubmitText("第一条排队")
	tt.Frame()
	if !tt.HasText("待发队列 (1)") || !tt.HasText("第一条排队") {
		t.Fatalf("expected queued prompt panel, got %v", tt.Texts())
	}
	if err := tt.Click("编辑"); err != nil {
		t.Fatalf("click edit queue: %v", err)
	}
	tt.Frame()
	if wb.hub.Draft != "第一条排队" || wb.hub.EditingQueueID == "" {
		t.Fatalf("expected editing queue state, draft=%q id=%q", wb.hub.Draft, wb.hub.EditingQueueID)
	}
	wb.hub.SubmitText("修改后的排队消息")
	tt.Frame()
	if !tt.HasText("修改后的排队消息") {
		t.Fatalf("expected updated queue item text, got %v", tt.Texts())
	}

	if err := tt.Click("引导"); err != nil {
		t.Fatalf("click steer queued item: %v", err)
	}
	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return len(client.steers) == 1 && client.steers[0] == "修改后的排队消息"
	})

	wb.hub.ToggleFavoriteModel("openai", "gpt-5")
	if !session.IsFavoriteModel(wb.hub.Prefs, "openai", "gpt-5") {
		t.Fatalf("expected openai/gpt-5 marked favorite")
	}

	wb.hub.Draft = "我的草稿保留"
	wb.hub.SaveActiveToBucket()
	client.emit(gateway.ServerEvent{
		Type:      "extension_ui_request",
		SessionID: "s1",
		Request: &gateway.ExtensionUIRequest{
			ID:      "sel-kb",
			Method:  "select",
			Title:   "选择发布环境",
			Options: []string{"staging", "prod"},
		},
	})
	tt.Frame()
	if !tt.HasText("选择发布环境") {
		t.Fatalf("expected extension select board")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	waitUntil(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return len(client.extResponses) == 1 && client.extResponses[0].Value != nil && *client.extResponses[0].Value == "prod"
	})
	if wb.hub.Draft != "我的草稿保留" {
		t.Fatalf("expected original draft preserved after board close, got %q", wb.hub.Draft)
	}
}

func TestSidebarSectionsPinSettleFilterAndSearchModal(t *testing.T) {
	t.Setenv("PIG_HOME", t.TempDir())
	client := &fakeGatewayClient{
		serverSnap: gateway.ServerSnapshot{
			ProtocolVersion: gateway.ProtocolVersion,
			Sessions: []gateway.SessionMetadata{
				{ID: "s1", SessionName: "主工作会话", Cwd: `G:\AICode\alpha-app`, UpdatedAt: 300},
				{ID: "s2", SessionName: "设计评审", Cwd: `G:\AICode\beta-kit`, UpdatedAt: 200},
				{ID: "s3", SessionName: "子任务检查", Cwd: `G:\AICode\alpha-app`, ParentSessionID: "s1", UpdatedAt: 250},
			},
		},
		sessions: map[string]gateway.SessionSnapshot{
			"s1": {ID: "s1", Name: "主工作会话", Cwd: `G:\AICode\alpha-app`, Phase: "idle", Attached: true, Revision: 1},
			"s2": {ID: "s2", Name: "设计评审", Cwd: `G:\AICode\beta-kit`, Phase: "idle", Attached: true, Revision: 1},
		},
	}

	wb := NewWorkbench(WorkbenchOptions{Client: client})
	wb.Start()
	tt := ui.NewTester(wb.View, 1280, 800)
	waitUntil(t, func() bool {
		tt.Frame()
		return tt.HasText("主工作会话") && tt.HasText("设计评审") && tt.HasText("+1")
	})

	wb.sidebar.TogglePinned("s2", wb.hub)
	tt.Frame()
	if !tt.HasText("置顶") || !tt.HasText("进行中") {
		t.Fatalf("expected pinned and active section headers, got %v", tt.Texts())
	}

	if err := tt.Click("✓ 完成"); err != nil {
		t.Fatalf("click quick settle on active session: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return len(wb.sidebar.SettledSessions) == 1 && wb.sidebar.SettledSessions[0].ID == "s1"
	})

	if err := tt.Click("已完成 1"); err != nil {
		t.Fatalf("expand settled shelf: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("恢复") {
		t.Fatalf("expected restore button inside expanded settled shelf, got %v", tt.Texts())
	}
	if err := tt.Click("恢复"); err != nil {
		t.Fatalf("click restore settled session: %v", err)
	}
	waitUntil(t, func() bool {
		tt.Frame()
		return len(wb.sidebar.SettledSessions) == 0
	})

	wb.sidebar.ScopeFilter["beta-kit"] = true
	wb.sidebar.Rebuild(wb.hub)
	tt.Frame()
	if len(wb.sidebar.Rows) != 2 || wb.sidebar.Rows[1].Session.ID != "s2" {
		t.Fatalf("expected scope filter to keep only beta-kit in sidebar, got %+v", wb.sidebar.Rows)
	}
	clear(wb.sidebar.ScopeFilter)
	wb.sidebar.Rebuild(wb.hub)

	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !wb.sidebar.SearchModalOpen {
		t.Fatalf("expected Ctrl+K to open search modal")
	}
	wb.sidebar.SearchModalQuery = "评审"
	tt.Frame()
	if !tt.HasText("设计评审") {
		t.Fatalf("expected matching session in search modal, got %v", tt.Texts())
	}
	wb.sidebar.OpenFromSearch("s2", wb.hub)
	waitUntil(t, func() bool {
		tt.Frame()
		return wb.hub.ActiveSessionID == "s2" && !wb.sidebar.SearchModalOpen
	})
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
