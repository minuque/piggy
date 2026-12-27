package nativeui

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const dropCwd = `G:\AICode\piggy`

func TestDropOnPinSlotPinsTheSession(t *testing.T) {
	wb, tt := newDropWorkbench(t)

	row, ok := tt.Find("目标会话")
	if !ok {
		t.Fatal("target session not found")
	}
	from := row.Center()
	tt.PressButton(from, 0, 1)
	tt.MoveTo(ui.Point{X: from.X, Y: from.Y + 12})
	tt.MoveTo(ui.Point{X: from.X, Y: from.Y + 24})
	tt.Advance(time.Second)

	slot, ok := tt.Find(locales.SidebarPinned())
	if !ok {
		t.Fatal("pin slot not shown while dragging an unpinned session")
	}
	target := ui.Point{X: slot.X + slot.W/2, Y: slot.Y + slot.H - 4}
	tt.MoveTo(target)
	tt.ReleaseButton(target, 0)
	tt.Advance(time.Second)

	if got := wb.sidebar.PinnedIDs; len(got) != 1 || got[0] != "s2" {
		t.Fatalf("pinned = %v, want [s2] after dropping on the slot", got)
	}
}

type archiveClient struct {
	gateway.GatewayClient
	archived chan []string
}

func (c *archiveClient) PatchSessionArchives(_ context.Context, archive, _ []string) (map[string]int64, error) {
	c.archived <- archive
	return nil, nil
}

func TestDropOnArchiveSlotArchivesTheSessionAndKeepsTheSelection(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	if tt.HasText(locales.SidebarDropToArchive()) {
		t.Fatal("archive slot shown before any drag")
	}
	row, ok := tt.Find("目标会话")
	if !ok {
		t.Fatal("target session not found")
	}
	from := row.Center()
	tt.PressButton(from, 0, 1)
	tt.MoveTo(ui.Point{X: from.X, Y: from.Y + 12})
	tt.MoveTo(ui.Point{X: from.X, Y: from.Y + 24})
	tt.Advance(time.Second)

	hint, ok := tt.Find(locales.SidebarDropToArchive())
	if !ok {
		t.Fatal("archive slot not shown while dragging a session")
	}
	client := &archiveClient{GatewayClient: gateway.NewWSGatewayClient("http://127.0.0.1:1", ""), archived: make(chan []string, 1)}
	wb.hub.Client = client
	target := hint.Center()
	tt.MoveTo(target)
	tt.ReleaseButton(target, 0)
	tt.Advance(time.Second)

	select {
	case got := <-client.archived:
		if len(got) != 1 || got[0] != "s2" {
			t.Fatalf("archived = %v, want [s2]", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("dropping on the archive slot did not archive the session")
	}
	if got := wb.hub.ActiveSessionID; got != "s1" {
		t.Fatalf("active session = %q, want s1 kept after dropping on the archive slot", got)
	}
	if tt.HasText(locales.SidebarDropToArchive()) {
		t.Fatal("archive slot still shown after the drop")
	}
}

func TestSlightDragOnSessionRowKeepsClickSelection(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "当前会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 2000},
			{ID: "s2", SessionName: "目标会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 1000},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.sidebar.SyncStatus(wb.hub)
	wb.sidebar.Rebuild(wb.hub)
	tt := ui.NewTester(wb.View, 1100, 720)

	r, ok := tt.Find("目标会话")
	if !ok {
		t.Fatal("target session not found")
	}
	from := r.Center()
	to := ui.Point{X: from.X, Y: from.Y + 5}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(to)
	tt.ReleaseButton(to, 0)
	tt.Frame()

	if got := wb.hub.ActiveSessionID; got != "s2" {
		t.Fatalf("active session = %q, want clicked s2 after slight drag", got)
	}
}

func TestSessionContextMenuCopiesID(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "sess-abc", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	tt.SetClipboard("before")

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	if err := tt.Click("复制会话 ID"); err != nil {
		t.Fatalf("click copy session id: %v", err)
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "sess-abc" {
		t.Fatalf("clipboard = %q, want session id", got)
	}
}

func TestSessionContextMenuOpensTree(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "sess-abc", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	if err := tt.Click("会话树"); err != nil {
		t.Fatalf("click session tree: %v", err)
	}
	tt.Frame()
	if wb.hub.ActiveSessionID != "sess-abc" || !wb.sessionTree.Open.Peek() {
		t.Fatalf("active = %q, tree open = %v", wb.hub.ActiveSessionID, wb.sessionTree.Open.Peek())
	}
}

func TestDeleteEnabledForIdleActiveAndDisabledForRunningSession(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "当前会话", Cwd: `G:\AICode\piggy`},
			{ID: "s2", SessionName: "运行会话", Cwd: `G:\AICode\piggy`},
		},
		RunningSessions: map[string]int64{"s2": 1},
	})
	wb.hub.ActiveSessionID = "s1"
	tt := ui.NewTester(wb.View, 1100, 720)

	for _, tc := range []struct {
		title string
		open  bool
	}{{"运行会话", false}, {"当前会话", true}} {
		if err := tt.RightClick(tc.title); err != nil {
			t.Fatalf("right click %s: %v", tc.title, err)
		}
		tt.Frame()
		if _, ok := tt.Find("删除会话"); !ok {
			t.Fatalf("delete session menu item not found for %s", tc.title)
		}
		_ = tt.Click("删除会话")
		tt.Frame()
		if got := wb.sidebar.DeleteConfirmOpen.Peek(); got != tc.open {
			t.Fatalf("delete confirm open=%v for %s, want %v", got, tc.title, tc.open)
		}
	}
}

