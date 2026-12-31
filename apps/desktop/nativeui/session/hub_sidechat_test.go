package session

import (
	"context"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type sideChatClient struct {
	gateway.GatewayClient
	forked   chan string
	prompted chan string
}

func (c *sideChatClient) OnEvent(func(gateway.ServerEvent)) {}
func (c *sideChatClient) OnDisconnect(func(error))          {}

func (c *sideChatClient) CreateSideChat(_ context.Context, sessionID, _ string, model *gateway.ModelRef, thinking string) (*gateway.SessionSnapshot, *gateway.SessionMetadata, error) {
	c.forked <- sessionID + "|" + model.ID + "|" + thinking
	return &gateway.SessionSnapshot{ID: "side-new", Phase: "idle", Model: *model, ThinkingLevel: thinking, Attached: true},
		&gateway.SessionMetadata{ID: "side-new", SideChat: true, SideChatParentID: sessionID, UpdatedAt: 900}, nil
}

func (c *sideChatClient) Prompt(_ context.Context, sessionID, message, _, _ string) (*gateway.SessionSnapshot, error) {
	c.prompted <- sessionID + "|" + message
	return nil, nil
}

func (c *sideChatClient) WorkspaceCommands(context.Context, string, string) (*gateway.WorkspaceCommandsResponse, error) {
	return nil, nil
}

func (c *sideChatClient) ContextUsage(context.Context, string) (*gateway.ContextUsageEstimate, error) {
	return nil, nil
}

func (c *sideChatClient) TranscriptPage(context.Context, string, string, string) (*gateway.TranscriptPageResponse, error) {
	return nil, nil
}

func (c *sideChatClient) AttachSession(_ context.Context, id, _ string) (*gateway.SessionSnapshot, error) {
	return &gateway.SessionSnapshot{ID: id, Phase: "idle", Attached: true}, nil
}

func (c *sideChatClient) WatchSession(context.Context, string) error   { return nil }
func (c *sideChatClient) UnwatchSession(context.Context, string) error { return nil }
func (c *sideChatClient) DetachSession(context.Context, string) error  { return nil }

func sideChatHub(t *testing.T) (*Hub, *Hub, *sideChatClient, chan func()) {
	t.Helper()
	t.Setenv("PIGGY_HOME", t.TempDir())
	client := &sideChatClient{forked: make(chan string, 4), prompted: make(chan string, 4)}
	ui := make(chan func(), 64)
	main := NewHub(nil, `G:\work`, HubHooks{})
	main.Client = client
	main.Connected = true
	main.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", Cwd: `G:\work`, UpdatedAt: 100},
		{ID: "s2", Cwd: `G:\work`, UpdatedAt: 90},
		{ID: "old", SideChat: true, SideChatParentID: "s1", UpdatedAt: 10},
		{ID: "recent", SideChat: true, SideChatParentID: "s1", UpdatedAt: 20},
		{ID: "other", SideChat: true, SideChatParentID: "s2", UpdatedAt: 30},
	}})
	main.ActiveSessionID = "s1"
	main.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Cwd: `G:\work`, Phase: "idle", Model: gateway.ModelRef{Provider: "p", ID: "parent-model"}, ThinkingLevel: "high"})
	side := NewSideHub(main, HubHooks{RunUI: func(fn func()) { ui <- fn }})
	return main, side, client, ui
}

func TestSideChatsStayOutOfTopLevelSessions(t *testing.T) {
	main, _, _, _ := sideChatHub(t)
	for _, s := range main.AllSessions() {
		if s.SideChat {
			t.Fatalf("side chat %s listed as a session", s.ID)
		}
	}
	if list := main.SideChatsOf("s1"); len(list) != 2 || list[0].ID != "recent" {
		t.Fatalf("side chats = %#v", list)
	}
	main.SelectSession("old")
	if main.ActiveSessionID != "s1" {
		t.Fatal("a side chat must never become the main session")
	}
}

