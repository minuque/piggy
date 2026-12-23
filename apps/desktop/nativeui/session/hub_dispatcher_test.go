package session

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type dispatchClient struct {
	gateway.GatewayClient
	calls chan string
	err   error
}

func (c *dispatchClient) OnEvent(func(gateway.ServerEvent)) {}
func (c *dispatchClient) OnDisconnect(func(error))          {}

func (c *dispatchClient) WorkspaceCommands(context.Context, string, string) (*gateway.WorkspaceCommandsResponse, error) {
	return nil, errors.New("stub")
}

func (c *dispatchClient) MergeDispatch(_ context.Context, id string) ([]gateway.DispatchRecord, error) {
	c.calls <- "merge:" + id
	return []gateway.DispatchRecord{{ID: id, Status: gateway.DispatchCompleted, Acknowledged: true}}, c.err
}

func dispatchHub(client gateway.GatewayClient, hooks HubHooks) *Hub {
	h := NewHub(client, "", hooks)
	h.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "bot", SessionName: "Dispatcher", Dispatcher: true, Cwd: `C:\piggy\dispatcher`, UpdatedAt: 99},
			{ID: "ask", SessionName: "提问", DispatchedBy: "bot", Cwd: `C:\work`, UpdatedAt: 5},
			{ID: "plain", SessionName: "普通", Cwd: `C:\work`, UpdatedAt: 4},
		},
		Dispatches: []gateway.DispatchRecord{
			{ID: "run", Title: "运行", Status: gateway.DispatchRunning, UpdatedAt: 90},
			{ID: "old", Title: "旧完成", Status: gateway.DispatchCompleted, Summary: "好了\n细节", UpdatedAt: 10},
			{ID: "stopped", Title: "停止", Status: gateway.DispatchStopped, UpdatedAt: 30},
			{ID: "wt", Title: "分支", Status: gateway.DispatchCompleted, WorktreePath: "w", DiffStats: &gateway.DispatchDiffStats{Files: 3, Insertions: 8, Deletions: 2, AheadCommits: 1}, UpdatedAt: 20},
			{ID: "fail", Title: "失败", Status: gateway.DispatchFailed, Error: "429", Summary: "一半", UpdatedAt: 1},
			{ID: "ask", ChildSessionID: "ask", Title: "提问", Status: gateway.DispatchWaiting, Acknowledged: true, UpdatedAt: 2},
			{ID: "acked", Status: gateway.DispatchCompleted, Acknowledged: true, UpdatedAt: 95},
			{ID: "cleaned", Status: gateway.DispatchFailed, WorktreePath: "x", Cleaned: true, UpdatedAt: 96},
		},
	})
	return h
}

