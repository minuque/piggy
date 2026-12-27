package board

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestSubagentItemsFoldArchived(t *testing.T) {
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
	folded := subagentItems(rows, false)
	if got := keys(folded); !slices.Equal(got, []string{"group:1", "r", "group:2", "d1", "d2", "group:3"}) {
		t.Fatalf("folded = %v", got)
	}
	if got := folded[2].IDs; !slices.Equal(got, []string{"d1", "d2"}) {
		t.Fatalf("archive all = %v", got)
	}
	if got := keys(subagentItems(rows, true)); got[len(got)-1] != "a" {
		t.Fatalf("open = %v", got)
	}
}
