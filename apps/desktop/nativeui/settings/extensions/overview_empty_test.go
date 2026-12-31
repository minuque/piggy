package extensions

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestExtensionWithoutDocsCentresItsEmptyState(t *testing.T) {
	const height = 800
	t.Setenv("PIGGY_HOME", t.TempDir())
	ts := theme.NewThemeState()
	eui := &ExtensionsUIState{}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			shared.ScrollPane("pane", func() {
				ui.Dynamic(func() {
					viewExtOverview(ts, eui, gateway.ExtensionItem{Name: "bg-tasks", Path: "/x/bg-tasks.ts"}, &gateway.ExtensionDetailPayload{}, false)
				})
			})
		})
	}, 900, height)
	defer tt.Close()
	tt.Advance(time.Second)
	box, ok := tt.Find(locales.ExtNoReadme())
	if !ok {
		t.Fatal("no-docs empty state missing")
	}
	if y := box.Center().Y; y < height/4 || y > height*3/4 {
		t.Fatalf("no-docs title at y=%v of %d, it must sit in the middle of the detail page", y, height)
	}
}
