package board

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestSubagentSummary(t *testing.T) {
	failed := session.SubagentRow{ID: "f", Name: "e2e", Group: session.SubagentFailed}
	running := session.SubagentRow{ID: "r", Name: "reviewer", Group: session.SubagentRunning}
	done := session.SubagentRow{ID: "d", Name: "docs", Group: session.SubagentDone}
	archived := session.SubagentRow{ID: "a", Name: "old", Group: session.SubagentArchived}
	cases := []struct {
		name string
		rows []session.SubagentRow
		want string
	}{
		{"只有一个时写名字", []session.SubagentRow{running, archived}, "reviewer"},
		{"运行与失败", []session.SubagentRow{failed, running, running, done}, "子代理 · 2 运行中 · 1 失败 · 1 已完成"},
		{"只剩失败", []session.SubagentRow{failed, done}, "子代理 · 1 失败 · 1 已完成"},
		{"都完成", []session.SubagentRow{done, done}, "子代理 · 2 已完成"},
		{"只有归档", []session.SubagentRow{archived}, "子代理 · 1 已归档"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := subagentSummary(c.rows); got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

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
