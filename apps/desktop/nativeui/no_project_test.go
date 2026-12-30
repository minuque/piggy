package nativeui

import (
	"context"
	"fmt"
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

func TestSidebarFilterOffersNoProject(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.Prefs.PinnedProjects = []string{"/w/alpha"}
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "主会话", Cwd: "/w/alpha", UpdatedAt: 9},
			{ID: "chat", SessionName: "徒步清单", Cwd: "/home/.piggy/scratch/chat", Ephemeral: true, UpdatedAt: 8},
		},
	})
	wb.sidebar.Rebuild(wb.hub)
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	wb.sidebar.ScopeMenuOpen.Set(true)
	tt.Advance(time.Second)

	chatName := session.ProjectName("")
	if gotZh := locales.In("zh-Hans").NoFolder(); gotZh != "对话" {
		t.Fatalf("zh-Hans noFolder = %q, want 对话", gotZh)
	}
	if gotEn := locales.In("en").NoFolder(); gotEn != "Chat" {
		t.Fatalf("en noFolder = %q, want Chat", gotEn)
	}

	allBox, ok := tt.Find(locales.SidebarAllProjects())
	if !ok {
		t.Fatal("筛选菜单缺少所有项目项")
	}
	chatBox, ok := tt.Find(chatName)
	if !ok {
		t.Fatalf("筛选菜单缺少 %q 项", chatName)
	}
	alphaBox, ok := tt.Find("alpha")
	if !ok {
		t.Fatal("筛选菜单缺少 alpha 项")
	}
	if !(allBox.Y < chatBox.Y && chatBox.Y < alphaBox.Y) {
		t.Fatalf("默认顺序不对: all=%v chat=%v alpha=%v，对话应位于所有项目后第二个", allBox.Y, chatBox.Y, alphaBox.Y)
	}

	tt.MoveTo(chatBox.Center())
	tt.Frame()
	if err := tt.Click(locales.SidebarPinProject(chatName)); err != nil {
		t.Fatalf("对话应支持置顶: %v", err)
	}
	tt.Frame()
	if !session.IsPinnedProject(wb.hub.Prefs, "") {
		t.Fatalf("pinnedProjects = %v, 点击置顶后应包含对话空路径", wb.hub.Prefs.PinnedProjects)
	}
	if len(wb.sidebar.Rows) == 0 || !wb.sidebar.Rows[0].Project || wb.sidebar.Rows[0].Cwd != "" || !wb.sidebar.Rows[0].Pinned {
		t.Fatalf("置顶对话后侧栏首个分组应为已置顶的对话，got %+v", wb.sidebar.Rows[0])
	}

	if err := tt.Click(chatName); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !wb.sidebar.MatchesScopeFilter("") || wb.sidebar.MatchesScopeFilter("/w/alpha") {
		t.Fatal("勾选对话后只留没有项目的会话")
	}
	wb.sidebar.SyncStatus(wb.hub)
	if !wb.sidebar.IsScoped("") {
		t.Fatal("同步偏好后对话的勾选不能丢")
	}
}

func TestComposerFooterProjectIsOnlyALabel(t *testing.T) {
	for _, noProject := range []bool{false, true} {
		wb, tt := newDockWorkbench(t, 1400)
		wb.composer.HomeMode.Set(false)
		wb.composer.ActiveCwdSig.Set("/w/footer-dir")
		wb.composer.NoProjectSig.Set(noProject)
		tt.Frame()
		_, shown := tt.Find("footer-dir")
		if shown == noProject {
			t.Fatalf("noProject = %v, shown = %v，底栏只在有项目时显示目录", noProject, shown)
		}
		if shown {
			_ = tt.Click("footer-dir")
			tt.Advance(time.Second)
			if wb.currentDock() != dockNone {
				t.Fatal("点击底栏目录不能展开侧边栏")
			}
		}
	}
}

func TestSidebarFilterAddsProjectFromFirstRow(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	picked := make(chan struct{}, 1)
	wb := NewWorkbench(WorkbenchOptions{PickDirectory: func() (string, error) {
		picked <- struct{}{}
		return "", nil
	}})
	wb.hub.Connected = true
	projects := make([]string, 30)
	for i := range projects {
		projects[i] = fmt.Sprintf("/w/project-%02d", i)
	}
	wb.hub.Prefs.PinnedProjects = projects
	wb.sidebar.Rebuild(wb.hub)
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Frame()
	if _, ok := tt.Find(locales.SidebarAddProject()); ok {
		t.Fatal("添加项目入口应只在筛选弹窗里出现")
	}
	wb.sidebar.ScopeMenuOpen.Set(true)
	wb.sidebar.ScopeSearchQuery.Set("project")
	tt.Advance(time.Second)
	if err := tt.Click(locales.SidebarAddProject()); err != nil {
		t.Fatalf("搜索时首行入口也必须可点: %v", err)
	}
	select {
	case <-picked:
	case <-time.After(2 * time.Second):
		t.Fatal("点击添加项目应打开目录选择")
	}
	if wb.sidebar.ScopeMenuOpen.Peek() || wb.sidebar.ScopeSearchQuery.Peek() != "" {
		t.Fatal("打开目录选择时应收起弹窗并清空搜索")
	}
}
