package transcript

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestEditDiffAndWriteCodeCardsRender(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)

	patchJSON := json.RawMessage(`{"patch":"--- a/src/main.go\n+++ b/src/main.go\n@@ -1,2 +1,3 @@\n package main\n-func old() {}\n+func newOne() {}\n+func newTwo() {}\n"}`)
	editPatchEntry := &session.ToolCallEntry{
		CallID:   "e1",
		ToolName: "edit",
		Variant:  "edit",
		Target:   "main.go",
		Path:     "src/main.go",
		Details:  patchJSON,
	}
	editFallbackEntry := &session.ToolCallEntry{
		CallID:   "e2",
		ToolName: "edit",
		Variant:  "edit",
		Target:   "main.go",
		Path:     "src/main.go",
		Input:    json.RawMessage(`{"path":"src/main.go","edits":[{"oldText":"a := 1","newText":"a := 2\nb := 3"}]}`),
	}
	writeEntry := &session.ToolCallEntry{
		CallID:   "w1",
		ToolName: "write",
		Variant:  "edit",
		Target:   "hello.go",
		Path:     "src/hello.go",
		Input:    json.RawMessage(`{"path":"src/hello.go","content":"package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n"}`),
	}
	readEntry := &session.ToolCallEntry{
		CallID:   "r1",
		ToolName: "read",
		Variant:  "read",
		Target:   "hello.go (1-5)",
		Path:     "src/hello.go",
		Output:   "package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n",
	}

	var box1, box2, box3, box4 ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640), style.Gap(8)).Children(func() {
			box1 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k1", editPatchEntry, func() *session.ToolCallEntry { return editPatchEntry }) {
					t.Errorf("expected edit patch card to render")
				}
			})
			box2 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k2", editFallbackEntry, func() *session.ToolCallEntry { return editFallbackEntry }) {
					t.Errorf("expected edit fallback card to render")
				}
			})
			box3 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k3", writeEntry, func() *session.ToolCallEntry { return writeEntry }) {
					t.Errorf("expected write code card to render")
				}
			})
			box4 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k4", readEntry, func() *session.ToolCallEntry { return readEntry }) {
					t.Errorf("expected read code card to render")
				}
			})
		})
	}, 700, 1100)
	tt.Frame()

	for name, el := range map[string]ui.Element{"edit-patch": box1, "edit-fallback": box2, "write": box3, "read": box4} {
		b := el.LayoutBounds()
		if b.W < 600 || b.H < 60 {
			t.Errorf("%s card bounds too small: %+v", name, b)
		}
	}
}

