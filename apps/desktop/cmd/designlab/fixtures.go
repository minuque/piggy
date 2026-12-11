package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	labCwdMain  = `G:\AICode\pig`
	labCwdOther = `G:\AICode\piggy-mygo`
)

type labModel struct {
	gateway.ModelMetadata
}

func (m labModel) ref() gateway.ModelRef {
	return gateway.ModelRef{Provider: m.Provider, ID: m.ID}
}

var labModels = []labModel{
	{gateway.ModelMetadata{Provider: "anthropic", ID: "claude-opus-5-5", Name: "Claude Opus 5.5", ContextWindow: 200000, MaxTokens: 64000, Reasoning: true, SupportedThinkingLevels: []string{"off", "low", "medium", "high"}, Authenticated: true}},
	{gateway.ModelMetadata{Provider: "anthropic", ID: "claude-sonnet-5-5", Name: "Claude Sonnet 5.5", ContextWindow: 200000, MaxTokens: 64000, Reasoning: true, SupportedThinkingLevels: []string{"off", "low", "medium", "high"}, Authenticated: true}},
	{gateway.ModelMetadata{Provider: "openai", ID: "gpt-5.2", Name: "GPT-5.2", ContextWindow: 400000, Reasoning: true, SupportedThinkingLevels: []string{"minimal", "low", "medium", "high"}, Authenticated: true}},
	{gateway.ModelMetadata{Provider: "google", ID: "gemini-3-pro", Name: "Gemini 3 Pro", ContextWindow: 1000000, Reasoning: true, Authenticated: false}},
}

var labFiles = []gateway.FileSearchEntry{
	{Path: "apps/desktop/main.go", Kind: "file"},
	{Path: "apps/desktop/nativeui/app.go", Kind: "file"},
	{Path: "apps/desktop/nativeui/composer/view.go", Kind: "file"},
	{Path: "apps/desktop/nativeui/transcript", Kind: "directory"},
	{Path: "docs/DESIGN.md", Kind: "file"},
	{Path: "README.md", Kind: "file"},
}

var labCommands = gateway.WorkspaceCommandsResponse{
	Ready: true,
	Skills: []gateway.ComposerCommand{
		{Name: "show-me", Description: "用图解释当前话题"},
		{Name: "grill-me", Description: "追问计划直到没有漏洞"},
	},
	Prompts: []gateway.ComposerCommand{
		{Name: "review", Description: "审查当前改动", ArgumentHint: "<范围>"},
		{Name: "commit", Description: "按规范写提交信息"},
	},
}

var labT0 = time.Now().Add(-2 * time.Hour).UnixMilli()

func ts(minutes int) int64 { return labT0 + int64(minutes)*60_000 }

func userItem(id, text string) gateway.TranscriptItem {
	return gateway.TranscriptItem{ID: id, Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: text}}, Timestamp: time.Now().UnixMilli()}
}

func userAt(id string, at int64, text string) gateway.TranscriptItem {
	it := userItem(id, text)
	it.Timestamp = at
	return it
}

func assistantAt(id string, at int64, parts ...gateway.ContentPart) gateway.TranscriptItem {
	m := labModels[0].ref()
	return gateway.TranscriptItem{
		ID: id, Role: "assistant", Status: "complete", Model: &m, Content: parts, Timestamp: at, CompletedAt: at + 45_000,
		Usage: &gateway.Usage{Input: 4100, Output: 1200, CacheRead: 18000, TotalTokens: 23300, Cost: gateway.UsageCost{Total: 0.054}},
	}
}

func text(s string) gateway.ContentPart { return gateway.ContentPart{Type: "text", Text: s} }
func thinking(s string) gateway.ContentPart {
	return gateway.ContentPart{Type: "thinking", Thinking: s}
}

func call(id, name string, input any) gateway.ContentPart {
	raw, _ := json.Marshal(input)
	return gateway.ContentPart{Type: "toolCall", ToolCallID: id, ToolName: name, Input: raw}
}

func result(callID, name string, at int64, input any, output string, isErr bool) gateway.TranscriptItem {
	raw, _ := json.Marshal(input)
	return gateway.TranscriptItem{
		ID: callID + ":r", Role: "tool", ToolCallID: callID, ToolName: name, Input: raw,
		Status: "complete", IsError: isErr, Content: []gateway.ContentPart{text(output)}, Timestamp: at,
	}
}

