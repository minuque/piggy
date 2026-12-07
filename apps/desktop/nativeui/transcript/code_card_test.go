package transcript

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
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
				if !tryViewCodeOrDiffCard(ts, st, nil, "k1", editPatchEntry) {
					t.Errorf("expected edit patch card to render")
				}
			})
			box2 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k2", editFallbackEntry) {
					t.Errorf("expected edit fallback card to render")
				}
			})
			box3 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k3", writeEntry) {
					t.Errorf("expected write code card to render")
				}
			})
			box4 = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "k4", readEntry) {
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
	if !strings.Contains(lbl, "第 2/5 次") || !strings.Contains(lbl, "5s 后重试") || !strings.Contains(lbl, "429 Too Many Requests") {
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
			{Question: "是否先做第一批？", Chosen: "是", Others: []string{"稍后再做", "跳过"}},
		},
	})

	boxes := make(map[string]ui.Element)
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640), style.Gap(8)).Children(func() {
			boxes["subtasks"] = ui.Box().Style(style.Width(style.Fill)).Children(func() {
				if !tryViewCodeOrDiffCard(ts, st, nil, "subk", subtaskEntry) {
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
				viewTaskRow(ts, nil, taskSlot)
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
	if b := boxes["task"].LayoutBounds(); b.H < 40 {
		t.Errorf("expected failed task row with error line to grow taller, got %+v", b)
	}
}
