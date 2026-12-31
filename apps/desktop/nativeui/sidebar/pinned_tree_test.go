package sidebar

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestPinnedSessionsKeepTheirForksAndChildren(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "root", SessionName: "置顶", Cwd: "/w/a", UpdatedAt: 5},
		{ID: "fork", SessionName: "分叉", Cwd: "/w/a", ParentSessionID: "root", UpdatedAt: 4},
		{ID: "own", SessionName: "自己置顶的分叉", Cwd: "/w/a", ParentSessionID: "root", UpdatedAt: 3},
		{ID: "other", SessionName: "别的", Cwd: "/w/a", UpdatedAt: 2},
		{ID: "side", SessionName: "侧聊", SideChat: true, SideChatParentID: "root", UpdatedAt: 1},
	}})
	st := NewState()
	st.PinnedIDs = []string{"root", "own"}
	st.Unfolded = []string{"root"}
	st.Rebuild(hub)
	var got []string
	for _, r := range st.Rows {
		switch {
		case r.Kind == "child":
			got = append(got, "child:"+r.ChildID)
		case r.Kind == "session":
			got = append(got, r.Session.ID)
		default:
			got = append(got, r.Kind)
		}
	}
	want := []string{"header", "root", "child:side", "fork", "own", "header", "other"}
	if !slices.Equal(got, want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	if !st.Rows[1].Pinned || !st.Rows[1].HasChildren || st.Rows[3].Pinned {
		t.Fatalf("pinned flags: %+v", st.Rows[1:4])
	}
	st.PinnedIDs = []string{"other", "root"}
	st.Rebuild(hub)
	if end := pinnedSectionEnd(st.Rows); end != slices.IndexFunc(st.Rows, isProjectHeader) && slices.ContainsFunc(st.Rows, isProjectHeader) {
		t.Fatalf("pinned section ends at %d, must include the last pinned session's children: %+v", end, st.Rows)
	}
}