func toolPair(id, name string, at int64, input any, output string, isErr bool) (gateway.ContentPart, gateway.TranscriptItem) {
	return call(id, name, input), result(id, name, at, input, output, isErr)
}

func systemItem(id string, ev gateway.SystemEvent) gateway.TranscriptItem {
	return gateway.TranscriptItem{ID: id, Role: "system", Event: &ev, Timestamp: time.Now().UnixMilli()}
}

func systemAt(id string, at int64, ev gateway.SystemEvent) gateway.TranscriptItem {
	it := systemItem(id, ev)
	it.Timestamp = at
	return it
}

func meta(id, name, cwd string, minutesAgo int) gateway.SessionMetadata {
	at := time.Now().Add(-time.Duration(minutesAgo) * time.Minute).UnixMilli()
	return gateway.SessionMetadata{ID: id, SessionName: name, Cwd: cwd, CreatedAt: at - 3_600_000, UpdatedAt: at}
}

const richMarkdown = "## 结论\n\n侧栏和对话区的状态都由 `session.Hub` 驱动，**不需要**改动 `nativeui` 就能接入假数据。\n\n" +
	"### 要点\n\n1. `GatewayClient` 是接口，可以整体替换\n2. 历史走 `TranscriptPage`，实时走 `session_progress`\n   - 增量：`assistant_delta`\n   - 收尾：`item_finished`\n3. 设置页全部经过 `DoJSON`\n\n" +
	"> 引用块：假客户端只模拟协议，不模拟 Pi 的行为。\n\n" +
	"| 场景 | 数据来源 | 交互 |\n| --- | --- | --- |\n| 完整工作台 | 内存会话 | 可发送、可中止 |\n| 连接失败 | `Connect` 返回错误 | 无 |\n| 运行环境引导 | 假安装器 | 可点安装 |\n\n" +
	"```go\nfunc (c *labClient) Prompt(ctx context.Context, id, msg, batch string) (*gateway.SessionSnapshot, error) {\n\treturn c.startTurn(id, msg)\n}\n```\n\n" +
	"```mermaid\nflowchart LR\n  Lab[design-lab] --> WB[Workbench]\n  WB --> Hub[session.Hub]\n  Hub --> Fake[labClient]\n```\n\n" +
	"- [x] 假客户端\n- [x] 场景数据\n- [ ] 截图回归\n\n行内元素：`code`、*斜体*、~~删除线~~、[链接](https://example.com)。"

