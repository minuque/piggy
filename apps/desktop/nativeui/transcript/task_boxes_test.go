package transcript

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestCollectLaunchedTasksDeduplicatesRepeatedCalls(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s-parent"
	hub.Subagents = []gateway.SessionMetadata{
		{ID: "sub-1", ParentSessionID: "s-parent", Subagent: true, SubagentInfo: &gateway.SubagentInfo{Name: "reviewer"}},
	}
	row := session.TimelineRow{
		ID:   "g1",
		Role: "tools",
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c1",
				ToolName: "subagent_spawn",
				Input:    json.RawMessage(`{"name":"reviewer","task":"check IME"}`),
				Details:  json.RawMessage(`{"subject":{"name":"reviewer","sessionId":"sub-1","state":"working"}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c2",
				ToolName: "subagent_send",
				Input:    json.RawMessage(`{"to":"reviewer","message":"also check enter key"}`),
				Details:  json.RawMessage(`{"subject":{"name":"reviewer"}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c3",
				ToolName: "subagent_list",
				Details:  json.RawMessage(`{"subject":{"count":1}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c4",
				ToolName: "dispatch_task",
				Input:    json.RawMessage(`{"title":"upgrade deps","prompt":"bump patch"}`),
				Details:  json.RawMessage(`{"subject":{"taskId":"dp-1","sessionId":"s-dp-1","title":"upgrade deps","status":"running"}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c5",
				ToolName: "dispatch_task",
				Input:    json.RawMessage(`{"title":"blocked job"}`),
				Details:  json.RawMessage(`{"subject":{"title":"blocked job","status":"blocked"}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c6",
				ToolName: "terminal_open",
				Input:    json.RawMessage(`{"command":"pnpm dev","title":"web"}`),
				Details:  json.RawMessage(`{"subject":{"terminalId":"term-1","title":"web","command":"pnpm dev","status":"running","ports":[5173]}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c7",
				ToolName: "terminal_send",
				Input:    json.RawMessage(`{"terminalId":"term-1","text":"rs\n"}`),
				Details:  json.RawMessage(`{"subject":{"terminalId":"term-1","title":"web","status":"running"}}`),
			}},
		},
	}

	subs, disps, terms := collectLaunchedTasks(hub, row)
	if len(subs) != 1 || subs[0].dedupKey != "sub-1" || subs[0].prompt != "check IME" {
		t.Fatalf("expected 1 deduped subagent keeping spawn prompt, got %+v", subs)
	}
	if len(disps) != 1 || disps[0].dedupKey != "dp-1" {
		t.Fatalf("expected 1 dispatch (blocked excluded), got %+v", disps)
	}
	if len(terms) != 1 || terms[0].dedupKey != "term-1" || terms[0].command != "pnpm dev" {
		t.Fatalf("expected 1 deduped terminal keeping open command, got %+v", terms)
	}
}

func TestTaskBoxClickOpensDialogAndRestoresFocusOnEscape(t *testing.T) {
	ts := theme.NewThemeState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s-parent"
	hub.Dispatches = []gateway.DispatchRecord{
		{
			ID:             "dp-1",
			ChildSessionID: "s-dp-1",
			Title:          "升级依赖",
			Status:         gateway.DispatchCompleted,
			Summary:        "升级了 **6 个依赖**，类型检查通过。",
			Model:          &gateway.ModelRef{Provider: "anthropic", ID: "claude-opus-5-5"},
			ThinkingLevel:  "high",
			UpdatedAt:      time.Now().UnixMilli(),
		},
	}
	st := NewState(hub, nil)
	slot := newRowSlot(session.TimelineRow{
		ID:           "g1",
		Role:         "tools",
		SummaryLabel: "已派发任务 升级依赖",
		Steps: []session.ToolStep{{Kind: "tool", Tool: &session.ToolCallEntry{
			CallID:   "c1",
			ToolName: "dispatch_task",
			Input:    json.RawMessage(`{"title":"升级依赖","prompt":"只升小版本"}`),
			Details:  json.RawMessage(`{"subject":{"taskId":"dp-1","sessionId":"s-dp-1","title":"升级依赖","status":"completed"}}`),
		}}},
	})
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewToolGroupSlot(ts, st, hub, slot)
		})
		viewTaskPreviewDialog(ts, st, hub)
	}, 800, 600)
	defer tt.Close()
	tt.Frame()

	rowLabel := "升级依赖 升级了 6 个依赖，类型检查通过。"
	if err := tt.Click(rowLabel); err != nil {
		t.Fatalf("click dispatch row: %v", err)
	}
	tt.Frame()
	if !st.taskPreview.open.Peek() {
		t.Fatal("expected preview dialog to open")
	}
	if !tt.HasText("只升小版本") {
		t.Fatalf("expected prompt in preview dialog, got %q", tt.Texts())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if st.taskPreview.open.Peek() {
		t.Fatal("expected Escape to close preview dialog")
	}
	if !tt.Focused(rowLabel) {
		t.Fatalf("expected focus restored to %q", rowLabel)
	}

	if err := tt.Click(rowLabel); err != nil {
		t.Fatalf("reopen dispatch row: %v", err)
	}
	tt.Frame()
	if !st.taskPreview.open.Peek() {
		t.Fatal("expected preview dialog to reopen")
	}
	tt.ClickAt(ui.Point{X: 12, Y: 12})
	tt.Frame()
	if st.taskPreview.open.Peek() {
		t.Fatal("expected backdrop click to close preview dialog")
	}
	if !tt.Focused(rowLabel) {
		t.Fatalf("expected focus restored after backdrop close to %q", rowLabel)
	}
}

