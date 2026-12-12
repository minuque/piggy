package sidebar

import (
	"testing"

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
