package nativeui

import (
	"strings"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestBoardPanelTakesTheMainAreaAndGivesItBack(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.hub.Client = &dailyClient{}
	tt.Advance(time.Second)
	for _, other := range []struct {
		dock dockView
		open func()
	}{
		{dockBrowser, wb.toggleBrowser},
		{dockNone, func() { wb.daily.Show("") }},
		{dockNone, wb.closeDock},
	} {
		wb.openDock(dockBoard)
		tt.Advance(time.Second)
		if wb.currentDock() != dockBoard || wb.daily.Open.Peek() || wb.browser.Open.Peek() {
			t.Fatalf("dock = %v, want the board alone", wb.currentDock())
		}
		other.open()
		tt.Advance(time.Second)
		if wb.currentDock() != other.dock || wb.boardPanel.Open.Peek() {
			t.Fatalf("dock = %v, want %v", wb.currentDock(), other.dock)
		}
	}
	if run := wb.keyActions()["piggy.board.toggle"].run; !run() || !wb.boardPanel.Open.Peek() || !run() || wb.boardPanel.Open.Peek() {
		t.Fatal("the shortcut must toggle the board")
	}
}

func TestBoardEventReachesTheHeaderCount(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.syncHubState()
	wb.hub.HandleServerEvent(gateway.ServerEvent{Type: "session_board_updated", SessionID: wb.boardSession(), ElementCount: 3})
	tt.Advance(time.Second)
	if wb.boardPanel.Count.Peek() != 3 {
		t.Fatalf("count = %d", wb.boardPanel.Count.Peek())
	}
	wb.openDock(dockBoard)
	tt.Advance(time.Second)
	for _, label := range []string{locales.CommonExport(), locales.BoardClear()} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing %q", label)
		}
	}
}

func TestBoardActionsLiveInTheDockHeader(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.syncHubState()
	wb.openDock(dockBoard)
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.CommonExport()); ok || wb.boardPanel.HasActions() {
		t.Fatal("an empty board offers no actions")
	}
	wb.boardPanel.Count.Set(2)
	wb.boardPanel.Selected.Set(1)
	tt.Advance(time.Second)
	for _, label := range []string{locales.BoardCite(1), locales.CommonExport(), locales.BoardClear()} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing %q", label)
		}
	}
}

func TestSafeFileName(t *testing.T) {
	for in, want := range map[string]string{"a/b: \"c\"?": "a b c", " .. ": "board", "": "board", strings.Repeat("长", 80): strings.Repeat("长", 60)} {
		if got := safeFileName(in); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}
