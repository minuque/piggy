package sidebar

import (
	"fmt"
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestRowStatesMatchTheHub(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "", session.HubHooks{})
	metas := make([]gateway.SessionMetadata, 0, 12)
	for i := range 12 {
		metas = append(metas, gateway.SessionMetadata{
			ID: fmt.Sprintf("s%d", i), Cwd: "/repo/piggy", UpdatedAt: int64(100 - i), AwaitingAnswer: i%4 == 0,
		})
	}
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: metas})
	hub.Finished = map[string]string{"s1": "complete", "s2": "complete", "s3": "error"}
	hub.Bucket("s5").Draft = "unsent"
	hub.Bucket("s6")
	for _, sess := range hub.Sessions {
		row := makeSessionRow(hub, sess, false)
		if want := hub.SessionState(sess.ID); row.State != want {
			t.Errorf("%s: state %q, want %q", sess.ID, row.State, want)
		}
		if want := hub.IsSessionAwaitingAnswer(sess.ID); row.Awaiting != want {
			t.Errorf("%s: awaiting %v, want %v", sess.ID, row.Awaiting, want)
		}
	}
}

func TestSessionSearchAgreesWithTheHub(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", SessionName: "Fix Login", Cwd: "/repo/Piggy", UpdatedAt: 3},
		{ID: "s2", SessionName: "修复登录", Cwd: "/repo/other", UpdatedAt: 2},
		{ID: "s3", Ephemeral: true, ProjectCwd: "/repo/piggy", Cwd: "/tmp/tree", UpdatedAt: 1},
	}})
	entries := sessionEntries(NewState(), hub, nil)
	for _, q := range []string{"", " fix ", "PIGGY", "登录", "tree", "repo", "none"} {
		var got, want []string
		for _, it := range matchSessions(entries, q) {
			got = append(got, it.ID)
		}
		for _, sess := range hub.SearchSessions(q) {
			want = append(want, sess.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", q, got, want)
		}
	}
}

func TestNoProjectHeaderPinAndReorder(t *testing.T) {
	rows := []RowItem{
		{Kind: "header", Label: "alpha", Cwd: "/w/alpha", Project: true, Pinned: true},
		{Kind: "header", Label: "beta", Cwd: "/w/beta", Project: true, Pinned: true},
		{Kind: "header", Label: session.ProjectName(""), Cwd: "", Project: true, Pinned: false},
	}

	drop, ok := planProjectDrop(rows, 2, 1)
	if !ok {
		t.Fatal("dragging the chat group header into pinned projects must pin it")
	}
	got := placeKey([]string{"/w/alpha", "/w/beta"}, "", drop, sameProject)
	if want := []string{"/w/alpha", "", "/w/beta"}; !slices.Equal(got, want) {
		t.Fatalf("pin between projects = %v, want %v", got, want)
	}

	pinnedRows := []RowItem{
		{Kind: "header", Label: session.ProjectName(""), Cwd: "", Project: true, Pinned: true},
		{Kind: "header", Label: "alpha", Cwd: "/w/alpha", Project: true, Pinned: true},
		{Kind: "header", Label: "beta", Cwd: "/w/beta", Project: true, Pinned: false},
	}
	drop, ok = planProjectDrop(pinnedRows, 1, 0)
	if !ok {
		t.Fatal("dragging alpha before pinned chat header must reorder")
	}
	got = placeKey([]string{"", "/w/alpha"}, "/w/alpha", drop, sameProject)
	if want := []string{"/w/alpha", ""}; !slices.Equal(got, want) {
		t.Fatalf("drag before empty-cwd pin = %v, want %v", got, want)
	}

	drop, ok = planProjectDrop(pinnedRows, 0, 3)
	if !ok {
		t.Fatal("dragging pinned chat header past pinned section must unpin it")
	}
	got = placeKey([]string{"", "/w/alpha"}, "", drop, sameProject)
	if want := []string{"/w/alpha"}; !slices.Equal(got, want) {
		t.Fatalf("unpin empty-cwd = %v, want %v", got, want)
	}
}

func TestWithNoProjectItemOrdering(t *testing.T) {
	base := []session.ProjectItem{
		{Name: "alpha", Cwd: "/w/alpha"},
		{Name: "beta", Cwd: "/w/beta"},
		{Name: "gamma", Cwd: "/w/gamma"},
	}

	unpinned := session.WithNoProjectItem(base, gateway.UserPreferences{PinnedProjects: []string{"/w/alpha", "/w/beta"}})
	if unpinned[0].Cwd != "" {
		t.Fatalf("unpinned chat must stay first after All projects, got %+v", unpinned)
	}

	pinnedMid := session.WithNoProjectItem(base, gateway.UserPreferences{PinnedProjects: []string{"/w/alpha", "", "/w/beta"}})
	if pinnedMid[0].Cwd != "/w/alpha" || pinnedMid[1].Cwd != "" || pinnedMid[2].Cwd != "/w/beta" {
		t.Fatalf("pinned chat must follow pinnedProjects order, got %+v", pinnedMid)
	}
}
