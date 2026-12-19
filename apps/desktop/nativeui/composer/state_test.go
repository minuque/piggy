package composer

import (
	"os"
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
