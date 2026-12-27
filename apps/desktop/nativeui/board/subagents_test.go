package board

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestSubagentItemsKeepArchivedApart(t *testing.T) {
	rows := []session.SubagentRow{
		{ID: "r", Group: session.SubagentRunning},
		{ID: "d1", Group: session.SubagentDone},
		{ID: "d2", Group: session.SubagentDone},
		{ID: "a", Group: session.SubagentArchived},
	}
	keys := func(items []subagentItem) []string {
		var out []string
		for _, it := range items {
			out = append(out, it.key())
		}
		return out
	}
	live := subagentItems(rows)
	if got := keys(live); !slices.Equal(got, []string{"group:1", "r", "group:2", "d1", "d2"}) {
		t.Fatalf("live = %v", got)
	}
	if got := live[2].IDs; !slices.Equal(got, []string{"d1", "d2"}) {
		t.Fatalf("archive all = %v", got)
	}
	if got := rowsInGroup(rows, session.SubagentArchived); len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("archived = %v", got)
	}
}
