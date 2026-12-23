package extensions

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestExtensionDrawerExpandWithAnimation(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	ext := gateway.ExtensionItem{
		Path:        "demo",
		Name:        "demo",
		DisplayName: "Demo 扩展",
		Enabled:     true,
		Commands:    []string{"demo"},
	}
	st.ExtensionsUI.drawers[ext.Path] = &extDrawerState{Detail: &gateway.ExtensionDetailPayload{Commands: []gateway.ExtensionCapability{{Name: "demo", Description: "Drawer body description"}}}}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(640)).Children(func() {
			viewExtListRow(ts, st, hub, ext)
		})
	}, 760, 400)

	if err := tt.Click("1 个命令"); err != nil {
		t.Fatalf("expand extension drawer: %v", err)
	}
	if st.ExtensionsUI.SelectedPath.Peek() != "" {
		t.Fatal("capability trigger should not open the detail page")
	}
	if !tt.Animating() {
		t.Fatal("expected extension drawer to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("Drawer body description"); !ok {
		t.Fatal("expected extension drawer content")
	}

	if err := tt.Click("1 个命令"); err != nil {
		t.Fatalf("collapse extension drawer: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("expected extension drawer collapse to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("Drawer body description"); ok {
		t.Fatal("expected extension drawer to leave after collapse")
	}

	if err := tt.Click("Demo 扩展"); err != nil {
		t.Fatalf("open extension detail: %v", err)
	}
	if st.ExtensionsUI.SelectedPath.Peek() != "demo" {
		t.Fatal("card click should open the detail page")
	}
}
