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
		Tools:       []string{"demo_tool"},
	}
	st.ExtensionsUI.drawers[ext.Path] = &extDrawerState{
		Detail: &gateway.ExtensionDetailPayload{
			Commands: []gateway.ExtensionCapability{{Name: "demo", Description: "Command body description"}},
			Tools:    []gateway.ExtensionCapability{{Name: "demo_tool", Description: "Tool body description"}},
		},
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(640)).Children(func() {
			viewExtListRow(ts, st, hub, ext)
		})
	}, 760, 400)

	if err := tt.Click("1 个命令"); err != nil {
		t.Fatalf("expand command drawer: %v", err)
	}
	if st.ExtensionsUI.SelectedPath.Peek() != "" {
		t.Fatal("capability trigger should not open the detail page")
	}
	if !tt.Animating() {
		t.Fatal("expected extension drawer to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("Command body description"); !ok {
		t.Fatal("expected command drawer content")
	}
	if _, ok := tt.Find("Tool body description"); ok {
		t.Fatal("command drawer should not render tool items")
	}

	if err := tt.Click("1 个工具"); err != nil {
		t.Fatalf("switch to tool drawer: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if st.ExtensionsUI.Expanded.Peek() != "demo" || st.ExtensionsUI.ExpandedKind.Peek() != "tool" {
		t.Fatalf("expected drawer to stay open on tool tab, got %q / %q", st.ExtensionsUI.Expanded.Peek(), st.ExtensionsUI.ExpandedKind.Peek())
	}
	if _, ok := tt.Find("Tool body description"); !ok {
		t.Fatal("expected tool drawer content")
	}
	if _, ok := tt.Find("Command body description"); ok {
		t.Fatal("tool drawer should not render command items")
	}

	if err := tt.Click("1 个工具"); err != nil {
		t.Fatalf("collapse extension drawer: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("expected extension drawer collapse to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("Tool body description"); ok {
		t.Fatal("expected extension drawer to leave after collapse")
	}

	if err := tt.Click("Demo 扩展"); err != nil {
		t.Fatalf("open extension detail: %v", err)
	}
	if st.ExtensionsUI.SelectedPath.Peek() != "demo" {
		t.Fatal("card click should open the detail page")
	}
}

func TestExtensionDrawerAsyncFirstExpandStaysStable(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	ext := gateway.ExtensionItem{
		Path:        "async-demo",
		Name:        "async-demo",
		DisplayName: "Async 扩展",
		Enabled:     true,
		Commands:    []string{"run"},
	}
	st.ExtensionsUI.drawers[ext.Path] = &extDrawerState{Loading: true}

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(640)).Children(func() {
			viewExtListRow(ts, st, hub, ext)
			ui.Text("below-row")
		})
	}, 760, 400)

	if err := tt.Click("1 个命令"); err != nil {
		t.Fatalf("expand async drawer: %v", err)
	}
	tt.Advance(32 * time.Millisecond)
	belowBefore, ok := tt.Find("below-row")
	if !ok {
		t.Fatal("expected below-row during loading")
	}

	st.ExtensionsUI.drawers[ext.Path] = &extDrawerState{
		Detail: &gateway.ExtensionDetailPayload{
			Commands: []gateway.ExtensionCapability{{Name: "run", Description: "Loaded async command"}},
		},
	}
	st.ExtensionsUI.DrawerRev.Set(st.ExtensionsUI.DrawerRev.Peek() + 1)
	tt.Frame()

	belowMid, ok := tt.Find("below-row")
	if !ok {
		t.Fatal("expected below-row after async load")
	}
	if belowMid.Y < belowBefore.Y {
		t.Fatalf("drawer jumped backwards during async load: before=%v mid=%v", belowBefore.Y, belowMid.Y)
	}

	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.Find("Loaded async command"); !ok {
		t.Fatal("expected loaded async command text")
	}
	belowFinal, ok := tt.Find("below-row")
	if !ok {
		t.Fatal("expected below-row at rest")
	}
	if belowFinal.Y < belowMid.Y {
		t.Fatalf("drawer overshot height during async load (ghost duplicate): mid=%v final=%v", belowMid.Y, belowFinal.Y)
	}
}
