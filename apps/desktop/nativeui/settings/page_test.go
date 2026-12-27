package settings

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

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