func TestAttentionRowsOrderAndFilter(t *testing.T) {
	h := dispatchHub(nil, HubHooks{})
	want := []AttentionRow{
		{TaskID: "ask", SessionID: "ask", Title: "提问", Group: AttentionWaiting, UpdatedAt: 2},
		{TaskID: "fail", Title: "失败", Group: AttentionFailed, Detail: "429", UpdatedAt: 1},
		{TaskID: "stopped", Title: "停止", Group: AttentionDone, Stopped: true, UpdatedAt: 30},
		{TaskID: "wt", Title: "分支", Group: AttentionDone, Worktree: true, Files: 3, Added: 8, Deleted: 2, Unmerged: true, UpdatedAt: 20},
		{TaskID: "old", Title: "旧完成", Group: AttentionDone, Detail: "好了", UpdatedAt: 10},
		{TaskID: "run", Title: "运行", Group: AttentionRunning, UpdatedAt: 90},
	}
	if got := h.AttentionRows(); !slices.Equal(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	h.HandleServerEvent(gateway.ServerEvent{Type: "dispatch_ledger_updated"})
	if got := h.AttentionRows(); len(got) != 0 {
		t.Fatalf("ledger update kept %+v", got)
	}
}

func TestDispatcherStaysOutOfSessionLists(t *testing.T) {
	h := dispatchHub(nil, HubHooks{})
	h.ActiveSessionID = "bot"
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "bot", Name: "Dispatcher", Cwd: `C:\piggy\dispatcher`, Phase: "idle", Attached: true, Revision: 1, Readonly: true})
	h.upsertSessionFromSnapshot(h.Transcript.Snapshot)
	if len(h.Sessions) != 2 || len(h.SearchSessions("Dispatcher")) != 0 {
		t.Fatalf("sessions = %+v", h.Sessions)
	}
	if s, ok := h.SessionByID("bot"); !ok || h.SessionTitle(s) != "调度器" {
		t.Fatalf("dispatcher = %+v %v", s, ok)
	}
	if h.ActiveCwd() != "" || h.HomeTargetCwd() != `C:\work` || h.ActiveReadonly() {
		t.Fatalf("cwd = %q home = %q readonly = %v", h.ActiveCwd(), h.HomeTargetCwd(), h.ActiveReadonly())
	}
	if p, ok := h.ParentOf("ask"); !ok || p.ID != "bot" {
		t.Fatalf("parent of a dispatched session = %+v", p)
	}
	if _, ok := h.ParentOf("plain"); ok {
		t.Fatal("an ordinary session has no way back")
	}
}

func TestMergeDispatchReportsOnceAndIgnoresRepeatedClicks(t *testing.T) {
	for _, failure := range []error{nil, errors.New("merge conflict")} {
		client := &dispatchClient{calls: make(chan string, 4), err: failure}
		ui := make(chan func(), 4)
		var kinds []string
		h := dispatchHub(client, HubHooks{RunUI: func(fn func()) { ui <- fn }, OnNotice: func(kind, _ string) { kinds = append(kinds, kind) }})
		h.MergeDispatch("wt", "分支")
		h.MergeDispatch("wt", "分支")
		if i := slices.IndexFunc(h.AttentionRows(), func(r AttentionRow) bool { return r.TaskID == "wt" }); !h.AttentionRows()[i].Busy {
			t.Fatal("a merging task must be busy")
		}
		select {
		case fn := <-ui:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("merge did not finish")
		}
		want, left := "success", 0
		if failure != nil {
			want, left = "error", 6
		}
		if len(client.calls) != 1 || !slices.Equal(kinds, []string{want}) || len(h.AttentionRows()) != left {
			t.Fatalf("calls=%d kinds=%v rows=%d", len(client.calls), kinds, len(h.AttentionRows()))
		}
	}
}

func TestDescribeDispatchTool(t *testing.T) {
	cases := []struct{ name, tool, input, details, verb, live, target string }{
		{"派发中", "dispatch_task", `{"title":"登录页","prompt":"重写"}`, ``, "已派发任务", "正在派发任务", "登录页"},
		{"已派发", "dispatch_task", `{"title":"登录页"}`, `{"subject":{"taskId":"t","sessionId":"ask","title":"登录页","status":"dispatched"}}`, "已派发任务", "正在派发任务", "登录页"},
		{"目录被占用", "dispatch_task", `{"title":"登录页"}`, `{"subject":{"title":"登录页","status":"blocked"}}`, "任务未派发", "正在派发任务", "登录页 · 目录被占用"},
		{"查看", "dispatch_list", `{}`, `{"subject":{"count":0}}`, "已查看任务", "正在查看任务", "0 个任务"},
		{"消掉", "dispatch_ack", `{"tasks":["a","b"]}`, `{"subject":{"count":2}}`, "已消掉任务", "正在消掉任务", "2 个任务"},
		{"清理", "dispatch_cleanup", `{"task":"t"}`, `{"subject":{"taskId":"t","title":"登录页"}}`, "已清理任务工作区", "正在清理任务工作区", "登录页"},
		{"迁出", "dispatch_handoff_worktree", `{"session":"s","branch":"fix/a"}`, `{"subject":{"sessionId":"n"}}`, "已移到 Worktree", "正在移到 Worktree", "fix/a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := describeTool(&ToolCallEntry{ToolName: c.tool, Verb: c.tool, Input: json.RawMessage(c.input), Details: json.RawMessage(c.details)})
			if got.Verb != c.verb || got.LiveVerb != c.live || got.Target != c.target {
				t.Fatalf("got %q %q %q", got.Verb, got.LiveVerb, got.Target)
			}
		})
	}
}

