package nativeui

import (
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestDockStaysWithTheSessionThatOpenedIt(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", SessionName: "甲", Cwd: dropCwd, UpdatedAt: 200},
		{ID: "s2", SessionName: "乙", Cwd: dropCwd, UpdatedAt: 190},
	}})
	step := func(id string, want dockView, full bool) {
		t.Helper()
		wb.hub.SelectSession(id)
		tt.Advance(time.Second)
		if wb.currentDock() != want || wb.dock.full.Peek() != full {
			t.Fatalf("%s: dock %v full %v, want %v %v", id, wb.currentDock(), wb.dock.full.Peek(), want, full)
		}
	}
	step("s1", dockNone, false)
	wb.openDock(dockFiles)
	wb.dock.full.Set(true)
	tt.Advance(time.Second)
	step("s2", dockNone, false)
	wb.openDock(dockBoard)
	tt.Advance(time.Second)
	step("s1", dockFiles, true)
	step("s2", dockBoard, false)
	wb.closeDock()
	tt.Advance(time.Second)
	step("s1", dockFiles, true)
	step("s2", dockNone, false)
}