func TestSideChatTargetFollowsTheMostRecentlyUsed(t *testing.T) {
	main, side, _, _ := sideChatHub(t)
	if got := main.ResolveSideChat("s1", ""); got != "recent" {
		t.Fatalf("default = %q", got)
	}
	side.ShowSideChat("old")
	side.ShowSideChat("other")
	if got := main.ResolveSideChat("s1", ""); got != "old" {
		t.Fatalf("mru = %q", got)
	}
	if got := main.ResolveSideChat("s1", "other"); got != "old" {
		t.Fatalf("another session's side chat resolved as %q", got)
	}
	if got := main.ResolveSideChat("s1", NewSideChatTarget); !IsDraftSessionID(got) || main.SideParentID(got) != "s1" || DraftSessionCwd(got) != `G:\work` {
		t.Fatalf("new = %q", got)
	}
}

func TestSideChatForksOnlyOnFirstMessage(t *testing.T) {
	main, side, client, ui := sideChatHub(t)
	draft := main.ResolveSideChat("s1", NewSideChatTarget)
	side.ShowSideChat(draft)
	if model, thinking, ok := side.ActiveModel(); !ok || model.ID != "parent-model" || thinking != "high" {
		t.Fatalf("draft model = %v %q", model, thinking)
	}
	select {
	case call := <-client.forked:
		t.Fatalf("forked before sending: %s", call)
	default:
	}
	side.SubmitText("问一下")
	deadline := time.After(5 * time.Second)
	var forked, prompted string
	for prompted == "" {
		select {
		case fn := <-ui:
			fn()
		case forked = <-client.forked:
		case prompted = <-client.prompted:
		case <-deadline:
			t.Fatal("no prompt")
		}
	}
	for len(ui) > 0 {
		(<-ui)()
	}
	if forked == "" {
		forked = <-client.forked
	}
	if forked != "s1|parent-model|high" || prompted != "side-new|问一下" {
		t.Fatalf("fork %q prompt %q", forked, prompted)
	}
	if side.ActiveSessionID != "side-new" || main.ActiveSessionID != "s1" || main.ResolveSideChat("s1", "") != "side-new" {
		t.Fatalf("side %q main %q", side.ActiveSessionID, main.ActiveSessionID)
	}
}

type familyDeleteClient struct {
	*sideChatClient
	detached chan string
	attached chan string
	reply    *gateway.DeleteSessionsResponse
}

func (c *familyDeleteClient) DetachSession(_ context.Context, id string) error {
	c.detached <- id
	return nil
}

func (c *familyDeleteClient) AttachSession(_ context.Context, id, _ string) (*gateway.SessionSnapshot, error) {
	c.attached <- id
	return &gateway.SessionSnapshot{ID: id, Attached: true}, nil
}

func (c *familyDeleteClient) DeleteSessions(context.Context, []string, bool) (*gateway.DeleteSessionsResponse, error) {
	return c.reply, nil
}

func deleteParentWithOpenSideChat(t *testing.T, reply *gateway.DeleteSessionsResponse) (*Hub, *Hub, *familyDeleteClient) {
	t.Helper()
	main, side, base, _ := sideChatHub(t)
	client := &familyDeleteClient{sideChatClient: base, detached: make(chan string, 4), attached: make(chan string, 4), reply: reply}
	main.Client = client
	calls := make(chan func(), 64)
	main.Hooks.RunUI = func(fn func()) { calls <- fn }
	side.mirror()
	side.ShowSideChat("recent")
	side.Bucket("recent").Attached = true
	done := false
	main.DeleteSessions([]string{"s1"}, false, func(DeleteOutcome) { done = true })
	for !done {
		select {
		case fn := <-calls:
			fn()
		case <-time.After(2 * time.Second):
			t.Fatal("deletion never finished")
		}
	}
	if got := <-client.detached; got != "recent" {
		t.Fatalf("detached %q, an open side chat blocks deleting its parent until it is released", got)
	}
	return main, side, client
}

