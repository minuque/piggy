package composer

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "piggy-composer-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("PIGGY_HOME", home)
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

func TestSessionMenuItemsSkipCurrentDraftsAndSubagents(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.Sessions = []gateway.SessionMetadata{
		{ID: "cur", SessionName: "当前会话", Cwd: "/w/piggy", UpdatedAt: 9},
		{ID: "a", SessionName: "登录修复", Cwd: "/w/piggy", UpdatedAt: 8},
		{ID: "b", SessionName: "发版记录", Cwd: "/w/site", UpdatedAt: 7},
		{ID: "sub", SessionName: "子代理", Cwd: "/w/piggy", UpdatedAt: 6},
	}
	hub.Subagents = []gateway.SessionMetadata{{ID: "sub", ParentSessionID: "a"}}
	hub.Drafts[session.DraftSessionPrefix+"1"] = gateway.SessionMetadata{ID: session.DraftSessionPrefix + "1", Cwd: "/w/piggy", UpdatedAt: 10}
	hub.ActiveSessionID = "cur"

	keys := func(items []MenuItem) []string {
		out := make([]string, len(items))
		for i, it := range items {
			out[i] = it.Key
		}
		return out
	}
	if got := keys(sessionMenuItems(hub, "")); len(got) != 2 || got[0] != "session:a" || got[1] != "session:b" {
		t.Fatalf("unexpected sessions %v", got)
	}
	if got := keys(sessionMenuItems(hub, "site")); len(got) != 1 || got[0] != "session:b" {
		t.Fatalf("project name should match, got %v", got)
	}
	if got := keys(sessionMenuItems(hub, "登录")); len(got) != 1 || got[0] != "session:a" {
		t.Fatalf("title should match, got %v", got)
	}
}

func TestGroupedSlashMenuSkipsHeadersAndSupportsSettingsSubmenu(t *testing.T) {
	hub := session.NewHub(nil, "/w/piggy", session.HubHooks{})
	hub.Connected = true
	hub.Models = []gateway.ModelMetadata{
		{Provider: "anthropic", ID: "claude-sonnet-4", Name: "Sonnet", Authenticated: true, Reasoning: true, SupportedThinkingLevels: []string{"low", "high"}},
	}
	hub.WorkspaceSkills = []gateway.ComposerCommand{{Name: "complex-review", Description: "review changes"}}
	hub.WorkspacePrompts = []gateway.ComposerCommand{{Name: "company-tone", Description: "rewrite tone"}}
	hub.ActiveSessionID = "s1"
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:            "s1",
		Name:          "main",
		Cwd:           "/w/piggy",
		Phase:         "idle",
		Attached:      true,
		Model:         gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
		ThinkingLevel: "high",
	})
	st := NewState()
	st.SyncHub(nil, hub)
	st.UpdateTrigger(hub, "/", 1)

	items := st.MenuItems.Peek()
	if !slices.ContainsFunc(items, func(it MenuItem) bool { return it.Key == "hdr:settings" }) {
		t.Fatalf("expected settings group header in %+v", items)
	}
	if !slices.ContainsFunc(items, func(it MenuItem) bool { return it.Key == "setting:effort" }) {
		t.Fatalf("expected /effort in settings group")
	}
	if it, ok := st.ChosenMenuItem(); !ok || it.Header {
		t.Fatalf("initial selection must be non-header, got %+v ok=%v", it, ok)
	}
	for range len(items) + 2 {
		st.StepMenu(1)
		if it, ok := st.ChosenMenuItem(); !ok || it.Header {
			t.Fatalf("StepMenu landed on header: %+v ok=%v", it, ok)
		}
	}

	st.OpenMenuSub(hub, "effort")
	if st.MenuSub.Peek() != "effort" {
		t.Fatalf("expected effort submenu")
	}
	if it, ok := st.ChosenMenuItem(); !ok || it.Effort != "high" {
		t.Fatalf("submenu should preselect current effort high, got %+v", it)
	}
	if !st.ExitMenuSub(hub) || st.MenuSub.Peek() != "" {
		t.Fatalf("ExitMenuSub should return to slash menu")
	}
	if !slices.ContainsFunc(st.MenuItems.Peek(), func(it MenuItem) bool { return it.Key == "setting:model" }) {
		t.Fatalf("slash menu should be restored after ExitMenuSub")
	}

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "main",
		Cwd:      "/w/piggy",
		Phase:    "idle",
		Attached: true,
		Readonly: true,
		Model:    gateway.ModelRef{Provider: "anthropic", ID: "claude-sonnet-4"},
	})
	st.SyncHub(nil, hub)
	st.UpdateTrigger(hub, "/", 1)
	if slices.ContainsFunc(st.MenuItems.Peek(), func(it MenuItem) bool { return it.Key == "hdr:settings" }) {
		t.Fatalf("settings group must be hidden in readonly sessions")
	}
}

