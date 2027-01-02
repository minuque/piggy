package workspace

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type loadClient struct {
	gateway.GatewayClient
	dirErr  error
	entries []gateway.DirectoryEntry
	listDir func(string) ([]gateway.DirectoryEntry, error)
	gitErr  error
	diff    *gateway.GitDiff
}

func (c *loadClient) ListDirectory(_ context.Context, _, dirPath string) ([]gateway.DirectoryEntry, error) {
	if c.listDir != nil {
		return c.listDir(dirPath)
	}
	return c.entries, c.dirErr
}

func (c *loadClient) GitDiffWithOptions(context.Context, string, string, string, bool) (*gateway.GitDiff, error) {
	return c.diff, c.gitErr
}

func (c *loadClient) GitCommits(context.Context, string, int, int) (*gateway.GitCommitsResponse, error) {
	return nil, c.gitErr
}

func loadHub(client gateway.GatewayClient) (*session.Hub, func(*testing.T)) {
	tasks := make(chan func(), 16)
	hub := session.NewHub(client, "", session.HubHooks{RunUI: func(fn func()) { tasks <- fn }})
	return hub, func(t *testing.T) {
		t.Helper()
		select {
		case fn := <-tasks:
			fn()
		case <-time.After(2 * time.Second):
			t.Fatal("no reply from the gateway stub")
		}
	}
}

func TestDirectoryListingStatesStayApart(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	client := &loadClient{dirErr: errors.New("boom")}
	hub, settle := loadHub(client)
	st := NewState()
	st.Cwd.Set("/w/one")
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { viewFilesLeftRail(ts, st, hub, Actions{}) }, 320, 600)
	defer tt.Close()

	st.EnsureDirLoaded(hub, ".")
	tt.Frame()
	if tt.HasText(locales.EmptyDirEmpty()) {
		t.Fatal("加载中不能说目录为空")
	}
	settle(t)
	tt.Frame()
	if tt.HasText(locales.EmptyDirEmpty()) || !tt.HasText(locales.EmptyDirFailed()) {
		t.Fatalf("读取失败不能说目录为空: %v", tt.Texts())
	}

	client.dirErr = nil
	if err := tt.Click(locales.CommonRetry()); err != nil {
		t.Fatal(err)
	}
	settle(t)
	tt.Frame()
	if tt.HasText(locales.EmptyDirFailed()) || !tt.HasText(locales.EmptyDirEmpty()) {
		t.Fatalf("重试成功后要清掉失败状态: %v", tt.Texts())
	}

	client.dirErr = errors.New("boom")
	st.loadDir(hub, ".", true)
	settle(t)
	st.SyncWorkspace(hub, "")
	st.Cwd.Set("/w/two")
	tt.Frame()
	if tt.HasText(locales.EmptyDirFailed()) {
		t.Fatal("切换目录后要清掉失败状态")
	}
}

func TestGitTabStaysWhenFirstReadFails(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	for _, c := range []struct {
		name   string
		client *loadClient
		want   Tab
	}{
		{"读取失败", &loadClient{gitErr: errors.New("boom")}, TabGit},
		{"不是仓库", &loadClient{}, TabFiles},
	} {
		hub, settle := loadHub(c.client)
		st := NewState()
		st.Cwd.Set("/w/one")
		st.RefreshGitSummary(hub)
		settle(t)
		st.ShowTab(hub, TabGit)
		if got := st.ActiveTab.Peek(); got != c.want {
			t.Fatalf("%s: tab %q, want %q", c.name, got, c.want)
		}
		if st.GitRepo.Peek() {
			t.Fatalf("%s: GitRepo 只表示确认是仓库", c.name)
		}
	}
}

func (c *loadClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *loadClient) OnDisconnect(func(error)) {}

func (c *loadClient) OnHostRequest(func(gateway.HostRequest) gateway.HostResponse) {}

func TestSubdirectoryListingStatesAndRetry(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	subErr := errors.New("permission denied")
	subCalls := 0
	client := &loadClient{
		listDir: func(dirPath string) ([]gateway.DirectoryEntry, error) {
			switch dirPath {
			case ".":
				return []gateway.DirectoryEntry{
					{Name: "sub", Kind: "directory"},
					{Name: "empty", Kind: "directory"},
					{Name: "root.go", Kind: "file"},
				}, nil
			case "sub":
				subCalls++
				if subErr != nil {
					return nil, subErr
				}
				return []gateway.DirectoryEntry{{Name: "inside.go", Kind: "file"}}, nil
			case "empty":
				return nil, nil
			default:
				return nil, nil
			}
		},
	}
	hub, settle := loadHub(client)
	st := NewState()
	st.Cwd.Set("/w/one")
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { viewFilesLeftRail(ts, st, hub, Actions{}) }, 360, 600)
	defer tt.Close()

	st.EnsureDirLoaded(hub, ".")
	settle(t)
	tt.Frame()

	if err := tt.Click("sub"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText(locales.EmptyDirFailed()) {
		t.Fatal("子目录加载中不能标成失败")
	}
	settle(t)
	tt.Frame()
	if !tt.HasText(locales.EmptyDirFailed()) || !tt.HasText(locales.CommonRetry()) {
		t.Fatalf("子目录加载失败后要显示失败提示和重试按钮: %v", tt.Texts())
	}
	if subCalls != 1 {
		t.Fatalf("subCalls = %d, want 1", subCalls)
	}

	subErr = nil
	if err := tt.Click(locales.CommonRetry()); err != nil {
		t.Fatal(err)
	}
	settle(t)
	tt.Frame()
	if subCalls != 2 {
		t.Fatalf("重试要再次调用 loadDir(sub): subCalls = %d", subCalls)
	}
	if tt.HasText(locales.EmptyDirFailed()) || !tt.HasText("inside.go") {
		t.Fatalf("重试成功后要清掉失败行并展示子节点: %v", tt.Texts())
	}

	if err := tt.Click("empty"); err != nil {
		t.Fatal(err)
	}
	settle(t)
	tt.Frame()
	if tt.HasText(locales.EmptyDirFailed()) || tt.HasText(locales.CommonRetry()) {
		t.Fatalf("空子目录不能标成失败: %v", tt.Texts())
	}
}

