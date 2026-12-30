package settings

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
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
	if patch["markdownFont"] != d.MarkdownFont || patch["theme"] != d.Theme || patch["chatMaxWidth"] != d.ChatMaxWidth {
		t.Fatalf("appearance reset patch = %v", patch)
	}
}

func TestNavOrderMatchesSections(t *testing.T) {
	st := NewState(gateway.UserPreferences{})
	var got []string
	for i, mod := range st.modules {
		if title := navSectionTitle(i); title != nil {
			got = append(got, "|")
		}
		got = append(got, mod.Key)
	}
	want := "| general appearance notifications keybindings | models core extensions mcp skills prompts | projects archive"
	if strings.Join(got, " ") != want {
		t.Fatalf("nav order = %s, want %s", strings.Join(got, " "), want)
	}
	if st.modules[tabProjects].Key != "projects" || st.modules[tabArchive].Key != "archive" || st.modules[tabGeneral].Key != "general" {
		t.Fatalf("tab constants no longer match module order")
	}
}

func TestSearchNavMatchesEntriesBeforeFallingBackToPages(t *testing.T) {
	text := func(v string) func() string { return func() string { return v } }
	modules := []shared.TabModule{
		{Key: "core", Label: text("Runtime"), Keywords: []string{"shell"}, Entries: func() []shared.SettingEntry {
			return []shared.SettingEntry{
				{RowKey: "proxy", Title: text("HTTP Proxy"), Keywords: []string{"代理"}},
				{RowKey: "path", Title: text("Shell path")},
			}
		}},
		{Key: "general", Label: text("General"), Keywords: []string{"about"}},
	}
	describe := func(query string) string {
		var out []string
		for _, hit := range searchNav(modules, query) {
			item := modules[hit.tab].Key
			if hit.page {
				item += "*"
			}
			for _, e := range hit.entries {
				item += " " + e.RowKey
			}
			out = append(out, item)
		}
		return strings.Join(out, ", ")
	}
	for query, want := range map[string]string{
		"代理":      "core proxy",
		" PROXY ": "core proxy",
		"runtime": "core*",
		"shell":   "core path",
		"about":   "general*",
		"nothing": "",
	} {
		if got := describe(query); got != want {
			t.Errorf("search %q = %q, want %q", query, got, want)
		}
	}
}

func TestSearchResultRevealsItsRowThenFades(t *testing.T) {
	st := NewState(gateway.UserPreferences{})
	hub := &session.Hub{}
	st.Open.Set(true)
	st.Tab.Set(tabKeybindings)
	tt := ui.NewTester(func() {
		View(theme.NewThemeState(), st, hub, Actions{Keybindings: ui.NewSignal("")})
	}, 1000, 560)
	st.NavQuery.Set("stash")
	tt.Frame()
	if err := tt.Click(locales.KeybindingComposerStash()); err != nil {
		t.Fatal(err)
	}
	if st.Tab.Peek() != tabKeybindings || shared.Revealed() != "kb:piggy.composer.stash" {
		t.Fatalf("tab = %d revealed = %q", st.Tab.Peek(), shared.Revealed())
	}
	tt.Advance(3 * time.Second)
	if shared.Revealed() != "" {
		t.Fatalf("highlight stayed: %q", shared.Revealed())
	}
}