func TestDispatchReportRow(t *testing.T) {
	for status, want := range map[string][2]string{"completed": {"任务完成：登录页", ""}, "failed": {"任务失败：登录页", "error"}, "stopped": {"任务停止：登录页", ""}} {
		row, ok := buildSystemTimelineRow(gateway.TranscriptItem{ID: "e", Event: &gateway.SystemEvent{
			Kind: "extension_message", CustomType: DispatchCustomType,
			Subject: json.RawMessage(`{"taskId":"t","sessionId":"ask","title":"登录页","status":"` + status + `"}`),
			Content: []gateway.ContentPart{{Type: "text", Text: "<sender kind=\"dispatch\">\n好了\n</sender>"}},
		}})
		if !ok || row.EventTitle != want[0] || row.EventLevel != want[1] || row.EventBody != "好了" || row.Dispatch == nil {
			t.Fatalf("%s: %+v", status, row)
		}
	}
}

func TestDispatchSessionResolvesByTask(t *testing.T) {
	h := dispatchHub(nil, HubHooks{})
	h.ActiveSessionID = "plain"
	for _, c := range []struct {
		subject DispatchSubject
		want    string
	}{{DispatchSubject{SessionID: "ask"}, "ask"}, {DispatchSubject{TaskID: "ask"}, "ask"}, {DispatchSubject{SessionID: "gone"}, ""}, {DispatchSubject{}, ""}} {
		if got := h.DispatchSession(c.subject); got != c.want {
			t.Fatalf("%+v → %q", c.subject, got)
		}
	}
}

func TestARestartDuringAQuestionLeavesNothingToAnswer(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	child := gateway.SessionMetadata{ID: "ask", SessionName: "提问", DispatchedBy: "bot", AwaitingAnswer: true}
	bot := gateway.SessionMetadata{ID: "bot", Dispatcher: true}
	record := gateway.DispatchRecord{ID: "t", ChildSessionID: "ask", Title: "提问", Status: gateway.DispatchWaiting}
	h.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:        []gateway.SessionMetadata{bot, child},
		Dispatches:      []gateway.DispatchRecord{record},
		RunningSessions: map[string]int64{"ask": 100},
	})
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "ask", Phase: "turn", Revision: 1, Transcript: []gateway.TranscriptItem{{
		ID: "call", Role: "tool", ToolCallID: "tc", ToolName: "ask_user_question", Status: "running",
		Input: json.RawMessage(`{"questions":[{"question":"用哪个？","header":"选择","options":[{"label":"甲"},{"label":"乙"}]}]}`),
	}}})
	if h.Bucket("ask").waitingAsk == "" || h.SessionState("ask") != "waiting" || h.AttentionRows()[0].Group != AttentionWaiting {
		t.Fatalf("before: %q %+v", h.SessionState("ask"), h.AttentionRows())
	}

	child.AwaitingAnswer = false
	record.Status, record.Interrupted, record.Error = gateway.DispatchStopped, gateway.InterruptedQuestion, "The gateway restarted"
	h.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:   []gateway.SessionMetadata{bot, child},
		Dispatches: []gateway.DispatchRecord{record},
	})
	row := h.AttentionRows()[0]
	if h.SessionState("ask") == "waiting" || row.Group != AttentionDone || !row.Stopped || row.Detail != locales.DispatchQuestionCut() {
		t.Fatalf("after: %q %+v", h.SessionState("ask"), row)
	}
}