func TestNarrowSearchEmptyUsesRowState(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/w/one")
	hub := session.NewHub(nil, "", session.HubHooks{})
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { viewFilesLeftRail(ts, st, hub, Actions{}) }, 320, 600)
	defer tt.Close()

	st.FileFilter.Set("missing-file")
	st.SearchLoading.Set(false)
	st.FileFilterEntries.Set(nil)
	tt.Advance(time.Second)
	wantFile := locales.EmptyFileFilterNoMatch("missing-file")
	if !tt.HasText(wantFile) {
		t.Fatalf("缺少文件筛选无结果提示 %q: %v", wantFile, tt.Texts())
	}
	if tt.HasText(locales.CommonClearSearch()) {
		t.Fatal("窄栏文件筛选无结果不应再画清空搜索按钮")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, wantFile); !ok {
		t.Fatal("窄栏文件筛选无结果应保留 RoleStatus")
	}

	st.FileFilter.Set("? missing-text")
	st.SearchLoading.Set(false)
	st.SearchMatches.Set(nil)
	tt.Advance(time.Second)
	wantContent := locales.EmptyContentSearchNoMatch("missing-text")
	if !tt.HasText(wantContent) {
		t.Fatalf("缺少内容搜索无结果提示 %q: %v", wantContent, tt.Texts())
	}
	if tt.HasText(locales.CommonClearSearch()) {
		t.Fatal("窄栏内容搜索无结果不应再画清空搜索按钮")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, wantContent); !ok {
		t.Fatal("窄栏内容搜索无结果应保留 RoleStatus")
	}
}

func TestFilesPaneFullWidthUntilFileOpens(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	st.Cwd.Set("/w/one")
	st.Open.Set(true)
	st.ActiveTab.Set(TabFiles)
	st.setDir(".", []gateway.DirectoryEntry{{Name: "README.md", Kind: "file"}})
	st.FileTreeRev.Set(st.FileTreeRev.Peek() + 1)
	hub := session.NewHub(nil, "", session.HubHooks{})
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { Body(ts, st, hub, Actions{}) }, 900, 600)
	defer tt.Close()

	tt.Advance(time.Second)
	if tt.HasText(locales.WorkspaceFilesEmptyTitle()) {
		t.Fatal("未打开文件时不应再显示右侧空白分栏")
	}
	if _, ok := tt.Find(locales.SidebarResize()); ok {
		t.Fatal("未打开文件时目录树占满全宽，不应有分栏拖条")
	}
	if _, ok := tt.Find(locales.WorkspaceSearch()); ok {
		t.Fatal("目录树搜索栏默认收起，由表头搜索按钮展开")
	}
	st.toggleFileSearch()
	tt.Advance(time.Second)
	searchRect, ok := tt.Find(locales.WorkspaceSearch())
	if !ok || searchRect.W < 800 {
		t.Fatalf("未打开文件时目录树搜索栏应占满全宽，got rect=%+v ok=%v", searchRect, ok)
	}

	st.OpenFile(hub, "README.md", 0)
	st.File.SetText("# Hello")
	st.File.Loading.Set(false)
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.SidebarResize()); !ok {
		t.Fatal("打开文件后应立即恢复分栏")
	}
	splitSearchRect, ok := tt.Find(locales.WorkspaceSearch())
	if !ok || splitSearchRect.W >= 500 {
		t.Fatalf("打开文件后目录树应回到分栏宽度，got rect=%+v ok=%v", splitSearchRect, ok)
	}

	st.CloseFileTab(hub, "README.md")
	tt.Advance(time.Second)
	if tt.HasText(locales.WorkspaceFilesEmptyTitle()) {
		t.Fatal("关闭最后一个文件后不应再显示右侧空白分栏")
	}
	if _, ok := tt.Find(locales.SidebarResize()); ok {
		t.Fatal("关闭最后一个文件后应回到全宽目录树")
	}
}