func TestStopButtonOnlyShownForSupportedRunningTypes(t *testing.T) {
	ts := theme.NewThemeState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s-parent"
	st := NewState(hub, nil)
	st.ReadTerminal = func(id string) (session.TerminalSnapshot, bool) {
		if id == "term-1" {
			return session.TerminalSnapshot{ID: "term-1", Title: "dev", Command: "pnpm dev", Status: "running", Ports: []int{5173}}, true
		}
		return session.TerminalSnapshot{}, false
	}

	cases := []struct {
		name     string
		item     session.WorkItem
		wantStop bool
	}{
		{"subagent running", session.WorkItem{Kind: session.WorkSubagent, Key: "s1", Title: "sub", Status: session.WorkRunning, CanStop: true}, true},
		{"terminal running", session.WorkItem{Kind: session.WorkTerminal, Key: "t1", TerminalID: "term-1", Title: "term", Status: session.WorkRunning, CanStop: true}, true},
		{"bash task running", session.WorkItem{Kind: session.WorkBashTask, Key: "b1", TaskID: "task-1", Title: "bash", Status: session.WorkRunning, CanStop: true}, true},
		{"dispatch running", session.DispatchWorkItem(hub, session.DispatchSubject{TaskID: "d1", Title: "disp", Status: gateway.DispatchRunning}, "disp", "", 0), false},
		{"subagent done", session.WorkItem{Kind: session.WorkSubagent, Key: "s2", Title: "done-sub", Status: session.WorkDone, CanStop: true}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			it := tc.item
			tt := ui.NewTester(func() {
				ui.Column().Style(style.Width(640)).Children(func() {
					viewTaskBoxRow(ts, st, hub, it.Key, func() session.WorkItem { return it })
				})
			}, 700, 120)
			defer tt.Close()
			tt.Frame()
			_, hasStop := tt.AccessNamed(locales.ComposerStop())
			if hasStop != tc.wantStop {
				t.Fatalf("hasStop=%v, want %v", hasStop, tc.wantStop)
			}
		})
	}
}

func TestGeneratedImagesExcludedFromGroupHeaderThumbs(t *testing.T) {
	row := session.TimelineRow{
		ID:   "g1",
		Role: "tools",
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c1",
				ToolName: "read",
				Images:   []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: "data:image/png;base64,AA=="}},
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c2",
				ToolName: "generate_images",
				Images:   []gateway.ContentPart{{Type: "image", MimeType: "image/png", Data: "data:image/png;base64,BB=="}},
			}},
		},
	}
	thumbs := collectToolGroupThumbs(row)
	if len(thumbs) != 1 || thumbs[0].Data != "data:image/png;base64,AA==" {
		t.Fatalf("expected only read image in group header thumbs, got %+v", thumbs)
	}
	gen := collectGeneratedImages(row)
	if len(gen) != 1 || gen[0].kind != genImageReady {
		t.Fatalf("expected 1 generated image item, got %+v", gen)
	}
}

func TestSubagentAndDispatchReportOpenPreviewDialog(t *testing.T) {
	ts := theme.NewThemeState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st := NewState(hub, nil)
	slot := newRowSlot(session.TimelineRow{
		ID:          "rep1",
		Role:        "extension",
		EventTitle:  "searcher 已汇报",
		EventDetail: "全部通过",
		EventBody:   "检查了 40 个文件。",
		Subagent:    &session.SubagentSubject{Name: "searcher", SessionID: "s-sub-1", Kind: "report", State: "idle"},
	})
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewExtensionRow(ts, st, hub, slot)
		})
		viewTaskPreviewDialog(ts, st, hub)
	}, 800, 500)
	defer tt.Close()
	tt.Frame()

	if err := tt.Click("searcher 已汇报 全部通过"); err != nil {
		t.Fatalf("click report line: %v", err)
	}
	tt.Frame()
	if !st.taskPreview.open.Peek() {
		t.Fatal("expected report line click to open preview dialog")
	}
	if !tt.HasText("检查了 40 个文件。") {
		t.Fatalf("expected report body inside preview dialog, got %q", tt.Texts())
	}
}
