package settings

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func newDrillTester(view func()) *ui.Tester {
	return ui.NewTester(func() {
		ui.Column().Style(s.Width(720), s.Height(560)).Children(view)
	}, 760, 600)
}

func TestExtensionDrillAnimatesInAndOut(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(session.DefaultPreferences())
	hub := session.NewHub(nil, "", session.HubHooks{})
	ext := gateway.ExtensionItem{Path: "demo", Name: "demo", DisplayName: "Demo 扩展", Loaded: true}
	st.Extensions = gateway.ExtensionScopePayload{Piggy: []gateway.ExtensionItem{ext}}
	tt := newDrillTester(func() { viewExtensions(ts, st, hub, Actions{}) })

	if err := tt.Click("Demo 扩展"); err != nil {
		t.Fatalf("open extension detail: %v", err)
	}
	if st.ExtensionsUI.SelectedPath.Peek() != "demo" {
		t.Fatal("expected extension detail to open")
	}
	if !tt.Animating() {
		t.Fatal("expected extension drill-in to animate")
	}
	tt.Advance(250 * time.Millisecond)

	st.bumpData()
	tt.Advance(0)
	if tt.Animating() {
		t.Fatal("data refresh must not replay the drill animation")
	}

	st.ExtensionsUI.resetDetail()
	tt.Advance(0)
	if st.ExtensionsUI.SelectedPath.Peek() != "" {
		t.Fatal("expected extension detail to close")
	}
	if !tt.Animating() {
		t.Fatal("expected extension drill-out to animate")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.Animating() {
		t.Fatal("expected extension drill animation to settle")
	}
}

func TestSkillDrillAnimatesInAndOut(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(session.DefaultPreferences())
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Skills = gateway.SkillScopePayload{Skills: []gateway.SkillItem{{
		Name: "Demo Skill", FilePath: "/skills/demo/SKILL.md", Enabled: true,
	}}}
	tt := newDrillTester(func() { viewSkills(ts, st, hub, Actions{}) })

	if err := tt.Click("Demo Skill"); err != nil {
		t.Fatalf("open skill detail: %v", err)
	}
	if st.SkillsUI.SelectedPath.Peek() != "/skills/demo/SKILL.md" {
		t.Fatal("expected skill detail to open")
	}
	if !tt.Animating() {
		t.Fatal("expected skill drill-in to animate")
	}
	tt.Advance(250 * time.Millisecond)

	st.SkillsUI.resetDetail()
	tt.Advance(0)
	if st.SkillsUI.SelectedPath.Peek() != "" {
		t.Fatal("expected skill detail to close")
	}
	if !tt.Animating() {
		t.Fatal("expected skill drill-out to animate")
	}
}

func TestPromptDrillAnimatesInAndOut(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(session.DefaultPreferences())
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Prompts = gateway.PromptScopePayload{Prompts: []gateway.PromptTemplateItem{{
		Name: "demo", FilePath: "/prompts/demo.md", Enabled: true,
	}}}
	tt := newDrillTester(func() { viewPrompts(ts, st, hub, Actions{}) })

	if err := tt.Click("/demo"); err != nil {
		t.Fatalf("open prompt detail: %v", err)
	}
	if st.PromptsUI.SelectedPath.Peek() != "/prompts/demo.md" {
		t.Fatal("expected prompt detail to open")
	}
	if !tt.Animating() {
		t.Fatal("expected prompt drill-in to animate")
	}
	tt.Advance(250 * time.Millisecond)

	st.PromptsUI.resetDetail()
	tt.Advance(0)
	if st.PromptsUI.SelectedPath.Peek() != "" {
		t.Fatal("expected prompt detail to close")
	}
	if !tt.Animating() {
		t.Fatal("expected prompt drill-out to animate")
	}
}
