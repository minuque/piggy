package shared

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func TestScrollPaneLetsPageEmptyStateCentre(t *testing.T) {
	const height = 800
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ScrollPane("pane", func() {
				ui.Text("meta")
				kit.EmptyState(kit.EmptyStateSpec{Size: kit.EmptyPage, Kind: kit.EmptyFirstUse, Title: "nothing here"})
			})
		})
	}, 600, height)
	defer tt.Close()
	tt.Advance(time.Second)
	box, ok := tt.Find("nothing here")
	if !ok {
		t.Fatal("empty state title missing")
	}
	if y := box.Center().Y; y < height/4 || y > height*3/4 {
		t.Fatalf("empty state title at y=%v of %d, a page empty state must use the height the pane leaves", y, height)
	}
}
