package mcp

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestMcpRailHiddenWhenEmptyAndNotCreating(t *testing.T) {
	st := NewState()
	st.Host = shared.NewHost(gateway.UserPreferences{})
	st.Scope.File = "/tmp/mcp.json"
	tt := ui.NewTester(func() {
		viewMcp(theme.NewThemeState(), st, &session.Hub{}, Actions{OpenPath: func(string) {}})
	}, 1000, 700)
	defer tt.Close()
	tt.Frame()
	if _, ok := tt.AccessNamed(locales.McpSearch()); ok {
		t.Fatal("empty mcp view must hide mcp-rail")
	}
	if !tt.HasExactText(locales.EmptyMcpTitle()) {
		t.Fatalf("missing empty state title in %v", tt.Texts())
	}
	if !tt.HasExactText(locales.CommonOpenFile()) {
		t.Fatalf("empty state must keep open config file action")
	}
	if err := tt.Click(locales.McpAdd()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !st.UI.Creating.Peek() {
		t.Fatal("clicking add should enter create mode")
	}
	if _, ok := tt.AccessNamed(locales.McpSearch()); !ok {
		t.Fatal("mcp-rail should show while creating")
	}
	st.UI.Creating.Set(false)
	st.Scope.Servers = []gateway.McpServerItem{{Name: "fs", Transport: "stdio", Enabled: true}}
	st.BumpData()
	tt.Frame()
	if _, ok := tt.AccessNamed(locales.McpSearch()); !ok {
		t.Fatal("mcp-rail should show when servers exist")
	}
	st.UI.Search.Set("no-such-mcp")
	tt.Frame()
	if !tt.HasExactText(locales.McpNoMatch("no-such-mcp")) || tt.HasText(locales.CommonClearSearch()) {
		t.Fatalf("mcp rail no-match should be single row without clear button, texts=%v", tt.Texts())
	}
}