func richSession() *labSession {
	readCall, readRes := toolPair("c-read", "read", ts(2), map[string]any{"path": `apps\desktop\nativeui\app.go`, "offset": 60, "limit": 40}, "func NewWorkbench(opts WorkbenchOptions) *Workbench {\n\tw := &Workbench{\n\t\tpickDirectory: opts.PickDirectory,\n\t...", false)
	grepCall, grepRes := toolPair("c-grep", "grep", ts(2), map[string]any{"pattern": "GatewayClient", "path": "apps/desktop/nativeui"}, "nativeui/aliases.go:9\nnativeui/app.go:23\nnativeui/session/hub.go:30", false)
	editCall, editRes := toolPair("c-edit", "edit", ts(3), map[string]any{"path": `docs\DESIGN.md`, "oldText": "取值以 design-lab 为准\n旧的浏览器演示页", "newText": "取值以 design-lab 为准\n原生 design-lab：go run ./cmd/designlab\n每个场景一个窗口"}, "Successfully replaced text in docs/DESIGN.md", false)
	writeCall, writeRes := toolPair("c-write", "write", ts(3), map[string]any{"path": `apps\desktop\cmd\designlab\main.go`, "content": "package main\n\nfunc main() {\n\trun()\n}\n"}, "Wrote 5 lines", false)
	bashCall, bashRes := toolPair("c-bash", "bash", ts(4), map[string]any{"command": "go vet ./cmd/designlab"}, "", false)
	failCall, failRes := toolPair("c-fail", "bash", ts(4), map[string]any{"command": "go test ./nativeui/... -run TestMissing"}, "--- FAIL: TestMissing (0.00s)\n    app_test.go:12: expected 3 rows, got 2\nFAIL\nexit status 1", true)
	webCall, webRes := toolPair("c-web", "web_search", ts(5), map[string]any{"query": "mygo ui router gallery example"}, "1. examples/gallery — A tour of the toolkit\n2. docs/ui/router.md", false)
	return &labSession{
		meta: meta("s-rich", "Markdown 与工具调用全集", labCwdMain, 3),
		history: []gateway.TranscriptItem{
			userAt("r-u1", ts(0), "帮我看一下 nativeui 能不能接假数据，顺便把 design-lab 的思路写进文档。\n\n要求：\n- 不改业务代码\n- 能看到所有状态"),
			assistantAt("r-a1", ts(1), thinking("先确认 Workbench 依赖什么。它通过 WorkbenchOptions 拿 Client，Hub 只用 GatewayClient 接口。"), text("我先读入口和接口定义。"), readCall, grepCall),
			readRes, grepRes,
			systemAt("r-e1", ts(1), gateway.SystemEvent{Kind: "model_change", Model: &gateway.ModelRef{Provider: "anthropic", ID: "claude-opus-5-5"}, Previous: json.RawMessage(`{"provider":"anthropic","id":"claude-sonnet-5-5"}`)}),
			systemAt("r-e2", ts(1), gateway.SystemEvent{Kind: "thinking_level_change", ThinkingLevel: "high"}),
			assistantAt("r-a2", ts(3), text("接口可以替换。接下来更新文档并加入口文件。"), editCall, writeCall),
			editRes, writeRes,
			assistantAt("r-a3", ts(4), text("跑一下检查。"), bashCall, failCall, webCall),
			bashRes, failRes, webRes,
			systemAt("r-e3", ts(5), gateway.SystemEvent{Kind: "compaction", TokensBefore: 152300, Summary: "保留了需求、已读文件与失败测试。"}),
			systemAt("r-e4", ts(5), gateway.SystemEvent{Kind: "extension_notice", Level: "warning", Message: "lint 扩展：发现 2 个未使用的导入\napps/desktop/cmd/designlab/main.go:5"}),
			systemAt("r-e5", ts(5), gateway.SystemEvent{Kind: "extension_message", CustomType: "部署预览", Content: []gateway.ContentPart{text("预览已生成：design-lab #42")}}),
			userAt("r-u2", ts(6), "总结一下"),
			assistantAt("r-a4", ts(7), thinking("用户要总结。列出结论、表格、代码和流程图，覆盖所有 Markdown 元素。"), text(richMarkdown)),
		},
	}
}

func streamingSession() *labSession {
	s := &labSession{
		meta: meta("s-stream", "流式输出中", labCwdMain, 1),
		history: []gateway.TranscriptItem{
			userAt("st-u0", ts(10), "先简单介绍一下项目结构"),
			assistantAt("st-a0", ts(11), text("项目分为 `apps/desktop`（Go 原生桌面端）和 `packages/*`（网关与 Pi 扩展）。")),
		},
	}
	s.onAttach = func(c *labClient, id string) {
		c.mu.Lock()
		busy := s.phase != "idle"
		c.mu.Unlock()
		if busy {
			return
		}
		_, _ = c.startScriptedTurn(id, "写一段较长的架构分析，边写边输出", replyScript{
			thinking: "需要一段足够长的回复来观察流式排版：标题、列表、代码块都要在增量中出现。",
			text:     strings.Repeat("## 流式段落\n\n增量解析只处理未闭合的块，前面的段落不会重排。下面是一个代码块：\n\n```go\nfor chunk := range stream {\n\trender(chunk)\n}\n```\n\n- 第一项\n- 第二项\n\n", 4),
			pace:     90 * time.Millisecond,
		})
	}
	return s
}

func queueSession() *labSession {
	s := &labSession{
		meta: meta("s-queue", "待发队列与引导", labCwdMain, 2),
		history: []gateway.TranscriptItem{
			userAt("qu-u0", ts(20), "把 gateway 的 follow-up 队列接上 pi"),
			assistantAt("qu-a0", ts(21), text("好的，先看 runtime 里 prompt 与 steer 的现状。")),
		},
		queue: []gateway.QueuedMessage{
			{ID: "lab-q-steer", Kind: "steer", Text: "镜像里别存 composePrompt 的结果，存 staged 原件", Attachments: []gateway.QueuedAttachment{}},
			{ID: "lab-q-1", Kind: "follow_up", Text: "顺便把设置页的 followUpMode 也加上，和 steeringMode 并列", Attachments: []gateway.QueuedAttachment{}},
			{ID: "lab-q-2", Kind: "follow_up", Text: "这个报错是哪里来的？", Attachments: []gateway.QueuedAttachment{{ID: "lab-att-1", Name: "截图 2026-12-10.png", MimeType: "image/png", Size: 48213}}},
			{ID: "lab-q-3", Kind: "follow_up", Text: "做完跑一遍 pnpm test:e2e 再提交", Attachments: []gateway.QueuedAttachment{}, Held: true},
		},
	}
	s.onAttach = func(c *labClient, id string) {
		c.mu.Lock()
		busy := s.phase != "idle"
		c.mu.Unlock()
		if busy {
			return
		}
		_, _ = c.startScriptedTurn(id, "继续接入队列", replyScript{
			text: strings.Repeat("正在改 `message-queue.ts`：入队、对账、空闲时补发。\n\n", 12),
			pace: 160 * time.Millisecond,
		})
		c.emitSnapshot(id)
	}
	return s
}

