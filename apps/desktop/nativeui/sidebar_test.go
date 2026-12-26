package nativeui

import (
	"context"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const dropCwd = `G:\AICode\piggy`

func TestPinSlotTakesItsOwnSpaceAboveTheList(t *testing.T) {
	wb, tt := newDropWorkbench(t)

	before, ok := tt.Find(session.ProjectName(dropCwd))
	if !ok {
		t.Fatal("project header not found")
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

	slot, ok := tt.Find(locales.SidebarPinned())
	if !ok {
		t.Fatal("pin slot not shown while dragging an unpinned session")
	}
	header, _ := tt.Find(session.ProjectName(dropCwd))
	if slot.Y+slot.H > header.Y {
		t.Fatalf("pin slot %v overlaps project header %v", slot, header)
	}
	if header.Y <= before.Y {
		t.Fatalf("project header at %v, want pushed below %v by the slot", header.Y, before.Y)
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
	shelf, ok := tt.Find(locales.SidebarSettled() + " (0)")
	if !ok {
		t.Fatal("archived shelf trigger not found")
	}
	if hint.Y < shelf.Y+shelf.H {
		t.Fatalf("archive slot %v overlaps the archived shelf trigger %v", hint, shelf)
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

func TestSidebarResizeDropKeepsMainWidth(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	tt := ui.NewTester(wb.View, 1100, 720)

	widthBefore := wb.sidebar.Width.Peek()
	handle, ok := tt.Find(locales.SidebarResize())
	if !ok {
		t.Fatal("sidebar resize handle not found")
	}
	start := handle.Center()
	tt.PressButton(start, 0, 1)
	for i := 1; i <= 10; i++ {
		tt.MoveTo(ui.Point{X: start.X + float32(i*8), Y: start.Y})
	}
	end := ui.Point{X: start.X + 80, Y: start.Y}
	tt.ReleaseButton(end, 0)

	if got, want := wb.sidebar.Width.Peek(), widthBefore+80; got != want {
		t.Fatalf("width after drag = %v, want %v", got, want)
	}
	mainAtDrop, ok := tt.Find(locales.NewSession())
	if !ok {
		t.Fatal("main title not found")
	}
	tt.Advance(600 * time.Millisecond)
	mainAfter, ok := tt.Find(locales.NewSession())
	if !ok {
		t.Fatal("main title not found after settle")
	}
	if mainAtDrop.X != mainAfter.X || mainAtDrop.W != mainAfter.W {
		t.Fatalf("main moved after drop: at drop x=%v w=%v, after settle x=%v w=%v",
			mainAtDrop.X, mainAtDrop.W, mainAfter.X, mainAfter.W)
	}
}

func isDangerRed(img *image.RGBA, x, y float32) bool {
	c := img.RGBAAt(int(x), int(y))
	return c.R > 180 && c.G < 100 && c.B < 100
}

func isDangerTint(img *image.RGBA, x, y float32) bool {
	c := img.RGBAAt(int(x), int(y))
	return int(c.R)-int(c.G) > 15 && int(c.R)-int(c.B) > 15
}

func TestDangerMenuItemHighlightTinted(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	r, ok := tt.Find("删除会话")
	if !ok {
		t.Fatalf("delete session menu item not found")
	}
	midY := r.Y + r.H/2
	if isDangerTint(tt.Image(), r.X+2, midY) {
		t.Fatalf("delete item must not be tinted before highlight")
	}
	if err := tt.Hover("删除会话"); err != nil {
		t.Fatalf("hover delete session: %v", err)
	}
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if !isDangerTint(img, r.X+2, midY) {
		t.Fatalf("delete item left edge must be danger-tinted on highlight")
	}
	if !isDangerTint(img, r.X+r.W-3, midY) {
		t.Fatalf("delete item right edge must be danger-tinted on highlight")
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

func TestMenuItemIconMutedUntilHighlighted(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`}},
	})
	wb.hub.ThemeOverride = 2
	wb.syncThemePrefs()
	tt := ui.NewTester(wb.View, 1100, 720)

	if err := tt.RightClick("主会话"); err != nil {
		t.Fatalf("right click session: %v", err)
	}
	tt.Frame()
	r, ok := tt.Find("重命名")
	if !ok {
		t.Fatalf("rename menu item not found")
	}
	countBright := func() int {
		img := tt.Image()
		n := 0
		for y := r.Y + r.H/2 - 8; y < r.Y+r.H/2+8; y++ {
			for x := r.X + 6; x < r.X+26; x++ {
				c := img.RGBAAt(int(x), int(y))
				if c.R > 200 && c.G > 200 && c.B > 200 {
					n++
				}
			}
		}
		return n
	}
	if n := countBright(); n != 0 {
		t.Fatalf("rename icon must be muted before highlight, got %d bright pixels", n)
	}
	if err := tt.Hover("重命名"); err != nil {
		t.Fatalf("hover rename: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if n := countBright(); n == 0 {
		t.Fatalf("rename icon must lift to the highlight text color on highlight")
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
