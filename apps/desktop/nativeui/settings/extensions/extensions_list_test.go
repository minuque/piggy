package extensions

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func newDrillTester(view func()) *ui.Tester {
	return ui.NewTester(func() {
		ui.Column().Style(s.Width(720), s.Height(560)).Children(view)
	}, 760, 600)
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
	st.ExtensionsUI.openDetail(list[15].Path)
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

func TestExtensionListShowsPiggyGroupOnlyWithLocalExtensions(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Extensions.Piggy = []gateway.ExtensionItem{{Path: "f", Name: "file-mentions", Origin: "builtin", Core: true, Enabled: true}}
	tt := newDrillTester(func() { viewExtensions(ts, st, hub, Actions{}) })
	defer tt.Close()
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.ExtGroupPiggy()); ok {
		t.Fatal("an empty Piggy extension group must not take space")
	}
	if _, ok := tt.Find(locales.ExtGroupBuiltin()); !ok {
		t.Fatal("core extensions belong to the built-in group")
	}
}

func TestExtensionRowExpandsToolsInline(t *testing.T) {
	ts := theme.NewThemeState()
	st := newTestState()
	hub := session.NewHub(nil, "", session.HubHooks{})
	st.Extensions.Piggy = []gateway.ExtensionItem{{
		Path: "builtin:board", Name: "board", DisplayName: "会话画板", Origin: "builtin", Enabled: true,
		Tools: []string{"board_read", "board_add"},
	}}
	tt := newDrillTester(func() { viewExtensions(ts, st, hub, Actions{}) })
	defer tt.Close()
	tt.Frame()
	if _, ok := tt.Find("2 个工具"); !ok {
		t.Fatal("tool count trigger should be visible")
	}
	if err := tt.Click("2 个工具"); err != nil {
		t.Fatalf("click tool count trigger: %v", err)
	}
	tt.Frame()
	if st.ExtensionsUI.Expanded.Peek() != "builtin:board" || st.ExtensionsUI.ExpandedKind.Peek() != "tool" {
		t.Fatalf("drawer not expanded: path=%q kind=%q", st.ExtensionsUI.Expanded.Peek(), st.ExtensionsUI.ExpandedKind.Peek())
	}
	if !tt.HasText("board_read") {
		t.Fatal("expanded drawer should list the extension's tools")
	}
}