func askSession() *labSession {
	allowCustom := false
	input := map[string]any{"questions": []map[string]any{
		{"header": "方案", "question": "design-lab 放在哪里？", "options": []map[string]string{{"label": "cmd/designlab", "description": "独立入口，不进发布构建"}, {"label": "构建标签", "description": "复用主程序，加 designlab 标签"}}},
		{"header": "范围", "question": "第一版要覆盖哪些场景？", "multiSelect": true, "options": []map[string]string{{"label": "完整工作台"}, {"label": "引导页"}, {"label": "错误态"}, {"label": "设置页"}}},
		{"header": "主题", "question": "默认用哪个主题？", "allowCustom": allowCustom, "options": []map[string]string{{"label": "跟随系统"}, {"label": "浅色"}, {"label": "深色"}}},
	}}
	raw, _ := json.Marshal(input)
	m := labModels[0].ref()
	return &labSession{
		meta: withAwaiting(meta("s-ask", "等待回答：提问浮板", labCwdMain, 2)),
		history: []gateway.TranscriptItem{
			userAt("ask-u1", ts(20), "帮我规划 design-lab"),
			{ID: "ask-a1", Role: "assistant", Status: "complete", Model: &m, Timestamp: ts(21), Content: []gateway.ContentPart{
				text("开始前需要确认几件事。"),
				{Type: "toolCall", ToolCallID: "ask-call", ToolName: gateway.AskToolName, Input: raw},
			}},
			{ID: "ask-r1", Role: "tool", ToolCallID: "ask-call", ToolName: gateway.AskToolName, Input: raw, Status: "complete", Timestamp: ts(21)},
		},
	}
}

func withAwaiting(m gateway.SessionMetadata) gateway.SessionMetadata {
	m.AwaitingAnswer = true
	return m
}

func extensionSession() *labSession {
	s := &labSession{
		meta: meta("s-ext", "扩展弹板与状态栏", labCwdOther, 8),
		history: []gateway.TranscriptItem{
			userAt("ext-u1", ts(30), "部署到预发环境"),
			assistantAt("ext-a1", ts(31), text("部署扩展需要你确认。")),
		},
	}
	s.onAttach = func(c *labClient, id string) {
		status := "部署中 · 2/5"
		c.emit(gateway.ServerEvent{Type: "extension_ui_request", SessionID: id, Request: &gateway.ExtensionUIRequest{ID: "ext-status", Method: "setStatus", StatusKey: "deploy", StatusText: &status}})
		c.emit(gateway.ServerEvent{Type: "extension_ui_request", SessionID: id, Request: &gateway.ExtensionUIRequest{ID: "ext-widget", Method: "setWidget", WidgetKey: "deploy", WidgetLines: []string{"构建镜像 ✓", "推送镜像 …"}, WidgetPlacement: "aboveEditor"}})
		c.emit(gateway.ServerEvent{Type: "extension_ui_request", SessionID: id, Request: &gateway.ExtensionUIRequest{ID: fmt.Sprintf("ext-confirm-%d", time.Now().UnixNano()), Method: "confirm", Title: "部署到 staging？", Message: "将覆盖当前 staging 上的 v0.2.1。"}})
	}
	return s
}

func retrySession() *labSession {
	return &labSession{
		meta:     meta("s-retry", "重试中：接口过载", labCwdMain, 4),
		phase:    "turn",
		activity: &gateway.SessionActivity{Kind: "retry", Attempt: 2, MaxAttempts: 5, RetryAt: time.Now().Add(10 * time.Minute).UnixMilli(), ErrorMessage: "529 overloaded_error: Overloaded"},
		history:  []gateway.TranscriptItem{userAt("re-u1", ts(40), "继续上次的重构")},
	}
}

