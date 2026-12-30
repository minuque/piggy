package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestConnectionLostOffersExactlyOneReconnect(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.splash.Finish(false)
	tt := ui.NewTester(wb.View, 1280, 800)
	defer tt.Close()
	wb.hub.ShowConnectionLost(locales.GatewayConnectFailed("dial tcp: refused"))
	wb.syncHubState()
	wb.sidebar.Rebuild(wb.hub)

	buttons := func() (n int) {
		for range 3 {
			tt.Frame()
			tt.Advance(500 * time.Millisecond)
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && (a.Name == locales.EmptyReconnect() || a.Name == locales.CommonRetry()) {
				n++
			}
		}
		return n
	}
	if n := buttons(); n != 1 {
		t.Fatalf("对话可见时重连入口 %d 个，应为 1: %v", n, tt.Texts())
	}
	if !tt.HasText(locales.EmptySidebarOffline()) {
		t.Fatalf("没有会话时侧栏要说未连接: %v", tt.Texts())
	}
	wb.openDock(dockBoard)
	wb.dock.full.Set(true)
	if n := buttons(); n != 1 {
		t.Fatalf("对话被全屏面板盖住时重连入口 %d 个，应为 1: %v", n, tt.Texts())
	}
}
