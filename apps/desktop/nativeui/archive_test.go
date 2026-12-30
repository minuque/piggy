package nativeui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type archivePageClient struct {
	promptCaptureClient
	mu       sync.Mutex
	archives map[string]int64
	deleted  []string
	fail     string
}

func (c *archivePageClient) SessionRemoval(context.Context, []string) (gateway.SessionRemoval, error) {
	return gateway.SessionRemoval{}, nil
}

func (c *archivePageClient) DeleteSessions(_ context.Context, ids []string, _ bool) (*gateway.DeleteSessionsResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	resp := &gateway.DeleteSessionsResponse{}
	for _, id := range ids {
		if id == c.fail {
			resp.Failed = append(resp.Failed, gateway.SessionFailure{ID: id, Message: "busy"})
			continue
		}
		resp.Deleted = append(resp.Deleted, id)
	}
	c.deleted = resp.Deleted
	return resp, nil
}

func (c *archivePageClient) PatchSessionArchives(_ context.Context, _, unarchive []string) (map[string]int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := map[string]int64{}
	for id, at := range c.archives {
		if !slices.Contains(unarchive, id) {
			next[id] = at
		}
	}
	c.archives = next
	return next, nil
}

func (c *archivePageClient) RearchiveSessions(_ context.Context, archivedAt map[string]int64) (map[string]int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := map[string]int64{}
	for id, at := range c.archives {
		next[id] = at
	}
	for id, at := range archivedAt {
		next[id] = at
	}
	c.archives = next
	return next, nil
}

func openArchivePage(t *testing.T, count int) (*Workbench, *ui.Tester, *archivePageClient) {
	t.Helper()
	t.Setenv("PIGGY_HOME", t.TempDir())
	client := &archivePageClient{archives: map[string]int64{}}
	var sessions []gateway.SessionMetadata
	for i := range count {
		id := "a" + strconv.Itoa(i)
		cwd := "/w/alpha"
		if i%3 == 0 {
			cwd = "/w/beta"
		}
		sessions = append(sessions, gateway.SessionMetadata{ID: id, SessionName: fmt.Sprintf("归档会话%d号", i), Cwd: cwd, UpdatedAt: 9})
		client.archives[id] = time.Now().Add(-time.Duration(i) * 24 * time.Hour).UnixMilli()
	}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions})
	wb.hub.Archives = client.archives
	wb.hub.Client = client
	tt := ui.NewTester(wb.View, 1200, 760)
	t.Cleanup(tt.Close)
	wb.settings.OpenArchivePage(wb.hub, "")
	tt.Advance(time.Second)
	return wb, tt, client
}

func clickText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
}

func TestArchivePageBuildsOnlyVisibleRows(t *testing.T) {
	_, tt, _ := openArchivePage(t, 1500)
	if _, ok := tt.Find("归档会话0号"); !ok {
		t.Fatal("the newest archived session must be listed first")
	}
	if _, ok := tt.Find("归档会话900号"); ok {
		t.Fatal("rows out of view must not be built, or a large archive freezes the page")
	}
}

func TestArchiveSelectAllOnlyTakesTheFilteredProject(t *testing.T) {
	wb, tt, client := openArchivePage(t, 9)
	clickText(t, tt, "beta")
	clickText(t, tt, locales.ArchiveSelectAll())
	clickText(t, tt, locales.CommonDelete())
	if len(client.deleted) != 0 {
		t.Fatal("nothing may be deleted before the user confirms")
	}
	if _, ok := tt.Find(locales.ArchiveDeleteTitle(3)); !ok {
		t.Fatal("the dialog must say how many sessions are deleted")
	}
	pressDialogDelete(t, tt)
	frameUntil(t, tt, "confirming must delete the selected sessions", func() bool { return len(wb.hub.Sessions) == 6 })
	slices.Sort(client.deleted)
	if !slices.Equal(client.deleted, []string{"a0", "a3", "a6"}) {
		t.Fatalf("deleted = %v, hidden projects must stay untouched", client.deleted)
	}
}

func TestArchivePartialFailureKeepsTheRow(t *testing.T) {
	wb, tt, client := openArchivePage(t, 3)
	client.fail = "a1"
	clickText(t, tt, locales.ArchiveSelectAll())
	clickText(t, tt, locales.CommonDelete())
	pressDialogDelete(t, tt)
	frameUntil(t, tt, "the page must report the session that could not be deleted", func() bool {
		return tt.HasText(locales.ArchiveDeleteFailed(1))
	})
	if len(wb.hub.Sessions) != 1 || wb.hub.Sessions[0].ID != "a1" {
		t.Fatalf("sessions = %+v, a failed deletion must stay listed", wb.hub.Sessions)
	}
}

