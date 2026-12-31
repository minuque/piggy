package sidebar

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestPinnedProjectHeaderUnpinsWithoutFolding(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "one", SessionName: "会话", Cwd: "/w/a", UpdatedAt: 1},
	}})
	st := NewState()
	var toggled []string
	act := Actions{TogglePinnedProject: func(cwd string) { toggled = append(toggled, cwd) }}
	ts := theme.NewThemeState()
	row := RowItem{Kind: "header", Project: true, Label: "a", Cwd: "/w/a", Pinned: true, Count: 1}
	tt := ui.NewTester(func() { viewGroupHeader(ts, st, hub, act, row) }, 300, 100)
	defer tt.Close()
	collapsed := st.IsCollapsed("a")
	if err := tt.Click(locales.SidebarUnpinProject("a")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(toggled) != 1 || toggled[0] != "/w/a" {
		t.Fatalf("toggled = %v", toggled)
	}
	if st.IsCollapsed("a") != collapsed {
		t.Fatal("unpinning must not fold the project")
	}
}
