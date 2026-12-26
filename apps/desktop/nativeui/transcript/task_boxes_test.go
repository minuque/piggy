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
	if len(subs) != 1 || subs[0].subagent.SessionID != "sub-1" || subs[0].prompt != "check IME" {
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

func TestTaskPreviewDialogDoesNotRebuildOnClockTickOrUnchangedBump(t *testing.T) {
	ts := theme.NewThemeState()
	now := time.Now().UnixMilli()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s-parent"
	st := NewState(hub, nil)
	st.ClockSig.Set(now)
	st.OnOpenSession = func(string) {}
	item := session.WorkItem{
		Kind:      session.WorkSubagent,
		Key:       "sub:s1",
		ID:        "s1",
		SessionID: "s1",
		Title:     "reviewer",
		Status:    session.WorkRunning,
		Prompt:    "检查输入法",
		Steps:     []string{"正在读 view.go"},
		StartedAt: now - 10_000,
		CanStop:   true,
	}

	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		viewTaskPreviewDialog(ts, st, hub)
	}, 800, 600)
	defer tt.Close()

	st.openTaskPreview(item, func() session.WorkItem { return item }, ui.Element{})
	tt.Frame()
	if !tt.Focused(locales.CommonClose()) {
		t.Fatal("expected initial AutoFocus on close button")
	}

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused(locales.ComposerStop()) {
		t.Fatalf("expected focus moved to stop button")
	}

	st.ClockSig.Set(now + 3000)
	st.BumpTasks()
	tt.Frame()
	if !tt.Focused(locales.ComposerStop()) {
		t.Fatal("expected focus to stay on stop button after ClockSig tick and BumpTasks")
	}
	if !tt.HasText("13s") {
		t.Fatalf("expected live duration updated to 13s, got %q", tt.Texts())
	}
}

