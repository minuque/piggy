package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestReadonlySessionShowsItsUpgradeEntry(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:     []gateway.SessionMetadata{{ID: "s", SessionName: "会话甲", Cwd: dropCwd}},
		WorkspaceGit: map[string]gateway.WorkspaceGit{dropCwd: {Branch: "main"}},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	wb.hub.SelectSession("s")
	show := func(revision int, readonly bool) {
		wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s", Cwd: dropCwd, Phase: "idle", Attached: true, Revision: revision, Readonly: readonly})
		tt.Advance(time.Second)
	}
	show(1, true)
	if access := wb.header.Access.Peek(); !tt.HasText(locales.SessionReadonly()) || !access.CanMove || access.Busy {
		t.Fatalf("access = %+v", access)
	}
	show(2, false)
	if tt.HasText(locales.SessionReadonly()) {
		t.Fatal("a writable session must drop the mark")
	}
}
