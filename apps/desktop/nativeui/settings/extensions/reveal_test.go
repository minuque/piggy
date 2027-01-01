package extensions

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestSearchResultLeavesTheDetailAndScrollsToItsExtension(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	for i := range 30 {
		name := fmt.Sprintf("ext-%02d", i)
		st.Extensions.Piggy = append(st.Extensions.Piggy, gateway.ExtensionItem{Path: name, Name: name, Origin: "builtin"})
	}
	tt := newDrillTester(func() {
		ui.Button("reveal").OnClick(func() { shared.Reveal("ext:ext-25") })
		viewExtensions(ts, st, hub, Actions{})
	})
	defer tt.Close()
	defer shared.ClearReveal()
	st.ExtensionsUI.openDetail(st.Extensions.Piggy[0].Path)
	st.ExtensionsUI.Query.Set("ext-00")
	tt.Advance(time.Second)
	if err := tt.Click("reveal"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if st.ExtensionsUI.SelectedPath.Peek() != "" || st.ExtensionsUI.Query.Peek() != "" {
		t.Fatalf("still on %q with query %q", st.ExtensionsUI.SelectedPath.Peek(), st.ExtensionsUI.Query.Peek())
	}
	if st.ExtensionsUI.listScroll.Y() == 0 {
		t.Fatal("the list did not scroll to the revealed row")
	}
}
