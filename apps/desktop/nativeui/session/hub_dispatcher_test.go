package session

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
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

func (c *dispatchClient) AckDispatches(_ context.Context, ids []string) ([]gateway.DispatchRecord, error) {
	c.calls <- "ack:" + strings.Join(ids, ",")
	return nil, c.err
}

func (c *dispatchClient) FollowUp(_ context.Context, id, message, _, _ string) (*gateway.SessionSnapshot, error) {
	c.calls <- "follow:" + id + ":" + message
	return nil, c.err
}

func (c *dispatchClient) RefreshDispatches(context.Context) ([]gateway.DispatchRecord, error) {
	return nil, nil
}

func (c *dispatchClient) CleanupDispatch(_ context.Context, id string, _ bool) ([]gateway.DispatchRecord, error) {
	c.calls <- "cleanup:" + id
	return nil, c.err
}

func (c *dispatchClient) TranscriptPage(context.Context, string, string, string) (*gateway.TranscriptPageResponse, error) {
	return nil, errors.New("stub")
}

func (c *dispatchClient) DetachSession(context.Context, string) error { return nil }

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
		{TaskID: "wt", Title: "分支", Group: AttentionDone, Worktree: true, Files: 3, Added: 8, Deleted: 2, Unmerged: true, Mergeable: true, UpdatedAt: 20},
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
	if s, ok := h.SessionByID("bot"); !ok || h.SessionTitle(s) != "Piggy" {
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

func TestDispatchTargetNamesTheWorkspace(t *testing.T) {
	cases := []struct{ name, input, subject, want string }{
		{"独立工作树", `{"title":"登录页"}`, `"strategy":"git-worktree","cwd":"g:/.piggy-worktrees/x/y","projectCwd":"g:/work/repo"`, "登录页 · 独立工作树 · repo"},
		{"目录名沿用派发时的写法", `{"title":"登录页","cwd":"g:/work/Repo"}`, `"strategy":"shared-readonly","cwd":"g:/work/Repo"`, "登录页 · 只读共享 · Repo"},
		{"临时目录不带路径", `{"title":"登录页"}`, `"strategy":"scratch","cwd":"c:/tmp/abc"`, "登录页 · 临时目录"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := describeTool(&ToolCallEntry{ToolName: "dispatch_task", Input: json.RawMessage(c.input), Details: json.RawMessage(`{"subject":{"title":"登录页","status":"dispatched",` + c.subject + `}}`)})
			if got.Target != c.want || !DispatchStarted(got) {
				t.Fatalf("got %q", got.Target)
			}
		})
	}
}

func TestUncommittedWorktreeIsNotMergeable(t *testing.T) {
	h := dispatchHub(nil, HubHooks{})
	stats := func(d gateway.DispatchDiffStats) AttentionRow {
		return h.attentionRow(gateway.DispatchRecord{ID: "t", Status: gateway.DispatchCompleted, Strategy: gateway.StrategyWorktree, ProjectCwd: `c:\WORK`, WorktreePath: "w", DiffStats: &d})
	}
	dirty := stats(gateway.DispatchDiffStats{Files: 1, Untracked: 1, Dirty: true, AheadCommits: 1})
	if dirty.Mergeable || !dirty.Dirty || !dirty.Unmerged || dirty.Untracked != 1 {
		t.Fatalf("dirty = %+v", dirty)
	}
	if clean := stats(gateway.DispatchDiffStats{Files: 1, AheadCommits: 1}); !clean.Mergeable || clean.Dirty {
		t.Fatalf("clean = %+v", clean)
	}
}

func TestFailedDispatchNeverLooksFinished(t *testing.T) {
	h := dispatchHub(nil, HubHooks{})
	h.applyDispatches([]gateway.DispatchRecord{{ID: "t", ChildSessionID: "ask", Status: gateway.DispatchRunning}})
	h.setRunningSince("ask", 100)
	h.setRunningSince("ask", 0)
	if got := h.SessionState("ask"); got != "unread" {
		t.Fatalf("before the ledger arrives: %q", got)
	}
	h.applyDispatches([]gateway.DispatchRecord{{ID: "t", ChildSessionID: "ask", Status: gateway.DispatchFailed}})
	if got := h.SessionState("ask"); got != "error" {
		t.Fatalf("failed task shows %q", got)
	}
	h.setRunningSince("ask", 200)
	h.setRunningSince("ask", 0)
	if h.Finished["ask"] != "error" {
		t.Fatalf("finished = %q", h.Finished["ask"])
	}
}

func TestInboxActionsReachTheGateway(t *testing.T) {
	client := &dispatchClient{calls: make(chan string, 4)}
	ui := make(chan func(), 8)
	h := dispatchHub(client, HubHooks{RunUI: func(fn func()) { ui <- fn }, OnNotice: func(string, string) {}})
	settle := func(want string) {
		t.Helper()
		if got := <-client.calls; got != want {
			t.Fatalf("call = %q, want %q", got, want)
		}
		(<-ui)()
	}
	h.AckDispatches()
	h.AckDispatches("fail", "old")
	h.AckDispatches("old")
	settle("ack:fail,old")
	h.CommitDispatch(AttentionRow{TaskID: "wt"})
	h.CommitDispatch(AttentionRow{TaskID: "wt", SessionID: "ask"})
	settle("follow:ask:" + locales.DispatchCommitMessage())

	h.ActiveSessionID = "ask"
	h.CleanupDispatch(AttentionRow{TaskID: "ask", SessionID: "ask"}, false)
	settle("cleanup:ask")
	if h.ActiveSessionID != "bot" {
		t.Fatalf("cleanup left %q open", h.ActiveSessionID)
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