func TestBatch1EventsTasksAlertsAndActivityFormatting(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)

	st.Activity.Set(&gateway.SessionActivity{
		Kind:         "retry",
		Attempt:      2,
		MaxAttempts:  5,
		RetryAt:      15_200,
		ErrorMessage: "429 Too Many Requests\nsecond line",
	})
	lbl := st.FormatActivityLabel(11_000)
	if !strings.Contains(lbl, "第 2/5 次") || !strings.Contains(lbl, "5s 后再试") || !strings.Contains(lbl, "429") || strings.Contains(lbl, "Too Many") {
		t.Fatalf("unexpected retry activity label: %q", lbl)
	}
	st.Activity.Set(&gateway.SessionActivity{Kind: "compaction", Reason: "overflow"})
	if got := st.FormatActivityLabel(11_000); got != "正在压缩上下文（overflow）" {
		t.Fatalf("unexpected compaction activity label: %q", got)
	}

	subtaskEntry := &session.ToolCallEntry{
		CallID:   "sub1",
		ToolName: "task",
		Target:   "并行探索代码库",
		Details: json.RawMessage(`{"tasks":[
			{"id":"t1","kind":"agent","description":"扫描协议层","status":"completed","startedAt":1000,"completedAt":4500,"sessionId":"child-1","summary":"已定位 3 处结构差异"},
			{"id":"t2","kind":"bash","command":"go test ./...","status":"failed","error":"exit status 1"}
		]}`),
	}

	evSlot := newRowSlot(session.TimelineRow{
		ID:          "ev1",
		Role:        "event",
		EventKind:   "compaction",
		EventTitle:  "已压缩上下文",
		EventDetail: "32.0k tokens",
		EventBody:   "保留最近三轮关键上下文",
	})
	alertSlot := newRowSlot(session.TimelineRow{
		ID:          "al1",
		Role:        "alert",
		EventKind:   "extension_notice",
		EventLevel:  "warning",
		EventTitle:  "扩展通知",
		EventDetail: "配置文件缺少字段",
		EventBody:   "配置文件缺少字段\n请检查 settings.json",
	})
	extSlot := newRowSlot(session.TimelineRow{
		ID:          "ex1",
		Role:        "extension",
		EventKind:   "extension_message",
		EventTitle:  "git-hook",
		EventDetail: "检查通过",
		EventBody:   "**检查通过**",
	})
	taskSlot := newRowSlot(session.TimelineRow{
		ID:   "tk1",
		Role: "task",
		Item: &gateway.TranscriptItem{
			ID:   "tk1",
			Role: "task",
			Task: &gateway.TaskInfo{
				ID:          "bg-1",
				Kind:        "agent",
				Description: "后台分析日志",
				Status:      "running",
				StartedAt:   1000,
				SessionID:   "child-bg",
			},
		},
	})
	askSlot := newRowSlot(session.TimelineRow{
		ID:   "ask1",
		Role: "ask",
		AskLines: []session.AskRecordLine{
			{Question: "是否先做第一批？", Picked: []string{"是"}},
		},
	})

	boxes := make(map[string]ui.Element)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640), style.Gap(8)).Children(func() {
			boxes["subtasks"] = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "subk", subtaskEntry, func() *session.ToolCallEntry { return subtaskEntry }) {
					t.Errorf("expected details.tasks card to render")
				}
			})
			boxes["event"] = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				viewEventRow(ts, st, nil, evSlot)
			})
			boxes["alert"] = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				viewAlertRow(ts, st, nil, alertSlot)
			})
			boxes["extension"] = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				viewExtensionRow(ts, st, nil, extSlot)
			})
			boxes["task"] = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				viewTaskRow(ts, st, nil, taskSlot)
			})
			boxes["ask"] = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				viewAskRecordRow(ts, st, nil, askSlot)
			})
		})
	}, 700, 900)
	tt.Frame()

	for name, el := range boxes {
		b := el.LayoutBounds()
		if b.W < 300 || b.H < 18 {
			t.Errorf("%s bounds too small: %+v", name, b)
		}
	}

	taskSlot.update(session.TimelineRow{
		ID:   "tk1",
		Role: "task",
		Item: &gateway.TranscriptItem{
			ID:   "tk1",
			Role: "task",
			Task: &gateway.TaskInfo{
				ID:          "bg-1",
				Kind:        "agent",
				Description: "后台分析日志",
				Status:      "failed",
				StartedAt:   1000,
				CompletedAt: 4200,
				Error:       "timeout reached",
				SessionID:   "child-bg",
			},
		},
	})
	tt.Frame()
	if !tt.HasText("timeout reached") {
		t.Errorf("expected failed task row to show error text, got %q", tt.Texts())
	}
	if b := boxes["task"].LayoutBounds(); b.H < 36 || b.H > 40 {
		t.Errorf("expected single-line task box height around 36-40, got %+v", b)
	}
}

