package nativeui

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const dropCwd = `G:\AICode\piggy`

func newDropWorkbench(t *testing.T) (*Workbench, *ui.Tester) {
	t.Helper()
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "当前会话", Cwd: dropCwd, UpdatedAt: 2000},
			{ID: "s2", SessionName: "目标会话", Cwd: dropCwd, UpdatedAt: 1000},
		},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.sidebar.SyncStatus(wb.hub)
	wb.sidebar.Rebuild(wb.hub)
	return wb, ui.NewTester(wb.View, 1100, 720)
}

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

func TestComposerFileDragShowsDropVeilAndStillTakesTheDrop(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.composer.DisabledSig.Set(false)
	tt.Frame()

	btn, ok := tt.Find(locales.ComposerAddAttachment())
	if !ok {
		t.Fatal("composer attach button not found")
	}
	at := ui.Point{X: btn.X + btn.W + 40, Y: btn.Y + btn.H/2}
	if tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil shown before any drag")
	}
	if !tt.DragFiles(at) {
		t.Fatal("composer card does not take files")
	}
	tt.Frame()
	if !tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil not shown while files are dragged over the composer")
	}
	tt.DragFilesOut()
	tt.Advance(time.Second)
	if tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil still shown after the files left")
	}

	tt.DragFiles(at)
	tt.Frame()
	file := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !tt.DropFiles(at, file) {
		t.Fatal("drop veil swallows the file drop")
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
