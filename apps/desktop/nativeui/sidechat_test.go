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

func TestNewSideChatShowsInheritedNoticeAndTracksLifecycle(t *testing.T) {
	wb, tt := notesWorkbench(t)
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200},
		{ID: "s2", SessionName: "第二会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 150},
	}})
	tt.Resize(1600, 800)
	wb.openSideChat(session.NewSideChatTarget)
	tt.Advance(time.Second)

	want := locales.SideChatInheritedContext("主会话")
	if _, ok := tt.Find(want); !ok {
		t.Fatalf("blank new side chat missing inherited notice %q", want)
	}
	rows := wb.side.transcript.ActivePane().RowsSig.Peek()
	if len(rows) != 1 || rows[0].Role != "side-context" {
		t.Fatalf("blank draft rows = %+v", rows)
	}
	leadSlot := rows[0]

	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "主会话新名",
		Cwd:      `G:\AICode\piggy`,
		Phase:    "idle",
		Attached: true,
		Revision: 3,
	})
	tt.Advance(time.Second)
	wantRenamed := locales.SideChatInheritedContext("主会话新名")
	if _, ok := tt.Find(wantRenamed); !ok {
		t.Fatalf("renamed parent notice missing %q", wantRenamed)
	}

	wb.side.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: wb.side.hub.ActiveSessionID,
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "追问"}}, Timestamp: 10},
		},
	})
	wb.side.transcript.SyncRows(wb.side.hub)
	tt.Advance(time.Second)
	afterSend := wb.side.transcript.ActivePane().RowsSig.Peek()
	if len(afterSend) != 2 || afterSend[0] != leadSlot || afterSend[1].Role != "user" {
		t.Fatalf("expected reused side-context slot with 1 user row, got %+v", afterSend)
	}

	wb.hub.SelectSession("s2")
	tt.Advance(time.Second)
	if wb.currentDock() != dockNone {
		t.Fatalf("the side chat belongs to the session it was opened in, got dock %v", wb.currentDock())
	}
	wb.openSideChat("")
	tt.Advance(time.Second)
	wantOther := locales.SideChatInheritedContext("第二会话")
	if _, ok := tt.Find(wantOther); !ok {
		t.Fatalf("switched parent notice missing %q", wantOther)
	}
}

func TestSavedSideChatNoticeWaitsUntilHistoryReady(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	wb.openSideChat("k1")
	tt.Advance(time.Second)
	want := locales.SideChatInheritedContext("主会话")
	if _, ok := tt.Find(want); ok {
		t.Fatalf("loading saved side chat should not show inherited notice early: %q", want)
	}
	wb.side.hub.ApplySessionHistory("k1", gateway.TranscriptPageResponse{
		Items:   nil,
		Start:   0,
		HasMore: false,
	})
	tt.Advance(time.Second)
	if _, ok := tt.Find(want); !ok {
		t.Fatalf("empty ready saved side chat missing inherited notice %q", want)
	}
}

func TestDraftSideChatWaitsForParentClosedTurn(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "新会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "新会话",
		Cwd:      `G:\AICode\piggy`,
		Phase:    "idle",
		Attached: true,
		Revision: 1,
	})
	b := wb.hub.Bucket("s1")
	b.HistoryReady = true
	b.HasMore = false
	tt := ui.NewTester(wb.View, 1600, 800)
	defer tt.Close()
	wb.openSideChat(session.NewSideChatTarget)
	tt.Advance(time.Second)
	want := locales.SideChatInheritedContext("新会话")
	if _, ok := tt.Find(want); ok {
		t.Fatalf("draft side chat under empty parent should not show %q", want)
	}
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "新会话",
		Cwd:      `G:\AICode\piggy`,
		Phase:    "idle",
		Attached: true,
		Revision: 2,
		Transcript: []gateway.TranscriptItem{
			{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "你好"}}, Timestamp: 1},
			{ID: "a1", Role: "assistant", StopReason: "stop", Content: []gateway.ContentPart{{Type: "text", Text: "你好！"}}, Timestamp: 2},
		},
	})
	tt.Advance(time.Second)
	if _, ok := tt.Find(want); !ok {
		t.Fatalf("draft side chat should show %q after parent finishes first turn", want)
	}
}
