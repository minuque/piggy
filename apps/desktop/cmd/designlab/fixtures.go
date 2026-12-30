package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const (
	labCwdMain  = `G:\AICode\piggy`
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

func ts(minutes int) int64 { return labT0 + int64(minutes)*60_000 }

func userItem(id, text string) gateway.TranscriptItem {
	return gateway.TranscriptItem{ID: id, Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: text}}, Timestamp: labNow().UnixMilli()}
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
	return gateway.TranscriptItem{ID: id, Role: "system", Event: &ev, Timestamp: labNow().UnixMilli()}
}

func systemAt(id string, at int64, ev gateway.SystemEvent) gateway.TranscriptItem {
	it := systemItem(id, ev)
	it.Timestamp = at
	return it
}

func shellAt(id string, at int64, command, output string, exitCode int, exclude bool) gateway.TranscriptItem {
	return gateway.TranscriptItem{
		ID:                 id,
		Role:               "shell",
		Command:            command,
		Output:             output,
		Status:             "complete",
		ExitCode:           &exitCode,
		ExcludeFromContext: exclude,
		Timestamp:          at,
	}
}

func meta(id, name, cwd string, minutesAgo int) gateway.SessionMetadata {
	at := labNow().Add(-time.Duration(minutesAgo) * time.Minute).UnixMilli()
	return gateway.SessionMetadata{ID: id, SessionName: name, Cwd: cwd, CreatedAt: at - 3_600_000, UpdatedAt: at}
}

const richMarkdown = "## 结论\n\n侧栏和对话区的状态都由 `session.Hub` 驱动，**不需要**改动 `nativeui` 就能接入假数据。\n\n" +
	"### 要点\n\n1. `GatewayClient` 是接口，可以整体替换\n2. 历史走 `TranscriptPage`，实时走 `session_progress`\n   - 增量：`assistant_delta`\n   - 收尾：`item_finished`\n3. 设置页全部经过 `DoJSON`\n\n" +
	"> 引用块：假客户端只模拟协议，不模拟 Pi 的行为。\n\n" +
	"| 场景 | 数据来源 | 交互 |\n| --- | --- | --- |\n| 完整工作台 | 内存会话 | 可发送、可中止 |\n| 连接失败 | `Connect` 返回错误 | 无 |\n| 运行环境引导 | 假安装器 | 可点安装 |\n\n" +
	"```go\nfunc (c *labClient) Prompt(ctx context.Context, id, msg, batch string) (*gateway.SessionSnapshot, error) {\n\treturn c.startTurn(id, msg)\n}\n```\n\n" +
	"```mermaid\nflowchart LR\n  Lab[design-lab] --> WB[Workbench]\n  WB --> Hub[session.Hub]\n  Hub --> Fake[labClient]\n```\n\n" +
	"- [x] 假客户端\n- [x] 场景数据\n- [ ] 截图回归\n\n行内元素：`code`、*斜体*、~~删除线~~、[链接](https://example.com)。"

const longUserMessage = "请按以下清单逐项核对原生工作台的状态覆盖：\n" +
	"1. 侧栏项目分组与置顶排序\n" +
	"2. 会话标题长文本截断与悬停提示\n" +
	"3. 回复流式输出时的自动吸底与手动滚动解绑\n" +
	"4. 用户气泡超过 12 行时的渐隐折叠与展开切换\n" +
	"5. 回复批注引用芯片与文件提及芯片\n" +
	"6. 斜杠命令与技能触发芯片\n" +
	"7. Shell 命令正常退出、排除上下文与非零退出态\n" +
	"8. 模型切换与思考强度变更分割线\n" +
	"9. 自动压缩、上下文交接与分支摘要折叠条\n" +
	"10. 队列消息发送失败与扩展异常提示\n" +
	"11. 外部进程只读跟随提示条与分叉按钮\n" +
	"12. 扩展更新待重载警告条与立即重载按钮\n" +
	"13. 扩展交互对话框 select / confirm / input 三类形态\n" +
	"14. 设置页项目指令与模型参数覆盖表单\n" +
	"15. 用量页配额不可用分组与定价弹窗三态\n" +
	"16. 完成后汇总仍然缺失的界面状态。"

func replyRefLink(sessionID, entryID, label, quote, comment string) string {
	params := url.Values{"text": {quote}}
	if comment != "" {
		params.Set("comment", comment)
	}
	return "[" + label + "](piggy-context://v1/reply/" + sessionID + "/" + entryID + "?" + params.Encode() + ")"
}

