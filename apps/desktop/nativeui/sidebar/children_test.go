package sidebar

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestArchivedSideChatLeavesTheTreeUnlessOpen(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.SideChats = []gateway.SessionMetadata{{ID: "side", SideChatParentID: "main"}}
	ids := func() []string {
		var out []string
		for _, row := range NewState().childRows(folderBuilder{hub: hub}, "main") {
			out = append(out, row.ChildID)
		}
		return out
	}
	if got := ids(); !slices.Contains(got, "side") {
		t.Fatalf("children = %v, a live side chat must be listed", got)
	}
	hub.Archives = map[string]int64{"side": 1}
	if got := ids(); slices.Contains(got, "side") {
		t.Fatalf("children = %v, an archived side chat must leave the tree like an archived subagent", got)
	}
	hub.ActiveSessionID = "side"
	if got := ids(); !slices.Contains(got, "side") {
		t.Fatalf("children = %v, the open side chat stays listed", got)
	}
}