func compactingSession() *labSession {
	return &labSession{
		meta:     meta("s-compact", "自动压缩中", labCwdMain, 5),
		phase:    "compacting",
		activity: &gateway.SessionActivity{Kind: "compaction", Reason: "上下文接近上限（92%）"},
		history: []gateway.TranscriptItem{
			userAt("cp-u1", ts(45), "把所有测试跑一遍"),
			assistantAt("cp-a1", ts(46), text("测试全部通过。")),
		},
	}
}

func errorSession() *labSession {
	m := labModels[0].ref()
	return &labSession{
		meta: meta("s-error", "回合出错与中止", labCwdMain, 15),
		history: []gateway.TranscriptItem{
			userAt("er-u1", ts(50), "生成发布说明"),
			{ID: "er-a1", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: "401 authentication_error: invalid x-api-key", Timestamp: ts(51), Content: []gateway.ContentPart{text("正在整理提交记录")}},
			systemAt("er-e1", ts(52), gateway.SystemEvent{Kind: "compaction_failed", ErrorMessage: "压缩失败：模型返回空摘要"}),
			userAt("er-u2", ts(53), "再试一次，写长一点"),
			{ID: "er-a2", Role: "assistant", Status: "aborted", Model: &m, StopReason: "aborted", Timestamp: ts(54), Content: []gateway.ContentPart{text("## v0.2.2\n\n- 侧栏新增更新按钮\n- 关于页")}},
			systemAt("er-e2", ts(55), gateway.SystemEvent{Kind: "extension_notice", Level: "error", Message: "release-notes 扩展崩溃：TypeError: cannot read properties of undefined"}),
		},
	}
}

func retryRecoveredSession() *labSession {
	m := labModels[0].ref()
	raw := "429: {\"message\":\"Provider returned error\",\"code\":429,\"metadata\":{\"raw\":\"meta/muse-ember-1.1:free is temporarily rate-limited upstream\"}}"
	return &labSession{
		meta: meta("s-retry-ok", "重试两次后恢复", labCwdMain, 6),
		history: []gateway.TranscriptItem{
			userAt("rk-u1", ts(61), "确认 v0.3.3 并发布"),
			{ID: "rk-a1", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(62)},
			{ID: "rk-a2", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(63)},
			assistantAt("rk-a3", ts(64), text("检查通过，已推送。")),
		},
	}
}

func retryFailedSession() *labSession {
	m := labModels[0].ref()
	raw := "429: {\"message\":\"Provider returned error\",\"code\":429,\"metadata\":{\"raw\":\"meta/muse-ember-1.1:free is temporarily rate-limited upstream\"}}"
	return &labSession{
		meta: meta("s-retry-fail", "重试耗尽仍失败", labCwdMain, 7),
		history: []gateway.TranscriptItem{
			userAt("rf-u1", ts(71), "生成发布说明"),
			{ID: "rf-a1", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(72)},
			{ID: "rf-a2", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(73)},
			{ID: "rf-a3", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(74)},
		},
	}
}

func historyFailedSession() *labSession {
	return &labSession{
		meta:       meta("s-histfail", "历史记录读取失败", labCwdOther, 60),
		historyErr: "读取会话文件失败：unexpected end of JSON input (line 214)",
	}
}

func tasksSession() *labSession {
	exit0, exit1 := 0, 1
	now := time.Now().UnixMilli()
	tasks := []gateway.TaskInfo{
		{ID: "t1", Kind: "agent", Description: "审查 composer", Status: "running", StartedAt: now - 90_000, SessionID: "s-child", Prompt: "审查 composer 的输入法处理", Steps: []string{"读取 composer/view.go", "运行 IME 测试"}},
		{ID: "t2", Kind: "bash", Description: "pnpm test:e2e", Status: "running", StartedAt: now - 40_000, Command: "pnpm test:e2e", Output: "✓ onboarding\n✓ sidebar\n… streaming"},
		{ID: "t3", Kind: "bash", Description: "go vet", Status: "completed", StartedAt: now - 300_000, CompletedAt: now - 280_000, Command: "go vet ./...", ExitCode: &exit0},
		{ID: "t4", Kind: "bash", Description: "lint", Status: "failed", StartedAt: now - 200_000, CompletedAt: now - 190_000, Command: "pnpm lint", ExitCode: &exit1, Error: "3 errors found"},
		{ID: "t5", Kind: "agent", Description: "整理文档", Status: "queued", Prompt: "整理 docs 目录"},
	}
	history := []gateway.TranscriptItem{
		userAt("tk-u1", ts(60), "并行检查三个包"),
		assistantAt("tk-a1", ts(61), text("已启动后台任务。")),
	}
	for i := range tasks {
		history = append(history, gateway.TranscriptItem{ID: "tk-" + tasks[i].ID, Role: "task", Task: &tasks[i], Timestamp: ts(61)})
	}
	return &labSession{meta: meta("s-tasks", "后台任务与子代理", labCwdMain, 6), history: history, tasks: tasks}
}

