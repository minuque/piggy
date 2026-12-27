package sidebar

import (
	"testing"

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