func richSession() *labSession {
	readCall, readRes := toolPair("c-read", "read", ts(2), map[string]any{"path": `apps\desktop\nativeui\app.go`, "offset": 60, "limit": 40}, "func NewWorkbench(opts WorkbenchOptions) *Workbench {\n\tw := &Workbench{\n\t\tpickDirectory: opts.PickDirectory,\n\t...", false)
	grepCall, grepRes := toolPair("c-grep", "grep", ts(2), map[string]any{"pattern": "GatewayClient", "path": "apps/desktop/nativeui"}, "nativeui/aliases.go:9\nnativeui/app.go:23\nnativeui/session/hub.go:30", false)
	editCall, editRes := toolPair("c-edit", "edit", ts(3), map[string]any{"path": `docs\DESIGN.md`, "oldText": "取值以 design-lab 为准\n旧的调试入口", "newText": "取值以 design-lab 为准\n原生 design-lab：go run ./cmd/designlab\n每个场景一个窗口"}, "Successfully replaced text in docs/DESIGN.md", false)
	writeCall, writeRes := toolPair("c-write", "write", ts(3), map[string]any{"path": `apps\desktop\cmd\designlab\main.go`, "content": "package main\n\nfunc main() {\n\trun()\n}\n"}, "Wrote 5 lines", false)
	bashCall, bashRes := toolPair("c-bash", "bash", ts(4), map[string]any{"command": "go vet ./cmd/designlab"}, "", false)
	failCall, failRes := toolPair("c-fail", "bash", ts(4), map[string]any{"command": "go test ./nativeui/... -run TestMissing"}, "--- FAIL: TestMissing (0.00s)\n    app_test.go:12: expected 3 rows, got 2\nFAIL\nexit status 1", true)
	webCall, webRes := toolPair("c-web", "web_search", ts(5), map[string]any{"query": "mygo ui router gallery example"}, "1. examples/gallery — A tour of the toolkit\n2. docs/ui/router.md", false)
	termCall, termRes := toolPair("c-term", "terminal_open", ts(5), map[string]any{"command": "pnpm dev", "title": "官网"}, "term-lab-1 \"官网\" · running · listening on :5173\nready in 180 ms", false)
	termRes.Details = json.RawMessage(`{"subject":{"terminalId":"term-lab-1","title":"官网","command":"pnpm dev","status":"running","ports":[5173],"waited":"match"}}`)
	modelCalls, modelResults := labModelTools(ts(6))
	boardCalls, boardResults := labBoardTools(ts(6))
	replyUser := "/skill:show-me 参考 " +
		replyRefLink("s-rich", "r-a4", "状态由 session.Hub 驱动", "侧栏和对话区的状态都由 session.Hub 驱动，不需要改动 nativeui 就能接入假数据。", "把待发队列的状态来源也画进去") +
		" 再检查一下 @apps/desktop/nativeui/app.go 的初始化顺序。"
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
			assistantAt("r-a3", ts(4), text("跑一下检查。"), bashCall, failCall, webCall, termCall),
			bashRes, failRes, webRes, termRes,
			shellAt("r-sh1", ts(4)+20_000, "git status -s", "M apps/desktop/cmd/designlab/fixtures.go\n", 0, false),
			shellAt("r-sh2", ts(4)+30_000, "echo local-only", "local-only\n", 0, true),
			shellAt("r-sh3", ts(4)+40_000, "go test ./cmd/designlab -run TestNone", "testing: warning: no tests to run\nexit status 1\n", 1, false),
			systemAt("r-cmd1", ts(5)-10_000, gateway.SystemEvent{Kind: "command", Command: "/compact"}),
			systemAt("r-e3", ts(5), gateway.SystemEvent{Kind: "compaction", TokensBefore: 152300, Summary: "保留了需求、已读文件与失败测试。"}),
			systemAt("r-br1", ts(5)+10_000, gateway.SystemEvent{Kind: "branch_summary", Summary: "### 分支结论\n\n对比了直接改业务代码与注入 `labClient` 两种方案，决定保留接口替换并补充独立设计实验室入口。"}),
			systemAt("r-e6", ts(5), gateway.SystemEvent{Kind: "context_handoff", TokensBefore: 86200, Summary: "### 目标\n\n让 nativeui 能接假数据，并把 design-lab 的思路写进文档。\n\n### 当前状态\n\n- `docs/DESIGN.md` 已更新\n- 入口文件已建好，`TestMissing` 仍失败\n\n### 待办\n\n- 修复失败测试后重跑检查"}),
			systemAt("r-e4", ts(5), gateway.SystemEvent{Kind: "extension_notice", Level: "warning", Message: "lint 扩展：发现 2 个未使用的导入\napps/desktop/cmd/designlab/main.go:5"}),
			systemAt("r-e5", ts(5), gateway.SystemEvent{Kind: "extension_message", CustomType: "部署预览", Content: []gateway.ContentPart{text("预览已生成：design-lab #42")}}),
			assistantAt("r-a5", ts(6), append([]gateway.ContentPart{text("画两张封面备选，再给反馈分个类。")}, modelCalls...)...),
			modelResults[0], modelResults[1], modelResults[2], modelResults[3],
			assistantAt("r-a6", ts(6), append([]gateway.ContentPart{text("把两层关系画到画板上。")}, boardCalls...)...),
			boardResults[0], boardResults[1],
			userAt("r-u2", ts(6), "总结一下"),
			assistantAt("r-a4", ts(7), thinking("用户要总结。列出结论、表格、代码和流程图，覆盖所有 Markdown 元素。"), text(richMarkdown)),
			userAt("r-u3", ts(8), replyUser),
			assistantAt("r-a7", ts(9), text("`NewWorkbench` 会先创建 `session.Hub`，再绑定待发队列监听器。")),
			userAt("r-u4", ts(10), longUserMessage),
			assistantAt("r-a8", ts(11), text("已收到完整核对清单，正在逐项补齐缺失状态。")),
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
			{ID: "lab-q-4", Kind: "follow_up", Text: "展开前确认设计稿里的折叠行为", Attachments: []gateway.QueuedAttachment{}},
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
		meta:  withAwaiting(meta("s-ask", "提问：已回答记录与等待回答浮板", labCwdMain, 2)),
		phase: "turn",
		history: append(askAnsweredHistory(),
			userAt("ask-u1", ts(26), "再细化一下第二版"),
			gateway.TranscriptItem{ID: "ask-a1", Role: "assistant", Status: "complete", Model: &m, Timestamp: ts(27), Content: []gateway.ContentPart{
				text("开始前需要确认几件事。"),
				{Type: "toolCall", ToolCallID: "ask-call", ToolName: gateway.AskToolName, Input: raw},
			}},
			gateway.TranscriptItem{ID: "ask-r1", Role: "tool", ToolCallID: "ask-call", ToolName: gateway.AskToolName, Input: raw, Status: "running", Timestamp: ts(27)},
		),
	}
}

