package nativeui

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func newDockWorkbench(t *testing.T, width float32) (*Workbench, *ui.Tester) {
	t.Helper()
	wb, tt := newDropWorkbench(t)
	tt.Close()
	tt = ui.NewTester(wb.View, width, 720)
	t.Cleanup(tt.Close)
	wb.hub.Client = nil
	wb.syncHubState()
	tt.Advance(time.Second)
	return wb, tt
}

func dockBounds(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	node, ok := tt.Find(name)
	if !ok {
		t.Fatalf("missing %q", name)
	}
	return node
}

func TestDockTogglesOnePanelAtATime(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	for _, v := range []dockView{dockFiles, dockTerminal, dockBrowser, dockBoard} {
		wb.toggleDock(v)
		tt.Advance(time.Second)
		if wb.currentDock() != v {
			t.Fatalf("dock = %v, want %v", wb.currentDock(), v)
		}
		open := 0
		for _, on := range []bool{wb.workspace.Open.Peek(), wb.terminal.Open.Peek(), wb.browser.Open.Peek(), wb.boardPanel.Open.Peek()} {
			if on {
				open++
			}
		}
		if open != 1 {
			t.Fatalf("%v: %d panels open", v, open)
		}
	}
	wb.toggleDock(dockBoard)
	tt.Advance(time.Second)
	if wb.currentDock() != dockNone {
		t.Fatalf("dock = %v, want closed", wb.currentDock())
	}
	if _, ok := tt.Find(locales.DockClose()); ok {
		t.Fatal("a closed dock must not keep its header")
	}
}

