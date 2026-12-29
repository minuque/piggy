package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestTerminalTabRenamesInPlace(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	wb.openDock(dockTerminal)
	tt.Advance(time.Second)
	sid := wb.activeSessionID.Peek()
	t.Cleanup(func() {
		for _, p := range wb.terminal.PanesOf(sid) {
			wb.terminal.CloseTab(sid, p.ID)
		}
	})
	pane := wb.terminal.PanesOf(sid)[0]
	rename := func(name string, end ui.Key) {
		t.Helper()
		bar := dockBounds(t, tt, locales.DockClose())
		tt.RightClickAt(ui.Point{X: dockBounds(t, tt, locales.DockResize()).X + 40, Y: bar.Y + bar.H/2})
		wb.terminal.Rev.Update(func(v uint64) uint64 { return v + 1 })
		tt.Advance(time.Second)
		if err := tt.Click(locales.CommonRename()); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		tt.Type(name)
		wb.terminal.Rev.Update(func(v uint64) uint64 { return v + 1 })
		tt.Frame()
		tt.Type("!")
		tt.Key(0, end)
		tt.Advance(time.Second)
	}
	rename("api server", ui.KeyEnter)
	if got := wb.terminal.PanesOf(sid); len(got) != 1 || got[0].ID != pane.ID || got[0].Title != "api server!" {
		t.Fatalf("panes = %+v，输入中途刷新标签不能丢字", got)
	}
	rename("other", ui.KeyEscape)
	if got := wb.terminal.PanesOf(sid)[0].Title; got != "api server!" {
		t.Fatalf("Esc 要放弃改名，got %q", got)
	}
}

func TestEndedBackgroundWorkKeepsTheNameBeingTyped(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	wb.openDock(dockTerminal)
	tt.Advance(time.Second)
	sid := wb.activeSessionID.Peek()
	wb.terminal.CloseTab(sid, wb.terminal.PanesOf(sid)[0].ID)
	pane, err := wb.terminal.OpenTab(sid, "", "job", "", true, true)
	if err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	t.Cleanup(func() { wb.terminal.CloseTab(sid, pane.ID) })
	bar := dockBounds(t, tt, locales.DockClose())
	tt.RightClickAt(ui.Point{X: dockBounds(t, tt, locales.DockResize()).X + 40, Y: bar.Y + bar.H/2})
	tt.Advance(time.Second)
	if err := tt.Click(locales.CommonRename()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Type("api")
	wb.board.Subagents.Running.Set(nil)
	tt.Frame()
	tt.Type(" server")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if got := wb.terminal.PanesOf(sid)[0].Title; got != "api server" {
		t.Fatalf("后台任务结束、界面变成首页时抢走了输入框的焦点，标签名成了 %q", got)
	}
}