func askAnsweredHistory() []gateway.TranscriptItem {
	input := map[string]any{"questions": []map[string]any{
		{"header": "方案", "question": "design-lab 放在哪里？", "options": []map[string]string{{"label": "cmd/designlab"}, {"label": "构建标签"}}},
		{"header": "范围", "question": "第一版要覆盖哪些场景？", "multiSelect": true, "options": []map[string]string{{"label": "完整工作台"}, {"label": "引导页"}, {"label": "错误态"}, {"label": "设置页"}}},
		{"header": "策略", "question": "回答卡的长文本与附件怎么展示？", "options": []map[string]string{{"label": "全部直接展示"}, {"label": "折叠后展开"}}},
	}}
	raw, _ := json.Marshal(input)
	custom := "全部直接展示，长回答切成全宽文本块，附件按后缀名显示图标，和消息里的文件链接一致。"
	details, _ := json.Marshal(map[string]any{"answers": []map[string]any{
		{"questionIndex": 0, "question": "design-lab 放在哪里？", "kind": "option", "answer": "cmd/designlab"},
		{"questionIndex": 1, "question": "第一版要覆盖哪些场景？", "kind": "multi", "answer": "断线重连提示", "selected": []string{"完整工作台", "引导页"}},
		{"questionIndex": 2, "question": "回答卡的长文本与附件怎么展示？", "kind": "custom", "answer": custom},
	}})
	reply := "方案：cmd/designlab palette.go\n范围：完整工作台、引导页、断线重连提示 qa-card-spec.png\n策略：" + custom + " design-notes.md\n\n<attached_files>\n" +
		"- design-notes.md — text/markdown — 12288 — " + labCwdMain + `\docs\design-notes.md` + "\n" +
		"- palette.go — text/x-go — 4301 — " + labCwdMain + `\apps\desktop\nativeui\theme\palette.go` + "\n" +
		"- qa-card-spec.png — image/png — 188416 — " + labCwdMain + `\.piggy\attachments\qa-card-spec.png` + "\n" +
		"</attached_files>"
	m := labModels[0].ref()
	return []gateway.TranscriptItem{
		userAt("askd-u1", ts(22), "帮我规划 design-lab"),
		{ID: "askd-a1", Role: "assistant", Status: "complete", Model: &m, Timestamp: ts(23), Content: []gateway.ContentPart{
			text("开始前需要确认几件事。"),
			{Type: "toolCall", ToolCallID: "askd-call", ToolName: gateway.AskToolName, Input: raw},
		}},
		{ID: "askd-r1", Role: "tool", ToolCallID: "askd-call", ToolName: gateway.AskToolName, Input: raw, Details: details, Status: "complete", Timestamp: ts(24),
			Content: []gateway.ContentPart{text(reply)}},
		assistantAt("askd-a2", ts(25), text("收到，按 `cmd/designlab` 起一个独立入口，先覆盖完整工作台与引导页。")),
	}
}

