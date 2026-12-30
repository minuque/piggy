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
	gitErr  error
	diff    *gateway.GitDiff
}

func (c *loadClient) ListDirectory(context.Context, string, string) ([]gateway.DirectoryEntry, error) {
	return c.entries, c.dirErr
}

func (c *loadClient) GitDiffWithOptions(context.Context, string, string, string, bool) (*gateway.GitDiff, error) {
	return c.diff, c.gitErr
}

func (c *loadClient) GitCommits(context.Context, string, int) (*gateway.GitCommitsResponse, error) {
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
