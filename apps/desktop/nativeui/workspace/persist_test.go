package workspace

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestLayoutIsSavedOnlyAndAtOnceWhenResizeEnds(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	path := theme.StateFilePath("native-workspace.json")
	st := NewState()
	tt := ui.NewTester(func() { Body(theme.NewThemeState(), st, session.NewHub(nil, "", session.HubHooks{}), Actions{}) }, 1200, 800)
	defer tt.Close()
	tt.Advance(time.Second)
	st.ResizeTreeBy(20)
	tt.Frame()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("打开面板和拖动途中都不该写盘：%v", err)
	}
	st.EndResizeTree()
	saved := NewState()
	saved.LoadPersisted()
	if want := st.TreeWidth.Peek(); want == DefaultTreeWidth || saved.TreeWidth.Peek() != want {
		t.Fatalf("松手后要立即存下宽度：got %v want %v", saved.TreeWidth.Peek(), want)
	}
}
