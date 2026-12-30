package usage

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestUsageEmptyFilteredClearResetsFiltersAndReloads(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	ts := theme.NewThemeState()
	st := NewState()
	st.Range.Set("7d")
	st.Project.Set("/repo/alpha")
	st.Provider.Set("anthropic")
	st.Data.Set(&gateway.UsageSummaryResponse{Stamp: "empty", Range: "7d"})
	st.Open.Set(true)
	hub := session.NewHub(nil, "", session.HubHooks{})

	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		View(ts, st, hub, nil)
	}, 1200, 800)
	defer tt.Close()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()

	st.Error.Set("")
	if _, ok := tt.Find(locales.UsageNoData()); !ok {
		t.Fatalf("missing usage no data title, got %v", tt.Texts())
	}
	if err := tt.Click(locales.EmptyClearFilters()); err != nil {
		t.Fatalf("click clear filters: %v", err)
	}
	tt.Frame()

	if got := st.Range.Peek(); got != "30d" {
		t.Fatalf("Range = %q, want 30d", got)
	}
	if got := st.Project.Peek(); got != "" {
		t.Fatalf("Project = %q, want empty", got)
	}
	if got := st.Provider.Peek(); got != "" {
		t.Fatalf("Provider = %q, want empty", got)
	}
	if got := st.Error.Peek(); got != "no gateway connection" {
		t.Fatalf("expected reload to run after clearing filters, Error = %q", got)
	}
}