func withAwaiting(m gateway.SessionMetadata) gateway.SessionMetadata {
	m.AwaitingAnswer = true
	return m
}

func extensionSession() *labSession {
	return &labSession{
		meta: meta("s-ext", "扩展弹板与状态栏", labCwdOther, 8),
		history: []gateway.TranscriptItem{
			userAt("ext-u1", ts(30), "部署到预发环境"),
			systemAt("ext-card-kv", ts(30)+200, gateway.SystemEvent{
				Kind:       "extension_message",
				CustomType: "pr-check",
				Content:    []gateway.ContentPart{text("PR 预检摘要：全部通过")},
				Card: &gateway.PiggyUICard{
					Version: 1,
					Kind:    "kv_card",
					Title:   "PR 预检摘要",
					Badge:   "通过",
					Tone:    "success",
					Items: []gateway.PiggyUIKvItem{
						{Label: "改动文件", Value: "6 个"},
						{Label: "单测耗时", Value: "3.4s", Tone: "info"},
						{Label: "契约校验", Value: "TS ↔ Go 一致", Tone: "success"},
					},
					Detail: "packages/gateway/test/extension-ui.test.ts · 12 passed",
				},
			}),
			systemAt("ext-card-diff", ts(30)+400, gateway.SystemEvent{
				Kind:       "extension_message",
				CustomType: "pr-check",
				Card: &gateway.PiggyUICard{
					Version: 1,
					Kind:    "diff_summary",
					Title:   "变更影响审计",
					Files: []gateway.PiggyUIDiffFile{
						{Path: "packages/gateway/src/domains/extensions/resource-loader.ts", Add: 28, Del: 6},
						{Path: "apps/desktop/nativeui/transcript/ext_card.go", Add: 175, Del: 0},
					},
				},
			}),
			systemAt("ext-card-notice", ts(30)+600, gateway.SystemEvent{
				Kind:       "extension_message",
				CustomType: "release-helper",
				Card: &gateway.PiggyUICard{
					Version: 1,
					Kind:    "notice_card",
					Title:   "构建缓存占用偏高",
					Body:    "当前本地缓存 4.2 GB，建议执行清理命令释放空间。",
					Tone:    "warning",
				},
			}),
			assistantAt("ext-a1", ts(31), text("部署扩展需要你选择目标环境。")),
		},
		extUI: &gateway.ExtensionUISnapshot{
			Statuses: map[string]string{"deploy": "部署中 · 2/5", "lint": "lint ✓"},
			Widgets: []gateway.ExtensionUIWidget{
				{Key: "deploy", Lines: []string{"构建镜像 ✓", "推送镜像 …"}, Placement: "aboveEditor"},
			},
			Dialogs: []gateway.ExtensionUIRequest{
				{ID: "ext-select-target", Method: "select", Title: "部署到哪个环境？", Options: []string{"staging", "preview", "production"}},
				{ID: "ext-confirm-staging", Method: "confirm", Title: "部署到 staging？", Message: "将覆盖当前 staging 上的 v0.2.1。"},
				{ID: "ext-input-tag", Method: "input", Title: "输入发布标签", Placeholder: "例如 v0.2.2-rc.1", Prefill: "v0.2.2"},
			},
		},
	}
}

func externalSession() *labSession {
	return &labSession{
		meta:         meta("s-external", "外部进程运行中", labCwdMain, 2),
		externalTurn: true,
		history: []gateway.TranscriptItem{
			userAt("ex-u1", ts(32), "在终端里跑一遍全量构建"),
			assistantAt("ex-a1", ts(33), text("正在由外部 CLI 进程继续执行，当前窗口保持只读跟随。")),
		},
	}
}

func outdatedExtSession() *labSession {
	return &labSession{
		meta:               meta("s-ext-outdated", "扩展已更新待重载", labCwdOther, 3),
		extensionsOutdated: true,
		history: []gateway.TranscriptItem{
			userAt("eo-u1", ts(34), "把新扩展启用起来"),
			assistantAt("eo-a1", ts(35), text("扩展配置已更新，重载当前会话后生效。")),
		},
	}
}

