package app

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

func TestGeneralSearchOnlyListsRowsThatRender(t *testing.T) {
	host := shared.NewHost(gateway.UserPreferences{})
	mod := GeneralModule(host, NewState(host, gateway.UserPreferences{}))
	listed := func() []string {
		var keys []string
		for _, e := range mod.Entries() {
			keys = append(keys, e.RowKey)
		}
		return keys
	}
	mod.NavBadge(nil, shared.Actions{})
	for _, key := range []string{"row-update-auto", "row-metrics"} {
		if slices.Contains(listed(), key) {
			t.Fatalf("%s is searchable although the page cannot show it", key)
		}
	}
}
