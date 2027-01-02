package sidebar

import (
	"reflect"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestSyncStatusExpandsWorkingShelfOnlyOnEnteringInbox(t *testing.T) {
	for _, shelf := range []bool{true, false} {
		t.Setenv("PIGGY_HOME", t.TempDir())
		st := NewState()
		hub := session.NewHub(nil, "", session.HubHooks{})
		hub.Prefs.SidebarMode = "inbox"
		hub.Prefs.SidebarWorkingShelf = shelf

		st.SyncStatus(hub)
		if st.WorkingExpanded.Peek() != shelf || st.SettledExpanded.Peek() {
			t.Fatalf("shelf %v: working=%v settled=%v", shelf, st.WorkingExpanded.Peek(), st.SettledExpanded.Peek())
		}

		st.WorkingExpanded.Set(false)
		st.SyncStatus(hub)
		if st.WorkingExpanded.Peek() {
			t.Fatalf("shelf %v: syncing inside inbox re-expanded the shelf", shelf)
		}
	}
}

func TestSubagentRowsStayTheSameWhileRunning(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "", session.HubHooks{})
	st := NewState()
	sub := func(id string, step int64) gateway.SessionMetadata {
		return gateway.SessionMetadata{
			ID: id, ParentSessionID: "main", Subagent: true, SessionName: id, Cwd: "/w/alpha", UpdatedAt: step,
			SubagentInfo: &gateway.SubagentInfo{Name: id, Progress: &gateway.RunProgress{Steps: []gateway.RunProgressStep{{Tool: "read", At: step}}}},
		}
	}
	rebuild := func(step int64, running map[string]int64, subs ...string) []RowItem {
		sessions := []gateway.SessionMetadata{{ID: "main", SessionName: "主会话", Cwd: "/w/alpha", UpdatedAt: step}}
		for _, id := range subs {
			sessions = append(sessions, sub(id, step))
		}
		hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions, RunningSessions: running})
		hub.ActiveSessionID = "main"
		st.Rebuild(hub)
		return st.Rows
	}
	before := rebuild(1, map[string]int64{"main": 1, "a": 1}, "a")
	if !st.treeTails.Peek()["a"] {
		t.Fatal("the only child must end the branch")
	}
	if got := rebuild(2, map[string]int64{"main": 1, "a": 1}, "a"); !reflect.DeepEqual(before, got) {
		t.Fatalf("进度变化不能改动行数据，否则列表会重建整行并重放淡入，辅助线跟着闪：\n%+v\n%+v", before, got)
	}
	got := rebuild(3, map[string]int64{"main": 1, "b": 1}, "a", "b")
	if !reflect.DeepEqual(before[len(before)-1], got[len(got)-2]) {
		t.Fatal("运行结束或多出兄弟行时，原有子代理行不能重建")
	}
	if tails := st.treeTails.Peek(); tails["a"] || !tails["b"] {
		t.Fatalf("branch must now end at b, got %v", tails)
	}
}

func TestSideChatUsesMessagesIcon(t *testing.T) {
	if got := childIcon(ChildSideChat); got != "messages" {
		t.Fatalf("childIcon(ChildSideChat) = %q, want messages", got)
	}
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", SessionName: "主会话", Cwd: "/w/alpha", UpdatedAt: 20},
		{ID: "k1", SessionName: "侧聊", SideChat: true, SideChatParentID: "s1", UpdatedAt: 10},
	}})
	groups := inboxBadgeGroups(st, hub, Actions{}, "s1")
	if len(groups) != 1 || groups[0].kind != ChildSideChat || groups[0].icon != "messages" {
		t.Fatalf("side badge group = %+v, want messages icon", groups)
	}
}

func TestFoldedFolderKeepsActiveSessionForkWithTreeTail(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	st := NewState()
	sessions := make([]gateway.SessionMetadata, 0, folderPreviewLimit+3)
	for i := range folderPreviewLimit {
		id := string(rune('a' + i))
		sessions = append(sessions, gateway.SessionMetadata{ID: id, SessionName: id, Cwd: "/w/alpha", UpdatedAt: int64(100 - i)})
	}
	sessions = append(sessions,
		gateway.SessionMetadata{ID: "parent", SessionName: "parent", Cwd: "/w/alpha", UpdatedAt: 10},
		gateway.SessionMetadata{ID: "fork", SessionName: "fork", Cwd: "/w/alpha", ParentSessionID: "parent", UpdatedAt: 9},
		gateway.SessionMetadata{ID: "sub", SessionName: "sub", Cwd: "/w/alpha", ParentSessionID: "parent", Subagent: true, UpdatedAt: 8},
	)
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: sessions})
	hub.ActiveSessionID = "parent"
	st.Rebuild(hub)

	var seenSub, seenFork, seenMore bool
	for _, r := range st.Rows {
		switch r.Key() {
		case "sub":
			seenSub = true
		case "fork":
			seenFork = true
		}
		if r.Kind == "more" {
			seenMore = true
		}
	}
	if !seenSub || !seenFork {
		t.Fatalf("expected active session's subagent and fork both visible, got seenSub=%v seenFork=%v rows=%+v", seenSub, seenFork, st.Rows)
	}
	if seenMore {
		t.Fatalf("expected no hidden sessions when only active parent+fork+sub sit past preview limit, rows=%+v", st.Rows)
	}
	if !st.treeTails.Peek()["fork"] {
		t.Fatalf("expected fork to be marked as tree tail, got %v", st.treeTails.Peek())
	}
}