func retrySession() *labSession {
	m := labModels[0].ref()
	raw := "429: {\"message\":\"Provider returned error\",\"code\":429,\"metadata\":{\"raw\":\"meta/muse-ember-1.1:free is temporarily rate-limited upstream\"}}"
	return &labSession{
		meta:     meta("s-retry", "重试：恢复、耗尽与进行中", labCwdMain, 4),
		phase:    "turn",
		activity: &gateway.SessionActivity{Kind: "retry", Attempt: 2, MaxAttempts: 5, RetryAt: time.Now().Add(10 * time.Minute).UnixMilli(), ErrorMessage: "529 overloaded_error: Overloaded"},
		history: []gateway.TranscriptItem{
			userAt("rk-u1", ts(36), "确认 v0.3.3 并发布"),
			{ID: "rk-a1", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(37)},
			{ID: "rk-a2", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(37) + 5_000},
			assistantAt("rk-a3", ts(38), text("检查通过，已推送。")),
			userAt("rf-u1", ts(38)+10_000, "生成发布说明"),
			{ID: "rf-a1", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(39)},
			{ID: "rf-a2", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(39) + 5_000},
			{ID: "rf-a3", Role: "assistant", Status: "error", Model: &m, StopReason: "error", ErrorMessage: raw, Timestamp: ts(39) + 10_000},
			userAt("re-u1", ts(40), "继续上次的重构"),
		},
	}
}