func TestTranscriptSummaryRowSpacingAndAccordionCard(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1",
		Transcript: []gateway.TranscriptItem{
			{ID: "a1", Role: "assistant", Timestamp: 1000, CompletedAt: 4200, Content: []gateway.ContentPart{
				{Type: "thinking", Thinking: "先检查当前分支和目录结构。"},
				{Type: "text", Text: "我先摸清项目结构和文档，再写介绍。"},
			}},
			{ID: "a2", Role: "assistant", Timestamp: 5000, CompletedAt: 7100, Content: []gateway.ContentPart{
				{Type: "thinking", Thinking: "运行 git 命令确认当前分支状态。"},
				{Type: "toolCall", ToolCallID: "c1", ToolName: "bash", Input: []byte(`{"command":"git branch -a && echo \"---\" && git branch --show-current"}`)},
				{Type: "toolCall", ToolCallID: "c2", ToolName: "bash", Input: []byte(`{"command":"false"}`)},
			}},
			{ID: "t1", Role: "tool", ToolCallID: "c1", ToolName: "bash", Timestamp: 7892, Content: []gateway.ContentPart{{Type: "text", Text: "* main\n---\nmain"}}},
			{ID: "t2", Role: "tool", ToolCallID: "c2", ToolName: "bash", Timestamp: 9000, IsError: true, Content: []gateway.ContentPart{{Type: "text", Text: "exit status 1"}}},
			{ID: "a3", Role: "assistant", Timestamp: 10000, Content: []gateway.ContentPart{
				{Type: "text", Text: "现在写入文件。"},
			}},
		},
	})
	st.SyncRows(hub)

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
	}, 1000, 800)
	tt.Frame()

	thinkRect, ok := tt.Find("已思考 3s")
	if !ok {
		t.Fatalf("expected thinking summary trigger with duration")
	}
	firstReplyRect, ok := tt.Find("我先摸清项目结构和文档，再写介绍。")
	if !ok {
		t.Fatalf("expected first assistant reply")
	}
	if gap := firstReplyRect.Y - (thinkRect.Y + thinkRect.H); gap > 22 {
		t.Fatalf("gap after thinking summary too wide: %.1f (think=%+v reply=%+v)", gap, thinkRect, firstReplyRect)
	}

	groupRect, ok := tt.Find("运行 2 条命令 (1 个失败) 4s")
	if !ok {
		t.Fatalf("expected tool group summary trigger")
	}
	secondReplyRect, ok := tt.Find("现在写入文件。")
	if !ok {
		t.Fatalf("expected second assistant reply")
	}
	if gap := secondReplyRect.Y - (groupRect.Y + groupRect.H); gap > 22 {
		t.Fatalf("gap after tool summary too wide: %.1f (group=%+v reply=%+v)", gap, groupRect, secondReplyRect)
	}

	if err := tt.Click("运行 2 条命令 (1 个失败) 4s"); err != nil {
		t.Fatalf("expand tool group: %v", err)
	}
	if !tt.Animating() {
		t.Fatalf("expected tool group expansion to animate")
	}
	tt.Advance(250 * time.Millisecond)

	if _, ok := tt.Find("<1s"); !ok {
		t.Fatalf("expected sub-second per-step duration unified as <1s")
	}
	if _, ok := tt.Find("2s"); !ok {
		t.Fatalf("expected thinking step duration 2s inside expanded accordion card")
	}
	if _, ok := tt.Find("失败"); ok {
		t.Fatalf("error tool row must not render trailing 失败 badge")
	}
	cmdLabel := `运行 git branch -a && echo "---" && git branch --show-current`
	if err := tt.Click(cmdLabel); err != nil {
		t.Fatalf("expand bash step: %v", err)
	}
	if !tt.Animating() {
		t.Fatalf("expected accordion step expansion to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("$ git branch -a && echo \"---\" && git branch --show-current"); !ok || !cachedOutput(st, "* main\n---\nmain") {
		t.Fatalf("expected command output inside expanded accordion row")
	}
}