func childSession() *labSession {
	s := &labSession{
		meta: meta("s-child", "子代理：审查 composer", labCwdMain, 6),
		history: []gateway.TranscriptItem{
			userAt("ch-u1", ts(62), "审查 composer 的输入法处理"),
			assistantAt("ch-a1", ts(63), text("输入法组合期间回车不会提交，逻辑正确。")),
		},
	}
	s.meta.ParentSessionID = "s-tasks"
	s.meta.Subagent = true
	return s
}

func forkSession() *labSession {
	s := &labSession{
		meta: meta("s-fork", "分叉：换个思路并行检查", labCwdMain, 5),
		history: []gateway.TranscriptItem{
			userAt("fk-u1", ts(64), "换成串行检查再试一次"),
			assistantAt("fk-a1", ts(65), text("串行检查完成，三个包都通过。")),
		},
	}
	s.meta.ParentSessionID = "s-tasks"
	return s
}

func longSession() *labSession {
	items := make([]gateway.TranscriptItem, 0, 240)
	for i := range 80 {
		at := ts(100 + i*2)
		items = append(items,
			userAt(fmt.Sprintf("lg-u%d", i), at, fmt.Sprintf("第 %d 轮：解释一下虚拟列表在这一轮的表现", i+1)),
			assistantAt(fmt.Sprintf("lg-a%d", i), at+30_000, text(fmt.Sprintf("### 第 %d 轮\n\n只构建视口内的行，滚动时复用元素。\n\n```go\nrows := visible(%d)\n```", i+1, i))),
		)
	}
	return &labSession{meta: meta("s-long", "长会话（160 条消息）", labCwdOther, 90), history: items}
}

func emptySession() *labSession {
	return &labSession{meta: meta("s-empty", "", labCwdOther, 120)}
}

func labPrefs() gateway.UserPreferences {
	return gateway.UserPreferences{
		Theme:          "system",
		Notify:         true,
		NotifyComplete: true,
		NotifyInput:    true,
		NotifyError:    true,
		UserName:       "Lab",
		Onboarded:      true,
		FavoriteModels: []string{"anthropic/claude-opus-5-5"},
	}
}

