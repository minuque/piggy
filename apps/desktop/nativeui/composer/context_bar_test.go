package composer

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestContextFreedPrefersMeasuredDiff(t *testing.T) {
	u := &gateway.ContextUsageEstimate{
		Used:           20_000,
		LastCompaction: &gateway.ContextCompaction{TokensBefore: 500_000},
		Previous: &gateway.ContextPrevious{
			Reasons: []string{"compaction"},
			Delta:   gateway.ContextUsageSegments{Conversation: -470_000, ToolResults: -12_000, Summary: 6_000},
		},
	}
	if got := contextFreed(u); got != 476_000 {
		t.Fatalf("freed = %d, want 476000", got)
	}

	u.Previous = nil
	if got := contextFreed(u); got != 480_000 {
		t.Fatalf("freed without measured diff = %d, want 480000", got)
	}

	u.LastCompaction.TokensBefore = 10_000
	if got := contextFreed(u); got != 0 {
		t.Fatalf("freed = %d, want 0", got)
	}
}

func TestContextDeltaKeepsPartsWithoutPrevious(t *testing.T) {
	for _, u := range []*gateway.ContextUsageEstimate{nil, {}} {
		for _, g := range contextGroups(nil) {
			d := contextDelta(u, g.key)
			if len(d.parts) != len(g.parts) || d.tokens() != 0 {
				t.Fatalf("%s: delta = %+v", g.key, d)
			}
		}
	}
}
