package composer

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestModelRevFollowsOnlyModelChanges(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "/w/piggy", session.HubHooks{})
	hub.Models = []gateway.ModelMetadata{{Provider: "a", ID: "1", Authenticated: true}, {Provider: "b", ID: "2"}}
	st, ts := NewState(), theme.NewThemeState()
	sync := func(step string, bumps bool) {
		t.Helper()
		before := st.ModelRev.Peek()
		st.SyncHub(ts, hub)
		if got := st.ModelRev.Peek() != before; got != bumps {
			t.Fatalf("%s: bumped=%v, want %v", step, got, bumps)
		}
	}
	sync("first", true)
	sync("nothing changed", false)
	hub.ToggleFavoriteModel("a", "1")
	sync("favorite", true)
	hub.DefaultThinking = "high"
	sync("default thinking", true)
	hub.DefaultModel = gateway.ModelRef{Provider: "a", ID: "1"}
	sync("default model", true)
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Models: hub.Models})
	sync("snapshot", true)
	sync("settled", false)
}

func TestFindModelMetaAgreesWithAvailableModels(t *testing.T) {
	model := func(id string, authenticated bool) gateway.ModelMetadata {
		return gateway.ModelMetadata{Provider: "p", ID: id, Authenticated: authenticated}
	}
	for _, models := range [][]gateway.ModelMetadata{
		nil,
		{model("1", false), model("2", false)},
		{model("1", false), model("2", true)},
		{model("1", false), model("1", true)},
	} {
		hub := session.NewHub(nil, "", session.HubHooks{})
		hub.Models = models
		for _, id := range []string{"1", "2", "3"} {
			want := false
			for _, m := range hub.AvailableModels() {
				want = want || m.ID == id
			}
			if got := findModelMeta(models, gateway.ModelRef{Provider: "p", ID: id}) != nil; got != want {
				t.Errorf("%+v %s: found=%v, want %v", models, id, got, want)
			}
		}
	}
}
