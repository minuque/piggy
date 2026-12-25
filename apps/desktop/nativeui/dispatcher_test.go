package nativeui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type dispatchClient struct {
	gateway.GatewayClient
	mu      sync.Mutex
	calls   []string
	records []gateway.DispatchRecord
}

func (c *dispatchClient) DoJSON(context.Context, string, string, any, any) error {
	return errors.New("stub: no JSON endpoints")
}

func (c *dispatchClient) note(call string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, call)
	return errors.New("stub")
}

func (c *dispatchClient) called(want string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, call := range c.calls {
		if call == want {
			return true
		}
	}
	return false
}

func (c *dispatchClient) RefreshDispatches(context.Context) ([]gateway.DispatchRecord, error) {
	_ = c.note("refresh")
	return c.records, nil
}

func (c *dispatchClient) CleanupDispatch(_ context.Context, id string, force bool) ([]gateway.DispatchRecord, error) {
	if force {
		id += ":force"
	}
	return nil, c.note("cleanup:" + id)
}

func TestDispatcherEntryAndAttentionInbox(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{BetaEntries: true})
	wb.hub.Connected = true
	stale := []gateway.DispatchRecord{
		{ID: "t-run", Title: "升级依赖", Status: gateway.DispatchRunning},
		{ID: "t-wt", Title: "登录页", Status: gateway.DispatchCompleted, WorktreePath: "w", DiffStats: &gateway.DispatchDiffStats{}},
		{ID: "t-ask", ChildSessionID: "ask", Title: "选方案", Status: gateway.DispatchWaiting},
	}
	fresh := slices.Clone(stale)
	fresh[1].DiffStats = &gateway.DispatchDiffStats{Files: 2, Insertions: 18, Deletions: 7, AheadCommits: 1}
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "bot", SessionName: "Dispatcher", Dispatcher: true, UpdatedAt: 99},
			{ID: "plain", SessionName: "普通会话", Cwd: dropCwd, UpdatedAt: 9},
			{ID: "ask", SessionName: "提问会话", DispatchedBy: "bot", Cwd: dropCwd, UpdatedAt: 8},
		},
		Dispatches: stale,
	})
	for _, row := range wb.sidebar.Rows {
		if row.Session.ID == "bot" {
			t.Fatal("the dispatcher must not be an ordinary session row")
		}
	}
	tt := ui.NewTester(wb.View, 1100, 720)
	until := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			tt.Advance(20 * time.Millisecond)
		}
		tt.Advance(time.Second)
	}
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatalf("click %q: %v", name, err)
		}
		tt.Advance(time.Second)
	}
	entry := func() bool {
		for _, info := range tt.AccessAll() {
			if strings.HasPrefix(info.Name, locales.DispatcherTitle()+" · ") {
				return true
			}
		}
		return false
	}
	wb.hub.SelectSession("plain")
	tt.Advance(time.Second)
	if !entry() {
		t.Fatal("the sidebar must show the dispatcher entry with its counts")
	}
	wb.sidebar.ToggleScope(`C:\elsewhere`, wb.hub)
	tt.Advance(time.Second)
	if len(wb.sidebar.Rows) != 0 || !entry() {
		t.Fatal("project filtering must keep the dispatcher entry")
	}
	wb.sidebar.ClearScope(wb.hub)
	tt.Advance(time.Second)

	summary := "1 等待回答 · 1 待收尾 · 1 运行中"
	wb.hub.SelectSession("bot")
	tt.Advance(time.Second)
	client := &dispatchClient{records: stale}
	wb.hub.Client = client
	click(summary)
	until("the refresh", func() bool { return client.called("refresh") })
	if tt.HasText(locales.DispatchMerge()) {
		t.Fatal("nothing to merge yet")
	}
	client.mu.Lock()
	client.records = fresh
	client.mu.Unlock()
	click(locales.DispatchCleanup())
	until("the confirmation", func() bool { return tt.HasText(locales.DispatchCleanupMessage()) })
	if client.called("cleanup:t-wt") {
		t.Fatal("work committed since the last look must be confirmed before cleanup")
	}
	click(locales.CommonCancel())
	for _, want := range []string{"+18", "-7", locales.DispatchFiles(2), locales.DispatchMerge(), locales.DispatchCleanup(), "升级依赖"} {
		if !tt.HasText(want) {
			t.Fatalf("inbox misses %q", want)
		}
	}
	click(locales.DispatchCleanup())
	until("the confirmation again", func() bool { return tt.HasText(locales.DispatchCleanupMessage()) })
	if !tt.HasText(locales.DispatchCleanupMessage()) || client.called("cleanup:t-wt") {
		t.Fatal("unmerged work must be confirmed before cleanup")
	}
	click(locales.DispatchCleanup())
	for deadline := time.Now().Add(5 * time.Second); !client.called("cleanup:t-wt:force"); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("confirmed cleanup must be forced")
		}
	}
	wb.hub.Client = nil
	tt.Advance(time.Second)
	click(summary)
	click(locales.DispatchAnswer())
	if wb.hub.ActiveSessionID != "ask" {
		t.Fatalf("answer opened %q", wb.hub.ActiveSessionID)
	}
	click(locales.DispatcherBack())
	if wb.hub.ActiveSessionID != "bot" || wb.header.Title.Peek() != locales.DispatcherTitle() || wb.header.Cwd.Peek() != "" {
		t.Fatalf("back opened %q with title %q", wb.hub.ActiveSessionID, wb.header.Title.Peek())
	}
}