func TestEventCompactionMarkdownAndIcons(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)

	slots := []*RowSlot{
		newRowSlot(session.TimelineRow{
			ID:          "ev-compact",
			Role:        "event",
			EventKind:   "compaction",
			EventTitle:  "已压缩上下文",
			EventDetail: "43.3k tokens",
			EventBody:   "## Goal\n\n- **核心目标**：保持清晰",
		}),
		newRowSlot(session.TimelineRow{
			ID:          "ev-model",
			Role:        "event",
			EventKind:   "model_change",
			EventTitle:  "切换模型",
			EventDetail: "deepseek-v4.1-flash → deepseek-flash",
			ModelSwitch: &session.ModelSwitchEvent{
				From: session.ModelSetting{Model: &gateway.ModelRef{Provider: "opencode-go", ID: "deepseek-v4.1-flash"}},
				To:   session.ModelSetting{Model: &gateway.ModelRef{Provider: "deepseek", ID: "deepseek-flash"}},
			},
		}),
		newRowSlot(session.TimelineRow{
			ID:          "ev-think",
			Role:        "event",
			EventKind:   "thinking_level_change",
			EventTitle:  "思考档位",
			EventDetail: "low → high",
			ModelSwitch: &session.ModelSwitchEvent{
				From: session.ModelSetting{Model: &gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4-5"}, ThinkingLevel: "low"},
				To:   session.ModelSetting{Model: &gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4-5"}, ThinkingLevel: "high"},
			},
		}),
		newRowSlot(session.TimelineRow{
			ID:          "ev-setting",
			Role:        "event",
			EventKind:   "setting_change",
			EventDetail: "切换模型 claude-sonnet-4-5 → gpt-5.4 · 思考档位 low → high",
			ModelSwitch: &session.ModelSwitchEvent{
				From: session.ModelSetting{Model: &gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4-5"}, ThinkingLevel: "low"},
				To:   session.ModelSetting{Model: &gateway.ModelRef{Provider: "openai", ID: "gpt-5.4"}, ThinkingLevel: "high"},
			},
		}),
		newRowSlot(session.TimelineRow{
			ID:          "ev-branch",
			Role:        "event",
			EventKind:   "branch_summary",
			EventTitle:  "分支摘要",
			EventDetail: "总结内容",
			EventBody:   "### 分支\n\n已完成改造",
		}),
		newRowSlot(session.TimelineRow{
			ID:          "ev-fail",
			Role:        "event",
			EventKind:   "compaction_failed",
			EventLevel:  "error",
			EventTitle:  "压缩上下文失败",
			EventDetail: "timeout",
			EventBody:   "context deadline exceeded",
		}),
		newRowSlot(session.TimelineRow{
			ID:          "ev-retry",
			Role:        "event",
			EventKind:   "retry_recovered",
			EventTitle:  "已重试恢复",
			EventDetail: "2 次",
		}),
		newRowSlot(session.TimelineRow{
			ID:         "ev-abort",
			Role:       "event",
			EventKind:  "aborted",
			EventTitle: "已中止",
		}),
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640), style.Gap(8)).Children(func() {
			for _, sl := range slots {
				viewEventRow(ts, st, nil, sl)
			}
		})
	}, 700, 900)
	tt.Frame()

	if err := tt.Click("已压缩上下文 43.3k tokens"); err != nil {
		t.Fatalf("expand compaction summary: %v", err)
	}
	if !tt.Animating() {
		t.Fatalf("expected compaction panel expansion to animate")
	}
	tt.Advance(250 * time.Millisecond)

	if _, ok := tt.Find("Goal"); !ok {
		t.Fatalf("expected compaction markdown heading to render")
	}
	if _, ok := tt.Find("## Goal"); ok {
		t.Fatalf("expected compaction panel to render markdown instead of raw syntax")
	}
	if _, ok := tt.Find("deepseek-v4.1-flash"); !ok {
		t.Fatalf("expected model switch source model ID to render")
	}
	if _, ok := tt.Find("deepseek-flash"); !ok {
		t.Fatalf("expected model switch target model ID to render")
	}
	if _, ok := tt.Find("opencode-go/deepseek-v4.1-flash"); ok {
		t.Fatalf("expected model switch to show model ID only without provider prefix")
	}
}

func TestCodeEditorThemeResolvesConcreteBackground(t *testing.T) {
	light := theme.CodeEditorTheme(theme.BuildTheme(theme.SchemeFor(false, "")))
	if light.Background != style.Hex("#FAFAFA") {
		t.Fatalf("expected resolved light code background #FAFAFA, got %+v", light.Background)
	}
	dark := theme.CodeEditorTheme(theme.BuildTheme(theme.SchemeFor(true, "")))
	if dark.Background != style.Hex("#161616") {
		t.Fatalf("expected resolved dark code background #161616, got %+v", dark.Background)
	}
	for _, night := range []bool{false, true} {
		built := theme.BuildTheme(theme.SchemeFor(night, ""))
		if ct := theme.CodeEditorTheme(built); ct.Added != built.Success || ct.Deleted != built.Danger {
			t.Fatalf("diff colors must follow the status palette, got added %+v deleted %+v", ct.Added, ct.Deleted)
		}
	}
}

func TestTurnEndNoticeShowsAbortAndExpandableError(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	aborted := newRowSlot(session.TimelineRow{ID: "a-abort", Role: "assistant", Aborted: true})
	failed := newRowSlot(session.TimelineRow{ID: "a-err", Role: "assistant", IsError: true, ErrorMessage: "rate limited\nretry after 30s"})

	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640), style.Gap(8)).Children(func() {
			viewTimelineSlot(ts, st, nil, aborted)
			viewTimelineSlot(ts, st, nil, failed)
		})
	}, 700, 400)
	tt.Frame()

	if _, ok := tt.Find("已停止"); !ok {
		t.Fatalf("expected aborted turn to show abort notice")
	}
	if _, ok := tt.Find("· rate limited"); !ok {
		t.Fatalf("expected error notice to show first line of the message")
	}
	if _, ok := tt.Find("retry after 30s"); ok {
		t.Fatalf("expected full error message to stay collapsed")
	}
	if err := tt.Click("模型返回错误 rate limited"); err != nil {
		t.Fatalf("expand error notice: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("rate limited\nretry after 30s"); !ok {
		t.Fatalf("expected expanded error notice to show the full message")
	}
}

func cachedOutput(st *State, want string) bool {
	for _, ce := range st.codeCache {
		if ce.state.Buffer.String() == want {
			return true
		}
	}
	return false
}
