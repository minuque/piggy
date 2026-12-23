package extensions

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestExtensionRowsExplainThemselvesWithoutPaths(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Extensions = gateway.ExtensionScopePayload{
		Piggy: []gateway.ExtensionItem{
			{Path: "C:/piggy/ask/index.ts", Name: "ask", Origin: "builtin", Core: true, Enabled: true, Description: "向用户提问"},
			{Path: "C:/piggy/bare/index.ts", Name: "bare", Origin: "builtin"},
			{Path: "C:/home/mine.ts", Name: "mine", Origin: "piggy"},
		},
		Pi: []gateway.ExtensionItem{{Path: "C:/pi/other.ts", Name: "other", Origin: "pi"}},
	}
	tt := newDrillTester(func() { viewExtensions(ts, st, hub, Actions{}) })
	defer tt.Close()
	tt.Frame()
	for _, want := range []string{"向用户提问", locales.ExtSourceBuiltin(), locales.ExtSourcePiggy(), locales.ExtSourcePi(), locales.ExtCoreBadge()} {
		if !tt.HasText(want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, item := range append(st.Extensions.Piggy, st.Extensions.Pi...) {
		if tt.HasText(item.Path) {
			t.Errorf("%s is shown", item.Path)
		}
	}
}

func TestExtensionListKeepsItsPlaceAfterDetail(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	var list []gateway.ExtensionItem
	for i := range 30 {
		list = append(list, gateway.ExtensionItem{Path: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("ext-%02d", i)})
	}
	st.Extensions.Piggy = list
	tt := newDrillTester(func() { viewExtensions(ts, st, hub, Actions{}) })
	defer tt.Close()
	tt.Frame()
	tt.Scroll(ui.Point{X: 300, Y: 300}, 0, 600)
	tt.Advance(time.Second)
	at := st.ExtensionsUI.listScroll.Y()
	if at < 100 {
		t.Fatalf("the list did not scroll: %v", at)
	}
	openExtensionDetail(st, hub, list[15])
	tt.Advance(time.Second)
	st.ExtensionsUI.backToList()
	tt.Advance(time.Second)
	if got := st.ExtensionsUI.listScroll.Y(); got != at {
		t.Fatalf("back at %v, left at %v", got, at)
	}
}

func TestReadmeBodyDropsTheRepeatedTitle(t *testing.T) {
	item := gateway.ExtensionItem{Name: "ask", DisplayName: "提问"}
	for readme, want := range map[string]string{
		"# 提问\n\n正文":      "正文",
		"\r\n# Ask\r\n正文": "正文",
		"# 别的标题\n\n正文":    "# 别的标题\n\n正文",
		"正文\n# 提问":        "正文\n# 提问",
		"## 提问\n正文":       "## 提问\n正文",
		"# 提问":            "",
	} {
		if got := readmeBody(item, readme); got != want {
			t.Errorf("%q → %q, want %q", readme, got, want)
		}
	}
}