func TestReadonlySessionShowsItsUpgradeEntry(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{BetaEntries: true})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:     []gateway.SessionMetadata{{ID: "s", SessionName: "会话甲", Cwd: dropCwd}},
		WorkspaceGit: map[string]gateway.WorkspaceGit{dropCwd: {Branch: "main"}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	wb.hub.SelectSession("s")
	show := func(revision int, readonly bool) {
		wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s", Cwd: dropCwd, Phase: "idle", Attached: true, Revision: revision, Readonly: readonly})
		tt.Advance(time.Second)
	}
	show(1, true)
	if access := wb.header.Access.Peek(); !tt.HasText(locales.SessionReadonly()) || !access.CanMove || access.Busy {
		t.Fatalf("access = %+v", access)
	}
	show(2, false)
	if tt.HasText(locales.SessionReadonly()) {
		t.Fatal("a writable session must drop the mark")
	}
}

func TestNarrowHeaderKeepsTheTaskTitleReadable(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{BetaEntries: true})
	wb.hub.Connected = true
	const title = "只读调研登录流程"
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "bot", SessionName: "Dispatcher", Dispatcher: true},
			{ID: "s", SessionName: title, DispatchedBy: "bot", Cwd: dropCwd},
		},
		WorkspaceGit: map[string]gateway.WorkspaceGit{dropCwd: {Branch: "main"}},
	})
	wb.hub.SelectSession("s")
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s", Cwd: dropCwd, Phase: "idle", Attached: true, Revision: 1, Readonly: true})
	wb.workspace.GitRepo.Set(true)
	added, deleted := 1234, 567
	wb.workspace.GitDiff.Set(&gateway.GitDiff{Files: []gateway.GitDiffFile{{Added: &added, Deleted: &deleted}}})
	for _, width := range []float32{800, 1100} {
		tt := ui.NewTester(wb.View, width, 560)
		tt.Advance(2 * time.Second)
		back, ok := tt.AccessNamed(locales.DispatcherBack())
		if !ok {
			t.Fatalf("%v: no way back", width)
		}
		mark, ok := tt.AccessNamed(locales.SessionReadonly())
		if !ok {
			t.Fatalf("%v: no read-only mark", width)
		}
		var shown ui.Rect
		for _, info := range tt.AccessAll() {
			if info.Name == title && info.Bounds.X >= back.Bounds.X && info.Bounds.Y < 60 {
				shown = info.Bounds
			}
		}
		t.Logf("%v: back %+v title %+v mark %+v", width, back.Bounds, shown, mark.Bounds)
		if back.Bounds.X+back.Bounds.W > shown.X || shown.X+shown.W > mark.Bounds.X {
			t.Fatalf("%v: the header overlaps", width)
		}
		if shown.W < 56 {
			t.Fatalf("%v: the title is only %v wide", width, shown.W)
		}
	}
}

func TestNoticesStayBelowTheInboxBar(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{BetaEntries: true})
	wb.hub.Connected = true
	bot := gateway.SessionMetadata{ID: "bot", SessionName: "Dispatcher", Dispatcher: true}
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{bot}})
	wb.hub.SelectSession(bot.ID)
	before := wb.toastInset()
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:   []gateway.SessionMetadata{bot},
		Dispatches: []gateway.DispatchRecord{{ID: "t", Title: "登录页", Status: gateway.DispatchFailed}},
	})
	if after := wb.toastInset(); before != 0 || after <= 0 {
		t.Fatalf("inset %v → %v", before, after)
	}
}
