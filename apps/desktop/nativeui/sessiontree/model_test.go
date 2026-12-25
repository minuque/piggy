package sessiontree

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func treeFixture() gateway.SessionTreeView {
	return gateway.SessionTreeView{
		LeafID: "a3",
		Nodes: []gateway.SessionTreeNode{
			{ID: "u1", Kind: "user", Text: "look at the index"},
			{ID: "a1", ParentID: "u1", Kind: "assistant", Text: "found it"},
			{ID: "m1", ParentID: "a1", Kind: "model", Text: "faux-2"},
			{ID: "u2", ParentID: "m1", Kind: "user", Text: "use fs.watch", Label: "plan b"},
			{ID: "a2", ParentID: "u2", Kind: "assistant", Text: ""},
			{ID: "t2", ParentID: "a2", Kind: "tool", Text: "edit watcher.ts"},
			{ID: "u3", ParentID: "m1", Kind: "user", Text: "go incremental"},
			{ID: "t3", ParentID: "u3", Kind: "tool", Text: "edit index.ts"},
			{ID: "a3", ParentID: "t3", Kind: "assistant", Text: "done"},
		},
	}
}

func ids(rows []Row) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Node.ID
	}
	return out
}

func depths(rows []Row) []int {
	out := make([]int, len(rows))
	for i, r := range rows {
		out[i] = r.Depth
	}
	return out
}

func equal[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestRowsPutCurrentBranchFirstAndIndentOnlyAtForks(t *testing.T) {
	rows := newTreeIndex(treeFixture()).rows(FilterDefault, "")
	if got, want := ids(rows), []string{"u1", "a1", "u3", "t3", "a3", "u2", "t2"}; !equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	if got, want := depths(rows), []int{0, 0, 1, 1, 1, 1, 1}; !equal(got, want) {
		t.Fatalf("depths = %v, want %v", got, want)
	}
	if !rows[4].Current {
		t.Fatalf("leaf row not marked current")
	}
}

func TestRowsFilters(t *testing.T) {
	cases := []struct {
		filter Filter
		query  string
		want   []string
	}{
		{FilterNoTools, "", []string{"u1", "a1", "u3", "a3", "u2"}},
		{FilterUser, "", []string{"u1", "u3", "u2"}},
		{FilterLabeled, "", []string{"u2"}},
		{FilterAll, "", []string{"u1", "a1", "m1", "u3", "t3", "a3", "u2", "t2"}},
		{FilterDefault, "EDIT ts", []string{"t3", "t2"}},
		{FilterDefault, "plan", []string{"u2"}},
	}
	for _, c := range cases {
		if got := ids(newTreeIndex(treeFixture()).rows(c.filter, c.query)); !equal(got, c.want) {
			t.Errorf("filter %d query %q = %v, want %v", c.filter, c.query, got, c.want)
		}
	}
}

func TestRowsWhenHiddenNodesFork(t *testing.T) {
	view := gateway.SessionTreeView{LeafID: "b2", Nodes: []gateway.SessionTreeNode{
		{ID: "m", Kind: "model"},
		{ID: "a", ParentID: "m", Kind: "user", Text: "a"},
		{ID: "b", ParentID: "m", Kind: "tool", Text: "b"},
		{ID: "b1", ParentID: "b", Kind: "user", Text: "b1"},
		{ID: "b2", ParentID: "b", Kind: "user", Text: "b2"},
		{ID: "a1", ParentID: "a", Kind: "assistant", Text: "a1"},
		{ID: "lost", ParentID: "gone", Kind: "user", Text: "lost"},
	}}
	rows := newTreeIndex(view).rows(FilterNoTools, "")
	if got, want := ids(rows), []string{"b2", "b1", "a", "a1"}; !equal(got, want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	if got, want := depths(rows), []int{1, 1, 1, 1}; !equal(got, want) {
		t.Fatalf("depths = %v, want %v", got, want)
	}
}