func TestBranchDisplayAndLookup(t *testing.T) {
	if got := branchDisplay(gateway.WorkspaceGit{Branch: "5a3f40b1234567", Detached: true}); got != "5a3f40b" {
		t.Fatalf("detached short hash = %q, want 5a3f40b", got)
	}
	if got := branchDisplay(gateway.WorkspaceGit{Branch: "main"}); got != "main" {
		t.Fatalf("branchDisplay = %q, want main", got)
	}
	m := map[string]gateway.WorkspaceGit{`G:/AICode/piggy`: {Branch: "feat", Worktree: true}}
	if g, ok := lookupWorkspaceGit(m, `G:\AICode\piggy`); !ok || g.Branch != "feat" || !g.Worktree {
		t.Fatalf("lookupWorkspaceGit missed normalized path: %+v ok=%v", g, ok)
	}
}

func TestStripShellPrefix(t *testing.T) {
	if rest, double, ok := stripShellPrefix("!git status"); !ok || double || rest != "git status" {
		t.Fatalf("single bang got (%q, %v, %v)", rest, double, ok)
	}
	if rest, double, ok := stripShellPrefix("!!git status"); !ok || !double || rest != "git status" {
		t.Fatalf("double bang got (%q, %v, %v)", rest, double, ok)
	}
	if rest, double, ok := stripShellPrefix("！！ls"); !ok || !double || rest != "ls" {
		t.Fatalf("full-width double bang got (%q, %v, %v)", rest, double, ok)
	}
	if _, _, ok := stripShellPrefix("hello"); ok {
		t.Fatalf("plain text should not match shell prefix")
	}
}

type failingAbortClient struct {
	gateway.GatewayClient
	err  error
	done chan struct{}
}

func (c *failingAbortClient) Abort(_ context.Context, _, _ string) (*gateway.SessionSnapshot, *gateway.RestoredDraft, error) {
	defer close(c.done)
	return nil, nil, c.err
}

func TestRequestStopRestoresOnErrorAndClearsWhenIdle(t *testing.T) {
	done := make(chan struct{})
	cli := &failingAbortClient{err: errors.New("boom"), done: done}
	hub := session.NewHub(nil, "/w/piggy", session.HubHooks{
		RunUI: func(fn func()) { fn() },
	})
	hub.Client = cli
	hub.Connected = true
	hub.ActiveSessionID = "s1"
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Cwd: "/w/piggy", Phase: "turn", Attached: true})
	st := NewState()
	st.SyncHub(nil, hub)

	st.RequestStop(hub)
	<-done
	if st.StoppingSig.Peek() {
		t.Fatal("StoppingSig must clear when abort request fails")
	}

	st.stopSeq++
	st.stopSessionID = "s1"
	st.StoppingSig.Set(true)
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Cwd: "/w/piggy", Phase: "idle", Attached: true})
	st.SyncHub(nil, hub)
	if st.StoppingSig.Peek() {
		t.Fatal("StoppingSig must clear when turn ends")
	}
}

func TestEditingQueueIndexCountsFollowUps(t *testing.T) {
	hub := session.NewHub(nil, "/w/piggy", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Cwd:      "/w/piggy",
		Phase:    "turn",
		Attached: true,
		Queue: []gateway.QueuedMessage{
			{ID: "st1", Kind: "steer", Text: "steer"},
			{ID: "q1", Kind: "follow_up", Text: "first"},
			{ID: "q2", Kind: "follow_up", Text: "second"},
		},
	})
	hub.BeginQueueEdit("q2")
	if got := editingQueueIndex(hub); got != 2 {
		t.Fatalf("editingQueueIndex = %d, want 2", got)
	}
}

func TestMatchTextParts(t *testing.T) {
	before, match, after, ok := matchTextParts("compact", "comp")
	if !ok || before != "" || match != "comp" || after != "act" {
		t.Fatalf("unexpected parts: %q %q %q %v", before, match, after, ok)
	}
	if _, _, _, ok := matchTextParts("compact", "xyz"); ok {
		t.Fatal("expected no match")
	}
}