func labSettings() map[string]any {
	envSrc := "environment"
	storedSrc := "stored"
	openaiHint := "8f2a"
	openrouterModels := []gateway.ProviderModelItem{
		{ID: "anthropic/claude-opus-5-5", Name: "Claude Opus 5.5", Reasoning: true, ContextWindow: 200000, MaxTokens: 64000, Cost: &gateway.ModelCostView{Input: 15, Output: 75}, Enabled: true},
		{ID: "openai/gpt-5.2", Name: "GPT-5.2", Reasoning: true, ContextWindow: 400000, MaxTokens: 32000, Cost: &gateway.ModelCostView{Input: 5, Output: 15}, Enabled: true},
		{ID: "google/gemini-2.5-pro", Name: "Gemini 2.5 Pro", Reasoning: true, ContextWindow: 1000000, MaxTokens: 65536, Enabled: true},
		{ID: "deepseek/deepseek-v4-pro", Name: "DeepSeek V4 Pro", Reasoning: true, ContextWindow: 128000, MaxTokens: 16384, Enabled: true},
		{ID: "alibaba/qwen-3-32b", Name: "Qwen 3 32B", Reasoning: true, ContextWindow: 128000, Enabled: true},
		{ID: "z-ai/glm-5.2", Name: "GLM 5.2", Reasoning: true, ContextWindow: 128000, Enabled: true},
		{ID: "moonshotai/kimi-k2.7-code", Name: "Kimi K2.7 Code", Reasoning: true, ContextWindow: 256000, Enabled: true},
		{ID: "minimaxai/minimax-m3", Name: "MiniMax M3", Reasoning: false, ContextWindow: 128000, Enabled: true},
		{ID: "x-ai/grok-4.6", Name: "Grok 4.6", Reasoning: true, ContextWindow: 256000, Enabled: true},
		{ID: "meta-llama/muse-spark-1.2", Name: "Muse Spark 1.2", Reasoning: false, ContextWindow: 128000, Enabled: false},
	}
	anthropic := providerItem("anthropic", "Anthropic", true, &envSrc, nil, true, true, labModels[0], labModels[1])
	openai := providerItem("openai", "OpenAI", true, &storedSrc, &openaiHint, true, true, labModels[2])
	openrouter := gateway.ProviderItem{
		ID:           "openrouter",
		Name:         "OpenRouter",
		Kind:         "builtin",
		Capabilities: gateway.ProviderCapabilitiesView{APIKey: true, OAuth: true},
		Models:       openrouterModels,
	}
	openrouter.Status.Configured = true
	openrouter.Status.Source = &storedSrc
	google := providerItem("google", "Google", false, nil, nil, true, false, labModels[3])
	customProv := gateway.ProviderItem{
		ID:      "local-proxy",
		Name:    "Local Proxy",
		Kind:    "custom",
		BaseURL: "http://127.0.0.1:8080/v1",
		API:     "openai-completions",
		Models: []gateway.ProviderModelItem{
			{ID: "claude-sonnet-4", Name: "Claude Sonnet 4", Reasoning: true, ContextWindow: 200000, MaxTokens: 16384, Enabled: true},
		},
	}
	customProv.Status.Configured = true
	customProv.Status.Source = &storedSrc
	return map[string]any{
		"/api/v1/platform/providers": gateway.ProviderListPayload{
			Providers:          []gateway.ProviderItem{anthropic, openai, openrouter, google, customProv},
			DefaultModel:       &gateway.DefaultModelView{Provider: "anthropic", ID: "claude-opus-5-5", ThinkingLevel: "medium"},
			CompactionDefaults: &gateway.CompactionDefaultsView{ReserveTokens: 16384, KeepRecentTokens: 20000},
		},
		"/api/v1/platform/preferences": gateway.PreferencesResponse{Exists: true, File: `C:\Users\lab\.piggy\preferences.json`},
		"/api/v1/platform/keybindings": labKeybindings(),
		"/api/v1/platform/pi-settings": gateway.PiSettingsPayload{File: `C:\Users\lab\.pi\settings.json`, SteeringMode: "one-at-a-time", FollowUpMode: "one-at-a-time", Transport: "sse"},
		"/api/v1/platform/mcp": gateway.McpScopePayload{
			File: `C:\Users\lab\.pi\mcp.json`,
			Servers: []gateway.McpServerItem{
				{Name: "github", Transport: "stdio", Enabled: true, Exposure: "codemode", Config: map[string]any{
					"command":      "npx",
					"args":         []any{"-y", "@modelcontextprotocol/server-github"},
					"toolExposure": map[string]any{"github__search_code": "deferred"},
				}},
				{Name: "linear", Transport: "http", Enabled: false, Exposure: "deferred", Config: map[string]any{"url": "https://mcp.linear.app/mcp"}},
			},
			Inherited: []gateway.McpServerItem{{Name: "filesystem", Transport: "stdio", Enabled: true, Exposure: "direct"}},
		},
		"/api/v1/platform/mcp/probes": map[string]any{"probes": map[string]any{
			"github": map[string]any{"status": "ok", "tools": []map[string]string{
				{"name": "github__list_issues", "description": "List issues in a repository with optional state and label filters."},
				{"name": "github__create_pull_request", "description": "Create a new pull request in a GitHub repository."},
				{"name": "github__get_file_contents", "description": "Get the contents of a file or directory from a GitHub repository."},
				{"name": "github__search_code", "description": "Search for code across GitHub repositories."},
			}},
			"linear":     map[string]any{"status": "disabled"},
			"filesystem": map[string]any{"status": "error", "error": "spawn npx ENOENT"},
		}},
		"/api/v1/platform/extensions": gateway.ExtensionScopePayload{
			Builtin:    []gateway.ExtensionItem{{Path: "builtin:ask", Name: "ask-user-question", Source: "builtin", Scope: "global", PiEnabled: true, Enabled: true}},
			Extensions: []gateway.ExtensionItem{{Path: `C:\Users\lab\.pi\extensions\deploy.ts`, Name: "deploy", Source: "local", Scope: "global", PiEnabled: true, Enabled: true}, {Path: `C:\Users\lab\.pi\extensions\lint.ts`, Name: "lint", Source: "local", Scope: "global", PiEnabled: true, Enabled: false}},
		},
		"/api/v1/platform/skill-settings": gateway.SkillScopePayload{
			Skills:              []gateway.SkillItem{{Name: "show-me", Description: "用图解释当前话题", FilePath: `C:\Users\lab\.pi\skills\show-me\SKILL.md`, Enabled: true}, {Name: "grill-me", Description: "追问计划", FilePath: `C:\Users\lab\.pi\skills\grill-me\SKILL.md`, Enabled: false}},
			EnableSkillCommands: true,
		},
		"/api/v1/platform/prompt-settings": gateway.PromptScopePayload{
			Prompts: []gateway.PromptTemplateItem{{Name: "review", Description: "审查当前改动", FilePath: `C:\Users\lab\.pi\prompts\review.md`, Enabled: true}},
		},
	}
}

