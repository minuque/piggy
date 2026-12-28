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