func compactingSession() *labSession {
	return &labSession{
		meta:     meta("s-compact", "自动压缩中", labCwdMain, 5),
		phase:    "compaction",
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
			systemAt("er-e3", ts(56), gateway.SystemEvent{Kind: "queued_send_failed", ErrorMessage: "排队消息发送失败：上游连接已断开"}),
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
	history = append(history, subagentHistory()...)
	return &labSession{meta: meta("s-tasks", "后台任务与子代理", labCwdMain, 6), history: history, tasks: tasks}
}

func subagentSession(id, name, task, answer string, minutesAgo int, model gateway.ModelRef, info gateway.SubagentInfo) *labSession {
	s := &labSession{
		meta:  meta(id, name, labCwdMain, minutesAgo),
		model: model,
		history: []gateway.TranscriptItem{
			userAt(id+"-u1", ts(62), task),
			assistantAt(id+"-a1", ts(63), text(answer)),
		},
	}
	info.Name, info.Model = name, &model
	s.meta.ParentSessionID = "s-tasks"
	s.meta.Subagent = true
	s.meta.SubagentInfo = &info
	return s
}

func subagentSessions() []*labSession {
	own := labModels[0].ref()
	now := time.Now().UnixMilli()
	reviewer := subagentSession("s-child", "reviewer", "审查 composer 的输入法处理", "先读 composer/view.go。", 6, own, gateway.SubagentInfo{
		Outcome:       "idle",
		ThinkingLevel: "high",
		Progress: &gateway.RunProgress{
			Steps: []gateway.RunProgressStep{
				{Tool: "read", Target: "apps/desktop/nativeui/composer/view.go", At: now - 12_000},
				{Tool: "grep", Target: "IME", At: now - 4_000},
			},
		},
	})
	reviewer.phase = "turn"
	return []*labSession{
		reviewer,
		subagentSession("s-sub-e2e", "e2e", "跑完整 e2e 并定位失败", "启动用例时连接断开。", 7, own, gateway.SubagentInfo{Outcome: "failed", ThinkingLevel: "medium", Error: "429 rate limited: retry after 60s"}),
		subagentSession("s-sub-search", "searcher", "找出所有直接写颜色的地方", "没有发现硬编码颜色。", 9, labModels[2].ref(), gateway.SubagentInfo{Outcome: "idle", ThinkingLevel: "low"}),
		subagentSession("s-sub-docs", "docs", "整理 docs 目录", "已合并两份重复说明。", 12, own, gateway.SubagentInfo{Outcome: "stopped", ThinkingLevel: "medium"}),
		subagentSession("s-sub-old", "planner", "拆分任务", "拆成四步。", 40, own, gateway.SubagentInfo{Outcome: "idle", ThinkingLevel: "high"}),
	}
}

func subagentHistory() []gateway.TranscriptItem {
	spawnCall, spawnRes := toolPair("tk-spawn", "subagent_spawn", ts(61), map[string]any{"name": "reviewer", "task": "审查 composer 的输入法处理"}, "Started reviewer on anthropic/claude-opus-5-5.", false)
	spawnRes.Details = json.RawMessage(`{"subject":{"name":"reviewer","sessionId":"s-child","state":"working"}}`)
	spawnSendCall, spawnSendRes := toolPair("tk-spawn-send", "subagent_send", ts(61), map[string]any{"to": "reviewer", "message": "顺便看一下中文候选词确认"}, "Sent to reviewer.", false)
	spawnSendRes.Details = json.RawMessage(`{"subject":{"name":"reviewer","sessionId":"s-child","state":"working"}}`)
	e2eCall, e2eRes := toolPair("tk-e2e", "subagent_spawn", ts(61), map[string]any{"name": "e2e", "task": "跑完整 e2e 并定位失败"}, "Started e2e on anthropic/claude-opus-5-5.", false)
	e2eRes.Details = json.RawMessage(`{"subject":{"name":"e2e","sessionId":"s-sub-e2e","state":"failed"}}`)
	searchCall, searchRes := toolPair("tk-search", "subagent_spawn", ts(61), map[string]any{"name": "searcher", "task": "找出 nativeui 里所有直接写颜色和字号的地方：列出文件、行号和应该换成的 token，说明哪些是有意为之、哪些需要改。不要修改任何文件，引用具体路径，把同一类问题归到一起；拿不准的单独列出来并写清疑点，最后给出处理顺序、预计影响的界面，以及改完后需要重新截图确认的场景。"}, "Started searcher on openai/gpt.", false)
	searchRes.Details = json.RawMessage(`{"subject":{"name":"searcher","sessionId":"s-sub-search","state":"working"}}`)
	sendCall, sendRes := toolPair("tk-send", "subagent_send", ts(61), map[string]any{"to": "searcher", "message": "再查一遍 theme 目录"}, "Sent to searcher.", false)
	sendRes.Details = json.RawMessage(`{"subject":{"name":"searcher","sessionId":"s-sub-search","state":"working"}}`)
	stopCall, stopRes := toolPair("tk-stop", "subagent_stop", ts(61), map[string]any{"name": "docs"}, "docs · stopped", false)
	stopRes.Details = json.RawMessage(`{"subject":{"name":"docs","sessionId":"s-sub-docs","state":"stopped"}}`)
	dispAskCall, dispAskRes := toolPair("tk-dp-ask", "dispatch_task", ts(61), map[string]any{"title": "选择缓存方案", "prompt": "比较 Redis 和内存 LRU"}, "Dispatched task t-ask.", false)
	dispAskRes.Details = json.RawMessage(`{"subject":{"taskId":"t-ask","sessionId":"s-ask","title":"选择缓存方案","status":"waiting_ask","strategy":"shared-readonly"}}`)
	dispRunCall, dispRunRes := toolPair("tk-dp-run", "dispatch_task", ts(61), map[string]any{"title": "升级依赖", "prompt": "升级小版本并跑检查"}, "Dispatched task t-run.", false)
	dispRunRes.Details = json.RawMessage(`{"subject":{"taskId":"t-run","sessionId":"s-dp-run","title":"升级依赖","status":"running","strategy":"git-worktree"}}`)
	termCall, termRes := toolPair("tk-term", "terminal_open", ts(61), map[string]any{"command": "pnpm dev", "title": "官网"}, "listening on :5173", false)
	termRes.Details = json.RawMessage(`{"subject":{"terminalId":"term-lab-1","title":"官网","command":"pnpm dev","status":"running","ports":[5173]}}`)
	drawCall, drawRes := toolPair("tk-draw", "generate_images", ts(61), map[string]any{"provider": "openrouter", "model": "google/gemini-3-pro-image", "prompt": "封面备选"}, "Saved images.", false)
	drawRes.Content = append(drawRes.Content, labCover("#27324f", "#6e79d6"), labCover("#e9d9c8", "#7f9c8b"))
	drawRes.Details = json.RawMessage(`{"subject":{"provider":"openrouter","model":"google/gemini-3-pro-image","stopReason":"stop","images":[{"path":"cover-1.png","mimeType":"image/png"},{"path":"cover-2.png","mimeType":"image/png"}]}}`)
	drawFailCall, drawFailRes := toolPair("tk-draw-fail", "generate_images", ts(61), map[string]any{"provider": "openrouter", "model": "google/gemini-3-pro-image", "prompt": "4K 封面"}, "429 rate limited", true)
	drawFailRes.Details = json.RawMessage(`{"subject":{"provider":"openrouter","model":"google/gemini-3-pro-image","stopReason":"error","errorMessage":"429 rate limited","images":[]}}`)
	drawRunCall := call("tk-draw-run", "generate_images", map[string]any{"provider": "openrouter", "model": "google/gemini-3-pro-image", "prompt": "深色封面"})
	report := func(id, name, session, state, body string) gateway.TranscriptItem {
		return systemAt(id, ts(62), gateway.SystemEvent{
			Kind:       "extension_message",
			CustomType: "piggy.subagent",
			Content:    []gateway.ContentPart{text(fmt.Sprintf("<sender kind=\"subagent\" name=%q state=%q>\n%s\n</sender>", name, state, body))},
			Subject:    json.RawMessage(fmt.Sprintf(`{"name":%q,"sessionId":%q,"state":%q,"kind":"report"}`, name, session, state)),
		})
	}
	return []gateway.TranscriptItem{
		assistantAt("tk-a2", ts(61), spawnCall, spawnSendCall, e2eCall, searchCall, sendCall, stopCall, dispAskCall, dispRunCall, termCall, drawCall, drawFailCall, drawRunCall),
		spawnRes, spawnSendRes, e2eRes, searchRes, sendRes, stopRes, dispAskRes, dispRunRes, termRes, drawRes, drawFailRes,
		report("tk-r1", "searcher", "s-sub-search", "idle", "## 硬编码样式检查\n\n没有发现硬编码颜色，`theme` 之外也没有字号字面量。\n\n### 1. 检查范围\n\n- **颜色**：`style.Hex`、`style.RGBA` 与 `Palette.Accent` 当文字色的写法\n- **字号**：`style.FontSize` 后直接跟数字的写法\n- **间距**：`Padding`、`Gap` 与 `Margin` 里的字面量\n\n### 2. 结论\n\n规则由 `nativeui/arch_test.go` 守着，新增写死的数值会直接报错。\n\n```go\nstyle.Padding(theme.Space3, theme.Space4)\n```"),
		systemAt("tk-p1", ts(62), gateway.SystemEvent{
			Kind:       "extension_message",
			CustomType: "piggy.a2a",
			Content:    []gateway.ContentPart{text("<sender kind=\"agent\" session=\"s-queue\" name=\"接口联调\">\n字段已改成 `userId`，可以继续了。\n</sender>")},
			Subject:    json.RawMessage(`{"sessionId":"s-queue","title":"接口联调","kind":"message"}`),
		}),
		report("tk-r2", "e2e", "s-sub-e2e", "failed", "429 rate limited: retry after 60s"),
		systemAt("tk-r3", ts(62), gateway.SystemEvent{
			Kind:       "extension_message",
			CustomType: "piggy.dispatch",
			Content:    []gateway.ContentPart{text("<sender kind=\"dispatch\" task=\"t-merge\" session=\"s-dp-merge\" name=\"重写登录页\" state=\"completed\">\n登录页已改成原生表单，校验保持不变。\n</sender>")},
			Subject:    json.RawMessage(`{"taskId":"t-merge","sessionId":"s-dp-merge","title":"重写登录页","status":"completed"}`),
		}),
	}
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

func labScratchDir(id string) string {
	return `C:\Users\lab\.piggy\scratch\` + id
}

func noProjectSession() *labSession {
	s := &labSession{
		meta: meta("s-no-project", "周末徒步装备怎么选", labScratchDir("s-no-project"), 12),
		history: []gateway.TranscriptItem{
			userAt("np-u1", ts(40), "周末两天徒步，装备怎么选？整理成清单"),
			assistantAt("np-a1", ts(41), text("清单写进 `packing-list.md` 了，重量控制在 9 公斤以内。")),
		},
		folderFiles: 3,
	}
	s.meta.Ephemeral = true
	return s
}

func archivedSessions() ([]*labSession, map[string]int64) {
	projects := []struct {
		cwd   string
		count int
	}{{labCwdMain, 42}, {labCwdOther, 17}, {`G:\AICode\notes-app`, 9}, {"", 6}}
	titles := []string{"修复侧栏拖拽后不刷新", "升级依赖并跑回归", "整理发版说明", "排查流式输出卡顿", "重写用量统计", "调整深色配色", "拆分过长的组件", "统一错误提示文案"}
	var sessions []*labSession
	archives := map[string]int64{}
	for p, project := range projects {
		for i := range project.count {
			id := fmt.Sprintf("s-archived-%d-%d", p, i)
			days := i*100/project.count + p
			cwd := project.cwd
			if cwd == "" {
				cwd = labScratchDir(id)
			}
			s := &labSession{meta: meta(id, titles[(i*5+p*3)%len(titles)], cwd, 60+days*24*60), bytes: int64(120+(i*37+p*11)%19*410) * 1024}
			s.meta.Ephemeral = project.cwd == ""
			s.history = []gateway.TranscriptItem{
				userAt(id+"-u1", s.meta.CreatedAt, s.meta.SessionName),
				assistantAt(id+"-a1", s.meta.CreatedAt+1000, text("定位到原因了：\n\n- 状态更新后没有通知列表\n- 补上订阅后回归通过\n\n改动在 `sidebar.go`。")),
			}
			if project.cwd == "" && i < 2 {
				s.folderFiles = i + 2
			}
			sessions = append(sessions, s)
			archives[id] = labNow().Add(-time.Duration(days*24) * time.Hour).UnixMilli()
		}
	}
	return sessions, archives
}

func emptySession() *labSession {
	return &labSession{meta: meta("s-empty", "", labCwdOther, 120)}
}

func labPrefs() gateway.UserPreferences {
	p := session.DefaultPreferences()
	p.UserName = "Lab"
	p.Theme = labTheme
	p.LightTheme, p.DarkTheme = labLightTheme, labDarkTheme
	p.Onboarded = true
	if !labFrozenAt.IsZero() {
		p.Notify = false
		p.NotifySound = false
	}
	p.FavoriteModels = []string{"anthropic/claude-opus-5-5"}
	return p
}

func fullWorld() labWorld {
	archived, archives := archivedSessions()
	archives["s-sub-old"] = labNow().Add(-30 * time.Minute).UnixMilli()
	sessions := slices.Concat([]*labSession{
		sideChatSession(),
		previewSession(),
		previewManySession(),
		richSession(),
		streamingSession(),
		queueSession(),
		askSession(),
		genuiSession(),
		genuiAskSession(),
		externalSession(),
		outdatedExtSession(),
		retrySession(),
		compactingSession(),
		contextNearSession(),
		contextOverSession(),
		contextAutoOffSession(),
		contextFreedSession(),
		tasksSession(),
		forkSession(),
		noProjectSession(),
		extensionSession(),
		errorSession(),
		historyFailedSession(),
		longSession(),
		emptySession(),
	}, subagentSessions(), dispatchSessions(), archived)
	if labNoNotices {
		for _, s := range sessions {
			if s.meta.ID != startSession && (s.meta.AwaitingAnswer || s.extUI != nil) {
				s.meta.AwaitingAnswer = false
				s.extUI = nil
				s.phase = "idle"
			}
		}
	}
	return labWorld{
		prefs:      labPrefs(),
		settings:   labSettings(),
		archives:   archives,
		sessions:   sessions,
		dispatches: labDispatches(),
		daily:      labDailyNotes(),
		boards:     labBoards(),
	}
}

func blankWorld() labWorld {
	settings := labSettings()
	settings["/api/v1/platform/providers"] = gateway.ProviderListPayload{}
	settings["/api/v1/platform/mcp"] = gateway.McpScopePayload{File: `C:\Users\lab\.pi\mcp.json`}
	settings["/api/v1/platform/mcp/probes"] = map[string]any{"probes": map[string]any{}}
	settings["/api/v1/platform/extensions"] = gateway.ExtensionScopePayload{PiggyDir: `C:\Users\lab\.piggy\extensions`, PiDir: `C:\Users\lab\.pi\agent\extensions`}
	settings["/api/v1/platform/skill-settings"] = gateway.SkillScopePayload{}
	settings["/api/v1/platform/prompt-settings"] = gateway.PromptScopePayload{}
	return labWorld{prefs: labPrefs(), settings: settings, blank: true}
}

func brokenWorld() labWorld {
	w := fullWorld()
	w.failReads = true
	return w
}

func emptyWorld() labWorld {
	return labWorld{prefs: labPrefs(), settings: labSettings()}
}

func failedWorld() labWorld {
	return labWorld{prefs: labPrefs(), connectErr: "dial tcp 127.0.0.1:47821: connectex: No connection could be made because the target machine actively refused it."}
}

func sideChatSession() *labSession {
	m := meta("s-side", "状态来源核对", labCwdMain, 2)
	m.SideChat, m.SideChatParentID, m.SideChatForkEntryID = true, "s-rich", "r-a1"
	return &labSession{
		meta: m,
		history: []gateway.TranscriptItem{
			userAt("sd-u1", ts(8), "session.Hub 的状态从哪里来？"),
			assistantAt("sd-a1", ts(9), text("来自网关的快照与进度事件，界面只读 Hub 上的镜像。")),
		},
		phase: "idle",
	}
}