func TestTaskRefsMergeUpdatesAndPreserveIdentityAcrossNameAndID(t *testing.T) {
	ts := theme.NewThemeState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s-parent"
	st := NewState(hub, nil)

	slot := newRowSlot(session.TimelineRow{
		ID:           "g-merge",
		Role:         "tools",
		SummaryLabel: "正在启动子代理",
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c1",
				ToolName: "subagent_spawn",
				Input:    json.RawMessage(`{"name":"reviewer","task":"半截"}`),
				Details:  json.RawMessage(`{"subject":{"name":"reviewer","state":"running"}}`),
			}},
		},
	})
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewToolGroupSlot(ts, st, hub, slot)
		})
		viewTaskPreviewDialog(ts, st, hub)
	}, 800, 600)
	defer tt.Close()
	tt.Frame()

	rowBtn, ok := tt.AccessNamed("reviewer")
	if !ok {
		t.Fatalf("expected row button named reviewer, got %q", tt.Texts())
	}
	tt.ClickAt(rowBtn.Bounds.Center())
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !tt.Focused("reviewer") {
		t.Fatal("expected focus on reviewer row")
	}

	slot.Row.Set(session.TimelineRow{
		ID:           "g-merge",
		Role:         "tools",
		SummaryLabel: "已启动子代理",
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c1",
				ToolName: "subagent_spawn",
				Input:    json.RawMessage(`{"name":"reviewer","task":"完整任务说明"}`),
				Details:  json.RawMessage(`{"subject":{"name":"reviewer","sessionId":"sub-1","state":"running"}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "c2",
				ToolName: "subagent_send",
				Input:    json.RawMessage(`{"to":"reviewer","message":"补充要求"}`),
				Details:  json.RawMessage(`{"subject":{"name":"reviewer","sessionId":"sub-1","state":"failed"}}`),
			}},
		},
	})
	tt.Frame()

	subs, _, _ := collectLaunchedTasks(hub, slot.Row.Peek())
	if len(subs) != 1 || subs[0].prompt != "完整任务说明" || subs[0].subagent.State != "failed" || subs[0].subagent.SessionID != "sub-1" {
		t.Fatalf("expected single merged subagent ref with latest prompt/state/sessionId, got %+v", subs)
	}
	if !tt.Focused("reviewer") {
		t.Fatal("expected focus preserved on reviewer row after sessionId arrived")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("完整任务说明") {
		t.Fatalf("expected updated prompt in preview dialog, got %q", tt.Texts())
	}
}

func TestTerminalMergeUpdatesStatusExitCodeAndPorts(t *testing.T) {
	exit2 := 2
	rawExit2, _ := json.Marshal(exit2)
	row := session.TimelineRow{
		ID:   "g-term",
		Role: "tools",
		Steps: []session.ToolStep{
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "t1",
				ToolName: "terminal_open",
				Input:    json.RawMessage(`{"title":"web","command":"pnpm dev"}`),
				Details:  json.RawMessage(`{"subject":{"terminalId":"term-1","title":"web","command":"pnpm dev","status":"running"}}`),
			}},
			{Kind: "tool", Tool: &session.ToolCallEntry{
				CallID:   "t2",
				ToolName: "terminal_read",
				Details:  json.RawMessage(`{"subject":{"terminalId":"term-1","status":"exited","exitCode":` + string(rawExit2) + `,"ports":[5173]}}`),
			}},
		},
	}
	_, _, terms := collectLaunchedTasks(nil, row)
	if len(terms) != 1 {
		t.Fatalf("expected 1 terminal, got %+v", terms)
	}
	got := terms[0].terminal
	if got.Status != "exited" || got.ExitCode == nil || *got.ExitCode != 2 || len(got.Ports) != 1 || got.Ports[0] != 5173 {
		t.Fatalf("expected merged status/exitCode/ports, got %+v", got)
	}
}

func TestCompletedSubagentShowsResultFromReportAndToolOutput(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s-parent"
	hub.Subagents = []gateway.SessionMetadata{
		{ID: "sub-1", ParentSessionID: "s-parent", Subagent: true, SubagentInfo: &gateway.SubagentInfo{Name: "searcher", Outcome: "idle"}},
	}
	hub.TranscriptItems = []gateway.TranscriptItem{
		{
			ID:   "ev-1",
			Role: "system",
			Event: &gateway.SystemEvent{
				Kind:       "extension_message",
				CustomType: session.SubagentCustomType,
				Subject:    json.RawMessage(`{"name":"searcher","sessionId":"sub-1","state":"idle","kind":"report"}`),
				Content:    []gateway.ContentPart{{Type: "text", Text: "<sender kind=\"subagent\" name=\"searcher\" state=\"idle\">\n找到 3 处硬编码。\n</sender>"}},
			},
		},
	}
	it := session.SubagentWorkItem(hub, session.SubagentSubject{Name: "searcher", SessionID: "sub-1"}, "", "", "", 0)
	if it.Status != session.WorkDone || it.Summary != "找到 3 处硬编码。" || it.Detail != "找到 3 处硬编码。" {
		t.Fatalf("expected result from report event, got %+v", it)
	}

	ans := session.SubagentResultFromToolOutput(&session.ToolCallEntry{
		ToolName: "subagent_answer",
		Output:   "searcher · idle\n已整理完毕。",
	})
	if ans != "已整理完毕。" {
		t.Fatalf("expected stripped subagent_answer body, got %q", ans)
	}
	waitSpawn := session.SubagentResultFromToolOutput(&session.ToolCallEntry{
		ToolName: "subagent_spawn",
		Input:    json.RawMessage(`{"name":"s","task":"t","wait":true}`),
		Output:   "s · idle\n同步完成。",
	})
	if waitSpawn != "同步完成。" {
		t.Fatalf("expected wait spawn body, got %q", waitSpawn)
	}
	asyncSpawn := session.SubagentResultFromToolOutput(&session.ToolCallEntry{
		ToolName: "subagent_spawn",
		Input:    json.RawMessage(`{"name":"s","task":"t"}`),
		Output:   "Started s on model. Its report will arrive as a message.",
	})
	if asyncSpawn != "" {
		t.Fatalf("expected empty result for non-waiting spawn, got %q", asyncSpawn)
	}
}

func TestTerminalRowUsesMetaAndDialogReadsFullOutput(t *testing.T) {
	ts := theme.NewThemeState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st := NewState(hub, nil)
	metaCalls, fullCalls := 0, 0
	st.ReadTerminalMeta = func(id string) (session.TerminalSnapshot, bool) {
		metaCalls++
		return session.TerminalSnapshot{ID: id, Title: "官网", Command: "pnpm dev", Status: "running", Ports: []int{5173}}, true
	}
	st.ReadTerminal = func(id string) (session.TerminalSnapshot, bool) {
		fullCalls++
		return session.TerminalSnapshot{ID: id, Title: "官网", Command: "pnpm dev", Status: "running", Ports: []int{5173}, Output: "ready on :5173"}, true
	}
	slot := newRowSlot(session.TimelineRow{
		ID:   "g-t",
		Role: "tools",
		Steps: []session.ToolStep{{Kind: "tool", Tool: &session.ToolCallEntry{
			CallID:   "c1",
			ToolName: "terminal_open",
			Details:  json.RawMessage(`{"subject":{"terminalId":"term-1","title":"官网","command":"pnpm dev","status":"running","ports":[5173]}}`),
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
	if metaCalls == 0 || fullCalls != 0 {
		t.Fatalf("expected row to read meta only, got meta=%d full=%d", metaCalls, fullCalls)
	}
	if err := tt.Click("官网 pnpm dev"); err != nil {
		t.Fatalf("click terminal row: %v", err)
	}
	tt.Frame()
	if fullCalls == 0 || !tt.HasText("ready on :5173") {
		t.Fatalf("expected dialog to read full output, got full=%d texts=%q", fullCalls, tt.Texts())
	}
}

func TestProgressStepsReadAsDoneExceptTheRunningOne(t *testing.T) {
	progress := &gateway.RunProgress{Steps: []gateway.RunProgressStep{{Tool: "read", Target: "view.go"}, {Tool: "grep", Target: "IME"}}}
	running := session.ProgressSteps(progress, true)
	if running[0] != locales.ToolRead()+" view.go" || running[1] != locales.ToolRunningNamed("grep")+" IME" {
		t.Fatalf("only the last step of a running task is under way, got %q", running)
	}
	if ended := session.ProgressSteps(progress, false); ended[1] != "grep IME" {
		t.Fatalf("a finished task has no step under way, got %q", ended)
	}
}

func TestTaskPreviewDialogFadesInAndOut(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(session.NewHub(nil, "", session.HubHooks{}), nil)
	item := session.WorkItem{Kind: session.WorkSubagent, Key: "sub:s1", Title: "reviewer", Status: session.WorkDone, Prompt: "检查输入法"}
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		viewTaskPreviewDialog(ts, st, st.hub)
	}, 800, 600)
	defer tt.Close()
	tt.Frame()
	corner := func() uint8 {
		tt.Frame()
		return tt.Image().RGBAAt(4, 4).R
	}
	rest := corner()
	st.openTaskPreview(item, nil, ui.Element{})
	first := corner()
	tt.Advance(time.Second)
	dimmed := corner()
	if dimmed >= rest || first <= dimmed {
		t.Fatalf("the scrim must fade in: rest=%d first=%d settled=%d", rest, first, dimmed)
	}
	st.taskPreview.open.Set(false)
	if leaving := corner(); leaving >= rest {
		t.Fatalf("the scrim must fade out instead of vanishing: %d back to %d", leaving, rest)
	}
	tt.Advance(time.Second)
	if gone := corner(); gone != rest {
		t.Fatalf("the scrim stayed after closing: %d, want %d", gone, rest)
	}
}