func TestArchiveUndoRestoreKeepsArchiveTime(t *testing.T) {
	wb, tt, _ := openArchivePage(t, 3)
	want := wb.hub.Archives["a2"]
	clickText(t, tt, "归档会话2号")
	clickText(t, tt, locales.SidebarRestoreShort())
	frameUntil(t, tt, "restoring must take the session out of the archive", func() bool { return len(wb.hub.Archives) == 2 })
	clickText(t, tt, locales.CommonUndo())
	frameUntil(t, tt, "undo must archive it again", func() bool { return len(wb.hub.Archives) == 3 })
	if got := wb.hub.Archives["a2"]; got != want {
		t.Fatalf("archived at %d, want %d: undo must not make an old session look new", got, want)
	}
}

func pressDialogDelete(t *testing.T, tt *ui.Tester) {
	t.Helper()
	dialog, ok := tt.Find(locales.CommonCancel())
	if !ok {
		t.Fatal("the delete dialog is not open")
	}
	center := dialog.Center()
	tt.ClickAt(ui.Point{X: center.X + dialog.W/2 + 30, Y: center.Y})
	tt.Advance(time.Second)
}

func TestSidebarArchiveLinksToTheFullPage(t *testing.T) {
	wb, tt, _ := openArchivePage(t, 12)
	wb.settings.Open.Set(false)
	wb.sidebar.SettledExpanded.Set(true)
	wb.sidebar.Rebuild(wb.hub)
	tt.Advance(time.Second)
	clickText(t, tt, locales.SidebarShowAllArchived(12))
	if !wb.settings.Open.Peek() || !tt.HasText(locales.ArchiveSelectAll()) {
		t.Fatal("the sidebar only lists recent archives, so it must lead to the archive page")
	}
}

func TestArchiveBulkDeleteSkipsRunningSessions(t *testing.T) {
	wb, tt, client := openArchivePage(t, 3)
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: wb.hub.Sessions, RunningSessions: map[string]int64{"a1": 1}})
	tt.Advance(time.Second)
	clickText(t, tt, locales.ArchiveSelectAll())
	clickText(t, tt, locales.CommonDelete())
	if !tt.HasText(locales.ArchiveDeleteTitle(2)) || !tt.HasText(locales.ArchiveDeleteSkipped(1)) {
		t.Fatal("the dialog must count only what is deleted and name the running session it skips")
	}
	pressDialogDelete(t, tt)
	frameUntil(t, tt, "idle sessions must be deleted", func() bool { return len(wb.hub.Sessions) == 1 })
	if slices.Contains(client.deleted, "a1") {
		t.Fatal("a running session must not be sent for deletion")
	}
}

func TestArchiveUndoSkipsSessionsDeletedMeanwhile(t *testing.T) {
	wb, tt, client := openArchivePage(t, 2)
	clickText(t, tt, "归档会话1号")
	clickText(t, tt, locales.SidebarRestoreShort())
	frameUntil(t, tt, "restoring must take the session out of the archive", func() bool { return len(wb.hub.Archives) == 1 })
	wb.hub.Sessions = slices.DeleteFunc(wb.hub.Sessions, func(s gateway.SessionMetadata) bool { return s.ID == "a1" })
	clickText(t, tt, locales.CommonUndo())
	time.Sleep(50 * time.Millisecond)
	client.mu.Lock()
	defer client.mu.Unlock()
	if _, ghost := client.archives["a1"]; ghost {
		t.Fatal("undo must not archive a session that no longer exists")
	}
}

func TestArchiveTitleClickOpensWithoutSelecting(t *testing.T) {
	wb, tt, _ := openArchivePage(t, 3)
	if err := tt.Hover("归档会话0号"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	clickText(t, tt, locales.TaskOpenSession())
	if wb.hub.ActiveSessionID != "a0" || wb.settings.Open.Peek() {
		t.Fatalf("title click must leave settings and open the session, active = %q", wb.hub.ActiveSessionID)
	}
	if _, ok := wb.hub.Archives["a0"]; !ok {
		t.Fatal("opening an archived session must keep it archived")
	}
}

func (c *archivePageClient) TranscriptPage(context.Context, string, string, string) (*gateway.TranscriptPageResponse, error) {
	return &gateway.TranscriptPageResponse{}, nil
}

func (c *archivePageClient) AttachSession(context.Context, string, string) (*gateway.SessionSnapshot, error) {
	return &gateway.SessionSnapshot{}, nil
}