func providerItem(id, name string, configured bool, source, hint *string, apiKey, oauth bool, models ...labModel) gateway.ProviderItem {
	p := gateway.ProviderItem{
		ID:           id,
		Name:         name,
		Kind:         "builtin",
		Capabilities: gateway.ProviderCapabilitiesView{APIKey: apiKey, OAuth: oauth},
	}
	p.Status.Configured = configured
	p.Status.Source = source
	p.Status.Hint = hint
	for _, m := range models {
		p.Models = append(p.Models, gateway.ProviderModelItem{ID: m.ID, Name: m.Name, Reasoning: m.Reasoning, ContextWindow: m.ContextWindow, MaxTokens: m.MaxTokens, Enabled: true})
	}
	return p
}

func fullWorld() labWorld {
	return labWorld{
		prefs:    labPrefs(),
		settings: labSettings(),
		sessions: []*labSession{
			richSession(),
			streamingSession(),
			queueSession(),
			askSession(),
			retrySession(),
			retryRecoveredSession(),
			retryFailedSession(),
			compactingSession(),
			tasksSession(),
			childSession(),
			forkSession(),
			extensionSession(),
			errorSession(),
			historyFailedSession(),
			longSession(),
			emptySession(),
		},
	}
}

func emptyWorld() labWorld {
	return labWorld{prefs: labPrefs(), settings: labSettings()}
}

func failedWorld() labWorld {
	return labWorld{prefs: labPrefs(), connectErr: "dial tcp 127.0.0.1:47821: connectex: No connection could be made because the target machine actively refused it."}
}
func labKeybindings() gateway.KeybindingsView {
	defaults := []gateway.Keybinding{
		{ID: "piggy.search", Defaults: []string{"ctrl+k", "super+k"}},
		{ID: "piggy.session.new", Defaults: []string{"ctrl+n", "super+n"}},
		{ID: "piggy.sidebar.toggle", Defaults: []string{"ctrl+b", "super+b"}},
		{ID: "piggy.settings.toggle", Defaults: []string{"ctrl+,", "super+,"}},
		{ID: "piggy.view.chat", Defaults: []string{"ctrl+1", "super+1"}},
		{ID: "piggy.view.files", Defaults: []string{"ctrl+2", "super+2"}},
		{ID: "piggy.view.git", Defaults: []string{"ctrl+3", "super+3"}},
		{ID: "piggy.view.previous", Defaults: []string{"ctrl+left"}},
		{ID: "piggy.view.next", Defaults: []string{"ctrl+right"}},
		{ID: "piggy.session.previousActive", Defaults: []string{"ctrl+up"}},
		{ID: "piggy.session.nextActive", Defaults: []string{"ctrl+down"}},
		{ID: "piggy.interrupt", Defaults: []string{"escape"}},
		{ID: "piggy.model.next", Defaults: []string{"ctrl+p"}},
		{ID: "piggy.model.previous", Defaults: []string{"alt+p"}},
		{ID: "piggy.thinking.cycle", Defaults: []string{"shift+tab"}},
	}
	for i := range defaults {
		defaults[i].Keys = defaults[i].Defaults
	}
	return gateway.KeybindingsView{File: `C:\Users\lab\.piggy\keybindings.json`, Bindings: defaults}
}
