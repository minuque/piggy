package nativeui

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type folderClient struct {
	promptCaptureClient
	mu      sync.Mutex
	discard []bool
}

func (c *folderClient) SessionRemoval(context.Context, []string) (gateway.SessionRemoval, error) {
	return gateway.SessionRemoval{Files: 3, Folder: "/home/.piggy/scratch/chat", Subagents: 1, SideChats: 2}, nil
}

func (c *folderClient) DeleteSessions(_ context.Context, ids []string, discardFiles bool) (*gateway.DeleteSessionsResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.discard = append(c.discard, discardFiles)
	return &gateway.DeleteSessionsResponse{Deleted: ids}, nil
}

func (c *folderClient) discards() []bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]bool(nil), c.discard...)
}

func frameUntil(t *testing.T, tt *ui.Tester, reason string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if check() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(reason)
}

func TestHomeStartsNoProjectChat(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: "/w/alpha", UpdatedAt: 9}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Frame()
	if err := tt.Click(locales.HomeNoProject()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !session.IsNoProjectDraft(wb.hub.ActiveSessionID) {
		t.Fatalf("active = %q, the home entry must open a no-project draft", wb.hub.ActiveSessionID)
	}
}

func TestDeletingSessionWithFilesAsksFirst(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	client := &folderClient{}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.openPath = func(string) {}
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{{ID: "chat", SessionName: "徒步清单", Cwd: "/home/.piggy/scratch/chat", Ephemeral: true, UpdatedAt: 9}},
	})
	wb.hub.Client = client
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Frame()
	wb.sidebar.RequestDeleteSession(wb.hub, "chat")
	frameUntil(t, tt, "the dialog must say how many files are deleted with the session", func() bool {
		_, files := tt.Find(locales.DeleteSessionFiles(3))
		_, folder := tt.Find(locales.DeleteOpenFolder())
		_, agents := tt.Find(locales.DeleteSubagents(1))
		_, sides := tt.Find(locales.DeleteSideChats(2))
		return files && folder && agents && sides
	})
	if len(client.discards()) != 0 {
		t.Fatal("nothing may be deleted before the user confirms")
	}
	if err := tt.Click(locales.CommonDelete()); err != nil {
		t.Fatal(err)
	}
	frameUntil(t, tt, "confirming must delete the session", func() bool { return len(wb.hub.Sessions) == 0 })
	if got := client.discards(); len(got) != 1 || !got[0] {
		t.Fatalf("discardFiles = %v, the confirmed file count must reach the gateway", got)
	}
}
