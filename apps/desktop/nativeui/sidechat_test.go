package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func sideChatWorkbench(t *testing.T) (*Workbench, *ui.Tester) {
	t.Helper()
	wb, tt := notesWorkbench(t)
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200},
		{ID: "k1", SessionName: "旧侧聊", SideChat: true, SideChatParentID: "s1", UpdatedAt: 100},
		{ID: "k2", SessionName: "新侧聊", SideChat: true, SideChatParentID: "s1", UpdatedAt: 150},
	}})
	tt.Resize(1600, 800)
	tt.Advance(time.Second)
	return wb, tt
}

func TestAskSideAttachesTheReplyToTheSideComposerOnly(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	if err := tt.Click(locales.SideChatAsk()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if wb.currentDock() != dockSideChat || wb.side.hub.ActiveSessionID != "k2" || wb.hub.ActiveSessionID != "s1" {
		t.Fatalf("dock %v side %q main %q", wb.currentDock(), wb.side.hub.ActiveSessionID, wb.hub.ActiveSessionID)
	}
	_, chips := session.SplitDraftChips(wb.side.composer.Draft())
	if len(chips) != 1 || chips[0].(session.ReplyQuote).SessionID != "s1" {
		t.Fatalf("side draft = %q", wb.side.composer.Draft())
	}
	if got := wb.composer.Draft(); got != "" {
		t.Fatalf("main draft = %q", got)
	}
}

func TestQuoteJumpsRouteBySessionWithoutLeavingTheMainSession(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	wb.openQuote("k1", "x1", "内容")
	tt.Advance(time.Second)
	if wb.hub.ActiveSessionID != "s1" || wb.side.hub.ActiveSessionID != "k1" || wb.currentDock() != dockSideChat {
		t.Fatalf("main %q side %q dock %v", wb.hub.ActiveSessionID, wb.side.hub.ActiveSessionID, wb.currentDock())
	}
	wb.openQuote("s1", "a1", "再广播")
	tt.Advance(time.Second)
	if wb.hub.ActiveSessionID != "s1" || wb.side.hub.ActiveSessionID != "k1" {
		t.Fatalf("main %q side %q", wb.hub.ActiveSessionID, wb.side.hub.ActiveSessionID)
	}
}

func TestSideChatPanelTogglesAndRemembers(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	run := wb.keyActions()["piggy.sidechat.toggle"].run
	wb.openSideChat("k1")
	tt.Advance(time.Second)
	for _, name := range []string{locales.SideChatAddToChat(), locales.SideChatNew(), locales.DockClose()} {
		if _, ok := tt.Find(name); !ok {
			t.Fatalf("missing %q", name)
		}
	}
	if !run() || wb.currentDock() != dockNone {
		t.Fatal("toggle must close the panel")
	}
	tt.Advance(time.Second)
	if !run() || wb.currentDock() != dockSideChat || wb.side.hub.ActiveSessionID != "k1" {
		t.Fatalf("reopen: dock %v side %q", wb.currentDock(), wb.side.hub.ActiveSessionID)
	}
	tt.Advance(time.Second)
	if err := tt.Click(locales.SideChatNew()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !session.IsDraftSessionID(wb.side.hub.ActiveSessionID) || len(wb.hub.SideChatsOf("s1")) != 2 {
		t.Fatalf("new side chat = %q", wb.side.hub.ActiveSessionID)
	}
	wb.toggleDock(dockBoard)
	tt.Advance(time.Second)
	if wb.side.open.Peek() {
		t.Fatal("opening another panel must close the side chat")
	}
}