func TestDockExpandsAndRestores(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	wb.toggleDock(dockFiles)
	tt.Advance(time.Second)
	if _, ok := tt.Find("消息输入框"); !ok {
		t.Fatal("the chat must stay beside the dock")
	}
	if err := tt.Click(locales.DockExpand()); err != nil {
		t.Fatal(err)
	}
	before := dockBounds(t, tt, "消息输入框")
	tt.Advance(80 * time.Millisecond)
	if during, ok := tt.Find("消息输入框"); ok && during.W != before.W {
		t.Fatalf("left chat reflowed during expand: before=%v during=%v", before.W, during.W)
	}
	tt.Advance(time.Second)
	if _, ok := tt.Find("消息输入框"); ok || !wb.dockFull() {
		t.Fatal("expanding must hide the chat")
	}
	if err := tt.Click(locales.DockRestore()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.Find("消息输入框"); !ok || wb.dockFull() {
		t.Fatal("restoring must bring the chat back")
	}
	wb.dock.full.Set(true)
	tt.Advance(time.Second)
	if err := tt.Click(locales.DockClose()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if wb.currentDock() != dockNone || wb.dock.full.Peek() {
		t.Fatal("closing must drop the full screen state")
	}
}

func TestDockFillsANarrowCard(t *testing.T) {
	wb, tt := newDockWorkbench(t, 960)
	if _, ok := tt.Find("消息输入框"); !ok {
		t.Fatal("a closed dock leaves the chat")
	}
	if !wb.sidebar.Open.Peek() {
		t.Fatal("sidebar should start open at 960 without dock")
	}
	wb.toggleDock(dockFiles)
	tt.Advance(time.Second)
	if wb.sidebar.Open.Peek() {
		t.Fatal("sidebar should auto fold when dock opens below 1040")
	}
	if wb.dockFull() {
		t.Fatal("folding sidebar should keep split mode at 960")
	}
	tt.Resize(720, 720)
	tt.Advance(time.Second)
	if !wb.dockNarrow() || !wb.dockFull() {
		t.Fatalf("card width %v must fill with the dock", wb.dock.cardW.Peek())
	}
	for _, name := range []string{"消息输入框", locales.DockExpand(), locales.DockResize()} {
		if _, ok := tt.Find(name); ok {
			t.Fatalf("narrow dock still shows %q", name)
		}
	}
	tt.Resize(1400, 720)
	tt.Advance(time.Second)
	if wb.dockFull() {
		t.Fatal("widening must split again")
	}
	if !wb.sidebar.Open.Peek() {
		t.Fatal("widening must restore auto-folded sidebar")
	}
	if _, ok := tt.Find("消息输入框"); !ok {
		t.Fatal("the chat did not come back")
	}
}

const dockSlack = 16

func TestDockWidthStaysWithinLimits(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	wb.toggleDock(dockFiles)
	tt.Advance(time.Second)
	for _, share := range []float32{1, 99} {
		wb.dock.share.Set(share)
		tt.Advance(time.Second)
		card := wb.dock.cardW.Peek()
		divider := dockBounds(t, tt, locales.DockResize())
		main := dockBounds(t, tt, "消息输入框")
		width := dockBounds(t, tt, locales.DockClose())
		if main.W <= 0 || width.X <= divider.X {
			t.Fatalf("share %v: layout collapsed", share)
		}
		dock := width.X + width.W - divider.X
		if dock < dockMinWidth-dockSlack || card-dock < dockMainMinWidth-dockSlack {
			t.Fatalf("share %v: dock %v of %v", share, dock, card)
		}
	}
}

func TestCitingFromTheDockKeepsItOpen(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	cites := map[dockView]func(){
		dockFiles:    func() { wb.workspaceActions().CiteFile("a.go") },
		dockTerminal: func() { wb.terminal.Actions.OnCiteTerminal("s1", "t1", "终端", "输出", kit.CiteDest{}) },
		dockBrowser: func() {
			wb.browser.Actions.OnCiteElement("s1", "b1", "https://example.com", "#a", "链接", kit.CiteDest{})
		},
		dockBoard: func() { wb.boardPanel.Actions.Cite("s1", "框", "内容", kit.CiteDest{}) },
	}
	for v, cite := range cites {
		wb.openDock(v)
		tt.Advance(time.Second)
		wb.dock.full.Set(true)
		tt.Advance(time.Second)
		cite()
		tt.Advance(time.Second)
		if wb.currentDock() != v || !wb.dockFull() {
			t.Fatalf("cite from %v: dock %v full %v", v, wb.currentDock(), wb.dockFull())
		}
	}
}

func TestRetiredViewBindingsAreIgnored(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	wb.hub.Keybindings.Bindings = []gateway.Keybinding{
		{ID: "piggy.view.chat", Key: "ctrl+1"},
		{ID: "piggy.view.previous", Key: "ctrl+left"},
		{ID: "piggy.view.next", Key: "ctrl+right"},
		{ID: "piggy.view.files", Key: "ctrl+2"},
	}
	wb.keybindingsSig.Set(keybindingsSignature(wb.hub.Keybindings))
	tt.Advance(time.Second)
	for _, id := range []string{"piggy.view.chat", "piggy.view.previous", "piggy.view.next"} {
		if _, ok := wb.keyActions()[id]; ok {
			t.Fatalf("%s must be gone", id)
		}
	}
	run := wb.keyActions()["piggy.view.files"].run
	if !run() || wb.currentDock() != dockFiles || !run() || wb.currentDock() != dockNone {
		t.Fatal("the files shortcut must toggle the dock")
	}
}

func TestFileTabsReorderInHalfWidthDock(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1200)
	wb.header.CwdPath.Set(dropCwd)
	wb.workspace.Cwd.Set(dropCwd)
	wb.openDock(dockFiles)
	wb.workspace.OpenFiles.Set([]string{"a.go", "b.go", "c.go", "d.go"})
	wb.workspace.FileSelectedPath.Set("a.go")
	tt.Advance(time.Second)
	if wb.workspace.TreeOpen.Peek() {
		t.Fatal("half-width files dock should auto fold tree rail")
	}
	from, to := dockBounds(t, tt, "a.go"), dockBounds(t, tt, "b.go")
	if from.W <= 0 || to.W <= 0 {
		t.Fatalf("tab bounds collapsed: from=%v to=%v", from, to)
	}
	tt.Drag(ui.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}, ui.Point{X: to.X + to.W - 2, Y: to.Y + to.H/2})
	tt.Advance(time.Second)
	if wb.dockFull() || !slices.Equal(wb.workspace.OpenFiles.Peek(), []string{"b.go", "a.go", "c.go", "d.go"}) {
		t.Fatalf("tabs = %v", wb.workspace.OpenFiles.Peek())
	}
}

func TestDockOpensWithSmoothSlide(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	wb.toggleDock(dockFiles)
	tt.Advance(40 * time.Millisecond)
	mid := dockBounds(t, tt, locales.SidebarCollapse())
	tt.Advance(time.Second)
	after := dockBounds(t, tt, locales.SidebarCollapse())
	if !(mid.X > after.X+10) {
		t.Fatalf("expected dock to slide in from right: mid.X=%v after.X=%v", mid.X, after.X)
	}
}

func TestPanelTabsShareTheDockHeader(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1400)
	for dock, add := range map[dockView]string{dockBrowser: locales.BrowserNew(), dockTerminal: locales.TerminalNew()} {
		wb.openDock(dock)
		tt.Advance(time.Second)
		plus := dockBounds(t, tt, add)
		closeBtn := dockBounds(t, tt, locales.DockClose())
		if mid := plus.Y + plus.H/2; mid < closeBtn.Y || mid > closeBtn.Y+closeBtn.H {
			t.Fatalf("%s 要和面板按钮同一行：plus=%v close=%v", add, plus, closeBtn)
		}
	}
}
