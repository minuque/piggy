package settings

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type stubUpdater struct {
	info shared.AppUpdateInfo
}

func (u stubUpdater) State() shared.AppUpdateInfo { return u.info }
func (u stubUpdater) SetAuto(bool)                {}
func (u stubUpdater) Check()                      {}

func TestTabModulesExcludeAboutAndGeneralCarriesUpdateBadge(t *testing.T) {
	st := NewState(gateway.UserPreferences{})
	var general *shared.TabModule
	var appearance *shared.TabModule
	for i := range st.modules {
		mod := &st.modules[i]
		if mod.Key == "about" {
			t.Fatal("about tab should be merged into general")
		}
		if mod.Key == "general" {
			general = mod
		}
		if mod.Key == "appearance" {
			appearance = mod
		}
	}
	if general == nil {
		t.Fatal("missing general tab")
	}
	if appearance == nil {
		t.Fatal("missing appearance tab")
	}
	if !tabMatchesQuery(*general, "通用", "关于") || !tabMatchesQuery(*general, "General", "ABOUT") || !tabMatchesQuery(*general, "通用", "更新") {
		t.Fatal("general tab should match about and update keywords")
	}
	if !tabMatchesQuery(*appearance, "外观", "对话") || !tabMatchesQuery(*appearance, "Appearance", "sidebar") {
		t.Fatal("appearance tab should match chat and sidebar keywords")
	}
	if tabMatchesQuery(*general, "通用", "nonexistent-keyword") {
		t.Fatal("general tab should not match unrelated query")
	}

	ts := &theme.ThemeState{}
	upSig := ui.NewSignal(shared.AppUpdateInfo{Supported: true, Version: "0.4.5"})
	act := shared.Actions{Updater: stubUpdater{}, Update: upSig}
	if _, ok := general.NavBadge(ts, act); ok {
		t.Fatal("general nav badge should be hidden when no update is available")
	}
	upSig.Set(shared.AppUpdateInfo{Supported: true, Version: "0.4.5", Latest: "0.5.0"})
	if _, ok := general.NavBadge(ts, act); !ok {
		t.Fatal("general nav badge should appear when an app update is available")
	}
}

func TestResetDefaultsOnlyOnPagesWithDefaults(t *testing.T) {
	st := NewState(gateway.UserPreferences{})
	want := map[string]bool{"general": true, "appearance": true, "keybindings": true, "core": true, "notifications": true}
	var appearance *shared.TabModule
	for i := range st.modules {
		mod := &st.modules[i]
		if (mod.ResetDefaults != nil) != want[mod.Key] {
			t.Fatalf("tab %q reset = %v, want %v", mod.Key, mod.ResetDefaults != nil, want[mod.Key])
		}
		if mod.Key == "appearance" {
			appearance = mod
		}
	}
	var patch map[string]any
	st.Host.PatchPreferences = func(_ *session.Hub, p map[string]any) { patch = p }
	appearance.ResetDefaults(&session.Hub{})
	d := session.DefaultPreferences()
	if patch["markdownFont"] != d.MarkdownFont || patch["markdownLineHeight"] != d.MarkdownLineHeight || patch["theme"] != d.Theme || patch["chatMaxWidth"] != d.ChatMaxWidth {
		t.Fatalf("appearance reset patch = %v", patch)
	}
}
