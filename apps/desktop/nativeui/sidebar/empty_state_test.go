package sidebar

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSidebarEmptyStates(t *testing.T) {
	t.Run("first use omits duplicate new session button", func(t *testing.T) {
		t.Setenv("PIGGY_HOME", t.TempDir())
		ts := theme.NewThemeState()
		st := NewState()
		hub := session.NewHub(nil, "", session.HubHooks{})
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			View(ts, st, hub, Actions{})
		}, 320, 600)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		empty, ok := tt.Find(locales.SidebarEmpty())
		if !ok {
			t.Fatalf("missing empty title, got %v", tt.Texts())
		}
		count := 0
		for _, txt := range tt.Texts() {
			if txt == locales.CreateSession() {
				count++
			}
		}
		if count > 1 {
			t.Fatalf("sidebar empty state should not show duplicate CreateSession button: count=%d texts=%v", count, tt.Texts())
		}
		if btn, found := tt.Find(locales.CreateSession()); found && btn.Y+btn.H > empty.Y {
			t.Fatalf("CreateSession button should only live in toolbar above empty row: btn=%+v empty=%+v", btn, empty)
		}
	})

	t.Run("all settled shows quiet single row", func(t *testing.T) {
		t.Setenv("PIGGY_HOME", t.TempDir())
		ts := theme.NewThemeState()
		st := NewState()
		st.RootCountSig.Set(2)
		hub := session.NewHub(nil, "", session.HubHooks{})
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			View(ts, st, hub, Actions{})
		}, 320, 600)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find(locales.SidebarAllSettled()); !ok {
			t.Fatalf("missing all settled title, got %v", tt.Texts())
		}
		if _, ok := tt.Find(locales.EmptyClearFilters()); ok {
			t.Fatalf("unexpected clear filters button: %v", tt.Texts())
		}
	})

	t.Run("filtered empty keeps clear filters action", func(t *testing.T) {
		t.Setenv("PIGGY_HOME", t.TempDir())
		ts := theme.NewThemeState()
		st := NewState()
		hub := session.NewHub(nil, "", session.HubHooks{})
		st.ToggleScope("/repo/missing", hub)
		tt := ui.NewTester(func() {
			c := ui.Current()
			ui.Effect(func() { ts.Apply(c) })
			View(ts, st, hub, Actions{})
		}, 320, 600)
		defer tt.Close()
		tt.Frame()
		tt.Advance(time.Second)
		if _, ok := tt.Find(locales.EmptySidebarFiltered()); !ok {
			t.Fatalf("missing filtered empty title, got %v", tt.Texts())
		}
		if err := tt.Click(locales.EmptyClearFilters()); err != nil {
			t.Fatalf("click clear filters: %v", err)
		}
		if got := st.ScopeFilterCount.Peek(); got != 0 {
			t.Fatalf("ScopeFilterCount = %d, want 0", got)
		}
	})
}
