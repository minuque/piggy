package sessiontree

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSessionTreeEmptyStates(t *testing.T) {
	t.Run("empty without query or filter hides clear button", func(t *testing.T) {
		t.Setenv("PIGGY_HOME", t.TempDir())
		ts := theme.NewThemeState()
		st := NewState()
		st.Open.Set(true)
		hub := session.NewHub(nil, "", session.HubHooks{})
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			View(ts, st, hub)
		}, 900, 600)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find(locales.TreeEmptyNoMessages()); !ok {
			t.Fatalf("missing empty title, got %v", tt.Texts())
		}
		if _, ok := tt.Find(locales.CommonClearSearch()); ok {
			t.Fatalf("unexpected clear search button: %v", tt.Texts())
		}
		if _, ok := tt.Find(locales.EmptyClearFilters()); ok {
			t.Fatalf("unexpected clear filters button: %v", tt.Texts())
		}
	})

	t.Run("query mismatch hides duplicate clear button", func(t *testing.T) {
		t.Setenv("PIGGY_HOME", t.TempDir())
		ts := theme.NewThemeState()
		st := NewState()
		st.Tree.Set(treeFixture())
		st.Query.Set("nomatch-xyz")
		st.Open.Set(true)
		hub := session.NewHub(nil, "", session.HubHooks{})
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			View(ts, st, hub)
		}, 900, 600)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find(locales.TreeEmpty()); !ok {
			t.Fatalf("missing empty title, got %v", tt.Texts())
		}
		if _, ok := tt.Find(locales.CommonClearSearch()); ok {
			t.Fatalf("unexpected clear search button: %v", tt.Texts())
		}
		if _, ok := tt.Find(locales.EmptyClearFilters()); ok {
			t.Fatalf("unexpected clear filters button: %v", tt.Texts())
		}
	})

	t.Run("non-default filter offers clear filters and resets state", func(t *testing.T) {
		t.Setenv("PIGGY_HOME", t.TempDir())
		ts := theme.NewThemeState()
		st := NewState()
		st.Tree.Set(gateway.SessionTreeView{
			LeafID: "u1",
			Nodes:  []gateway.SessionTreeNode{{ID: "u1", Kind: "user", Text: "hello"}},
		})
		st.Filter.Set(int(FilterLabeled))
		st.Query.Set("abc")
		st.Open.Set(true)
		hub := session.NewHub(nil, "", session.HubHooks{})
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			View(ts, st, hub)
		}, 900, 600)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if err := tt.Click(locales.EmptyClearFilters()); err != nil {
			t.Fatalf("click clear filters: %v", err)
		}
		if got := st.Query.Peek(); got != "" {
			t.Fatalf("Query = %q, want empty", got)
		}
		if got := Filter(st.Filter.Peek()); got != FilterDefault {
			t.Fatalf("Filter = %d, want FilterDefault", got)
		}
	})
}