func TestDeletingParentForgetsItsSideChats(t *testing.T) {
	main, side, _ := deleteParentWithOpenSideChat(t, &gateway.DeleteSessionsResponse{Deleted: []string{"old", "recent", "s1"}})
	if len(main.SideChats) != 1 || main.SideChats[0].ID != "other" || main.HasRememberedSideChat("s1") {
		t.Fatalf("side chats = %+v, only those of the deleted parent may go", main.SideChats)
	}
	if side.ActiveSessionID != "" || side.PeekBucket("recent") != nil {
		t.Fatal("the side panel must not keep showing a deleted side chat")
	}
}

func TestFailedParentDeleteReattachesItsSideChat(t *testing.T) {
	main, _, client := deleteParentWithOpenSideChat(t, &gateway.DeleteSessionsResponse{Failed: []gateway.SessionFailure{{ID: "s1", Message: "busy"}}})
	select {
	case id := <-client.attached:
		if id != "recent" {
			t.Fatalf("reattached %q, want the side chat", id)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a kept side chat must stay connected")
	}
	if len(main.SideChats) != 3 {
		t.Fatalf("side chats = %+v, nothing was deleted", main.SideChats)
	}
}

func TestRunningSideChatBlocksDeletingItsParent(t *testing.T) {
	main, _, _, _ := sideChatHub(t)
	main.setRunningSince("recent", 1)
	if main.CanDeleteSession("s1") || !main.CanDeleteSession("s2") {
		t.Fatal("a parent cannot be deleted while its own side chat is running")
	}
	if main.CanDeleteSession("recent") {
		t.Fatal("a running side chat cannot be deleted")
	}
}

func TestDeletingSingleSideChatDetachesAndForgetsRemembered(t *testing.T) {
	main, side, base, _ := sideChatHub(t)
	client := &familyDeleteClient{
		sideChatClient: base,
		detached:       make(chan string, 4),
		attached:       make(chan string, 4),
		reply:          &gateway.DeleteSessionsResponse{Deleted: []string{"recent"}},
	}
	main.Client = client
	calls := make(chan func(), 64)
	main.Hooks.RunUI = func(fn func()) { calls <- fn }
	side.mirror()
	side.ShowSideChat("recent")
	side.Bucket("recent").Attached = true

	done := false
	main.DeleteSessions([]string{"recent"}, false, func(DeleteOutcome) { done = true })
	for !done {
		select {
		case fn := <-calls:
			fn()
		case <-time.After(2 * time.Second):
			t.Fatal("deletion never finished")
		}
	}
	if got := <-client.detached; got != "recent" {
		t.Fatalf("detached %q, want recent", got)
	}
	if main.IsSideChat("recent") || main.activeSideChat["s1"] == "recent" {
		t.Fatalf("recent should be removed from side chats and activeSideChat: %+v", main.SideChats)
	}
	if side.ActiveSessionID != "" || side.PeekBucket("recent") != nil {
		t.Fatalf("side hub should drop deleted side chat, active=%q", side.ActiveSessionID)
	}
}

type renameSideClient struct {
	*sideChatClient
	renamed chan string
}

func (c *renameSideClient) RenameSession(_ context.Context, id, name string) error {
	c.renamed <- id + "|" + name
	return nil
}

func TestRenamingSideChatUpdatesSideChatsAndSideHub(t *testing.T) {
	main, side, base, _ := sideChatHub(t)
	client := &renameSideClient{sideChatClient: base, renamed: make(chan string, 2)}
	main.Client = client
	calls := make(chan func(), 16)
	main.Hooks.RunUI = func(fn func()) { calls <- fn }
	side.mirror()
	side.ShowSideChat("recent")
	side.Transcript = &TranscriptState{Snapshot: gateway.SessionSnapshot{ID: "recent", Name: "旧名"}}
	side.Bucket("recent").Transcript = side.Transcript

	main.RenameSession("recent", "新侧聊名")
	if got := <-client.renamed; got != "recent|新侧聊名" {
		t.Fatalf("renamed = %q", got)
	}
	deadline := time.After(2 * time.Second)
	for {
		if meta, ok := main.SessionByID("recent"); ok && meta.SessionName == "新侧聊名" {
			break
		}
		select {
		case fn := <-calls:
			fn()
		case <-deadline:
			meta, ok := main.SessionByID("recent")
			t.Fatalf("side chat metadata = %+v, ok=%v", meta, ok)
		}
	}
	if side.Transcript.Snapshot.Name != "新侧聊名" {
		t.Fatalf("side transcript name = %q", side.Transcript.Snapshot.Name)
	}
}

func TestSideInheritedParentTitleCoversDraftsAndParentState(t *testing.T) {
	main, side, _, _ := sideChatHub(t)
	main.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", SessionName: "主会话", Cwd: `G:\work`, UpdatedAt: 100},
		{ID: "s2", SessionName: "空白主会话", Cwd: `G:\work`, UpdatedAt: 90},
		{ID: "k-forked", SideChat: true, SideChatParentID: "s1", SideChatForkEntryID: "a1", UpdatedAt: 50},
		{ID: "k-fresh", SideChat: true, SideChatParentID: "s2", UpdatedAt: 40},
	}})

	draft1 := main.SideDraftID("s1")
	if got := side.SideInheritedParentTitle(draft1); got != "主会话" {
		t.Fatalf("unloaded parent draft title = %q, want 主会话", got)
	}
	items := []gateway.TranscriptItem{
		{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "问"}}},
	}
	main.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: items, HasMore: false})
	if got := side.SideInheritedParentTitle(draft1); got != "" {
		t.Fatalf("parent without closed turn title = %q, want empty", got)
	}
	items = append(items, gateway.TranscriptItem{
		ID:         "a-tool",
		Role:       "assistant",
		StopReason: "toolUse",
		Content:    []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "read"}},
	})
	main.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: items, HasMore: false})
	if got := side.SideInheritedParentTitle(draft1); got != "" {
		t.Fatalf("parent with only tool call turn title = %q, want empty", got)
	}
	main.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: items, HasMore: true})
	if got := side.SideInheritedParentTitle(draft1); got != "主会话" {
		t.Fatalf("paged parent draft title = %q, want 主会话", got)
	}
	items = append(items, gateway.TranscriptItem{
		ID:         "a-done",
		Role:       "assistant",
		StopReason: "stop",
		Content:    []gateway.ContentPart{{Type: "text", Text: "答"}},
	})
	main.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: items, HasMore: false})
	if got := side.SideInheritedParentTitle(draft1); got != "主会话" {
		t.Fatalf("parent with closed turn draft title = %q, want 主会话", got)
	}
	main.ApplySessionHistory("s1", gateway.TranscriptPageResponse{Items: []gateway.TranscriptItem{
		{ID: "a-complete", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "完成"}}},
	}, HasMore: false})
	if got := side.SideInheritedParentTitle(draft1); got != "主会话" {
		t.Fatalf("parent with complete assistant item draft title = %q, want 主会话", got)
	}

	b2 := main.Bucket("s2")
	b2.HistoryReady = true
	if got := side.SideInheritedParentTitle(main.SideDraftID("s2")); got != "" {
		t.Fatalf("empty ready parent draft title = %q, want empty", got)
	}
	if got := side.SideInheritedParentTitle("k-forked"); got != "主会话" {
		t.Fatalf("forked side chat title = %q, want 主会话", got)
	}
	if got := side.SideInheritedParentTitle("k-fresh"); got != "" {
		t.Fatalf("fresh side chat title = %q, want empty", got)
	}
}
