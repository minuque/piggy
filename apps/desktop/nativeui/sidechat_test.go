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
		{ID: "k1", SessionName: "旧侧聊", SideChat: true, SideChatParentID: "s1", SideChatForkEntryID: "a1", UpdatedAt: 100},
		{ID: "k2", SessionName: "新侧聊", SideChat: true, SideChatParentID: "s1", SideChatForkEntryID: "a1", UpdatedAt: 150},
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

func TestSideChatInheritedNoticeAndOwnOlderPaging(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	wb.openSideChat("k1")
	wb.side.hub.ApplySessionHistory("k1", gateway.TranscriptPageResponse{
		Items: []gateway.TranscriptItem{
			{ID: "su2", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "侧聊追问"}}, Timestamp: 20},
			{ID: "sa2", Role: "assistant", Content: []gateway.ContentPart{{Type: "text", Text: "侧聊回答"}}, Timestamp: 21},
		},
		Start:   2,
		HasMore: true,
	})
	tt.Advance(time.Second)

	if _, ok := tt.Find(locales.HistoryLoadEarlier()); !ok {
		t.Fatal("long side chat with its own older turns must still offer Load earlier turns")
	}
	if _, ok := tt.Find(locales.SideChatInheritedContext("主会话")); ok {
		t.Fatal("inherited notice must wait until the side chat's own older turns are loaded")
	}

	wb.side.hub.ApplySessionHistory("k1", gateway.TranscriptPageResponse{
		Items: []gateway.TranscriptItem{
			{ID: "su1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "更早侧聊问"}}, Timestamp: 10},
			{ID: "sa1", Role: "assistant", Content: []gateway.ContentPart{{Type: "text", Text: "更早侧聊答"}}, Timestamp: 11},
			{ID: "su2", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "侧聊追问"}}, Timestamp: 20},
			{ID: "sa2", Role: "assistant", Content: []gateway.ContentPart{{Type: "text", Text: "侧聊回答"}}, Timestamp: 21},
		},
		Start:   0,
		HasMore: false,
	})
	tt.Advance(time.Second)

	if _, ok := tt.Find(locales.HistoryLoadEarlier()); ok {
		t.Fatal("Load earlier turns must disappear once side chat history reaches the fork point")
	}
	if _, ok := tt.Find(locales.SideChatInheritedContext("主会话")); !ok {
		t.Fatalf("missing inherited context notice %q", locales.SideChatInheritedContext("主会话"))
	}
}

func TestSideChatShowsContextUsageRing(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	wb.openSideChat("k1")
	wb.side.hub.ContextUsage = &gateway.ContextUsageEstimate{Used: 50000, Window: 200000}
	wb.side.contextView.Sync(wb.side.hub)
	tt.Advance(time.Second)

	want := locales.ContextUsageLabel("25%")
	if _, ok := tt.Find(want); !ok {
		t.Fatalf("missing side chat context ring %q", want)
	}
}

func TestSideChatSidebarOpenTreeTargetsSideHub(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	wb.hub.OpenTree("k1")
	tt.Advance(time.Second)
	if wb.currentDock() != dockSideChat || wb.side.hub.ActiveSessionID != "k1" || !wb.sessionTree.Open.Peek() {
		t.Fatalf("dock=%v side=%q treeOpen=%v", wb.currentDock(), wb.side.hub.ActiveSessionID, wb.sessionTree.Open.Peek())
	}
}
