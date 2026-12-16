package sidebar

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestSyncStatusInboxExpandsWorkingShelfOnly(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())

	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.Prefs.SidebarMode = "inbox"
	hub.Prefs.SidebarWorkingShelf = true

	st.SyncStatus(hub)
	if !st.WorkingExpanded.Peek() {
		t.Fatal("entering inbox with working shelf on should expand working shelf")
	}
	if st.SettledExpanded.Peek() {
		t.Fatal("entering inbox should not expand archived shelf")
	}

	st.WorkingExpanded.Set(false)
	st.SyncStatus(hub)
	if st.WorkingExpanded.Peek() {
		t.Fatal("syncing status while already in inbox should not re-expand working shelf")
	}
	if st.SettledExpanded.Peek() {
		t.Fatal("syncing status while already in inbox should not expand archived shelf")
	}
}

func TestStartRenameAndRequestDelete(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())

	st := NewState()
	st.StartRename("s1", "Old name")
	if st.RenamingSessionID.Peek() != "s1" || st.RenameDraft.Peek() != "Old name" {
		t.Fatalf("rename state = %q/%q, want s1/Old name", st.RenamingSessionID.Peek(), st.RenameDraft.Peek())
	}

	st.RequestDeleteSession("s1")
	if st.PendingDeleteID.Peek() != "s1" || !st.DeleteConfirmOpen.Peek() {
		t.Fatalf("delete state = %q open=%v, want s1/true", st.PendingDeleteID.Peek(), st.DeleteConfirmOpen.Peek())
	}
}

func TestSyncStatusInboxWithoutWorkingShelfStaysCollapsed(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())

	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.Prefs.SidebarMode = "inbox"
	hub.Prefs.SidebarWorkingShelf = false

	st.SyncStatus(hub)
	if st.WorkingExpanded.Peek() {
		t.Fatal("entering inbox with working shelf off should not expand working shelf")
	}
	if st.SettledExpanded.Peek() {
		t.Fatal("entering inbox should not expand archived shelf")
	}
}

func TestRenameFlashOnlyOnSessionNameChange(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())

	st := NewState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.Sessions = []gateway.SessionMetadata{
		{ID: "s1", SessionName: "旧名字", Cwd: "/repo/piggy", UpdatedAt: 1000},
	}

	st.Rebuild(hub)
	if st.TitleFlashing("s1") {
		t.Fatal("first rebuild must not flash as a rename")
	}
	before := makeSessionRow(hub, hub.Sessions[0], false)

	hub.Sessions[0].SessionName = "新名字"
	st.Rebuild(hub)
	if !st.TitleFlashing("s1") {
		t.Fatal("renamed session should flash its title")
	}
	if got := st.TitleText("s1", ""); got != "新名字" {
		t.Fatalf("display title = %q, want 新名字", got)
	}
	after := makeSessionRow(hub, hub.Sessions[0], false)
	if before != after {
		t.Fatal("session row must stay stable across a rename so its title rolls")
	}

	hub.Sessions = append(hub.Sessions, gateway.SessionMetadata{
		ID: "s2", Cwd: "/repo/piggy", UpdatedAt: 900,
	})
	st.Rebuild(hub)
	if st.TitleFlashing("s2") {
		t.Fatal("new unnamed session must not flash")
	}

	hub.Cards = map[string]gateway.SessionCard{
		"s2": {ID: "s2", FirstMessage: "第一条消息"},
	}
	st.Rebuild(hub)
	if st.TitleFlashing("s2") {
		t.Fatal("first-message fallback change must not flash as a rename")
	}
}

func TestSnapshotRenameTriggersFlash(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())

	st := NewState()
	var hub *session.Hub
	hub = session.NewHub(nil, "", session.HubHooks{
		OnSessionsChange: func() { st.Rebuild(hub) },
	})
	hub.Sessions = []gateway.SessionMetadata{
		{ID: "s1", SessionName: "旧名字", Cwd: "/repo/piggy", UpdatedAt: 1000},
	}
	st.Rebuild(hub)
	if st.TitleFlashing("s1") {
		t.Fatal("initial rebuild must not flash")
	}

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID:       "s1",
		Name:     "插件生成的新名字",
		Phase:    "idle",
		Attached: true,
		Model:    gateway.ModelRef{Provider: "openai", ID: "gpt-5"},
		Revision: 2,
	})
	if !st.TitleFlashing("s1") {
		t.Fatal("snapshot name change from plugin should trigger flash")
	}
	if got := st.TitleText("s1", ""); got != "插件生成的新名字" {
		t.Fatalf("display title = %q, want 插件生成的新名字", got)
	}
}