func TestSelectingASessionLeavesOtherFoldersCollapsed(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "a", SessionName: "甲", Cwd: "/w/alpha", UpdatedAt: 300},
			{ID: "b", SessionName: "乙", Cwd: "/w/beta", UpdatedAt: 200},
			{ID: "p", SessionName: "丙", Cwd: "/w/gamma", UpdatedAt: 100},
			{ID: "sub", ParentSessionID: "b", Subagent: true, Cwd: "/w/beta"},
		},
	})
	wb.hub.SelectSession("a")
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "a", Cwd: "/w/alpha", Phase: "idle", Attached: true, Revision: 1})
	wb.sidebar.PinnedIDs = []string{"p"}
	wb.sidebar.Collapsed = []string{"alpha", "gamma"}

	for _, id := range []string{"b", "sub", "p"} {
		wb.hub.SelectSession(id)
		for _, folder := range []string{"alpha", "gamma"} {
			if !wb.sidebar.IsCollapsed(folder) {
				t.Fatalf("selecting %q expanded the folder %q it is not listed in", id, folder)
			}
		}
	}

	wb.sidebar.Collapsed = []string{"alpha", "beta"}
	wb.hub.SelectSession("b")
	if wb.sidebar.IsCollapsed("beta") || !wb.sidebar.IsCollapsed("alpha") {
		t.Fatalf("selecting a session must reveal its own folder only, collapsed = %v", wb.sidebar.Collapsed)
	}
}

func TestSubagentRowOffersSessionActions(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "main", SessionName: "主会话", Cwd: "/w/alpha", UpdatedAt: 9},
			{ID: "idle", ParentSessionID: "main", Subagent: true, SessionName: "空闲代理", Cwd: "/w/alpha"},
			{ID: "busy", ParentSessionID: "main", Subagent: true, SessionName: "忙碌代理", Cwd: "/w/alpha"},
		},
		RunningSessions: map[string]int64{"busy": 1},
	})
	wb.hub.SelectSession("main")
	for _, tc := range []struct {
		title   string
		confirm bool
	}{{"忙碌代理", false}, {"空闲代理", true}} {
		tt := ui.NewTester(wb.View, 1100, 720)
		tt.Frame()
		if err := tt.RightClick(tc.title); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		for _, label := range []string{locales.SidebarSettle(), locales.SidebarCopySessionID(), locales.SidebarSessionTree(), locales.SidebarExportHTML()} {
			if _, ok := tt.Find(label); !ok {
				t.Fatalf("%s: menu lacks %q", tc.title, label)
			}
		}
		if _, ok := tt.Find(locales.SidebarDeleteSession()); !ok {
			t.Fatalf("%s: menu lacks delete", tc.title)
		}
		_ = tt.Click(locales.SidebarDeleteSession())
		tt.Frame()
		if got := wb.sidebar.DeleteConfirmOpen.Peek(); got != tc.confirm {
			t.Fatalf("%s: delete confirm = %v, want %v", tc.title, got, tc.confirm)
		}
		tt.Close()
	}
}
