package genui

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestMain(m *testing.M) {
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	os.Exit(m.Run())
}

func elements(t *testing.T, raw string) []gateway.GenuiElement {
	t.Helper()
	var out []gateway.GenuiElement
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPlanPlacesEveryElementOnce(t *testing.T) {
	cases := []struct {
		name, raw string
		roots     []string
		parent    map[string]string
	}{
		{"nested", `[{"id":"r","type":"row","children":["a","b"]},{"id":"a","type":"text"},{"id":"b","type":"tabs","tabs":[{"label":"x","children":["c"]}]},{"id":"c","type":"text"},{"id":"d","type":"text"}]`,
			[]string{"r", "d"}, map[string]string{"a": "r", "b": "r", "c": "b"}},
		{"cycle and shared child", `[{"id":"a","type":"group","children":["b","x"]},{"id":"b","type":"group","children":["a","x","gone"]},{"id":"x","type":"text"}]`,
			[]string{"a"}, map[string]string{"b": "a", "x": "a"}},
		{"broken container", `[{"id":"a","type":"row","children":"b"},{"id":"b","type":"text"}]`,
			[]string{"a", "b"}, map[string]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newPlan(elements(t, tc.raw), Builtins())
			if !slices.Equal(p.roots, tc.roots) || fmt.Sprint(p.parent) != fmt.Sprint(tc.parent) {
				t.Fatalf("roots = %v parent = %v", p.roots, p.parent)
			}
		})
	}
}

func TestTableSortsByType(t *testing.T) {
	p := tableProps{Columns: []tableColumn{{Label: "v"}}, Rows: [][]any{{json.Number("10")}, {nil}, {json.Number("9")}, {"b"}, {json.Number("-1.5")}, {}}}
	if got := p.sorted(ui.SortOrder{Column: "0"}); !slices.Equal(got, []int{4, 2, 0, 3, 1, 5}) {
		t.Fatalf("ascending = %v", got)
	}
	if got := p.sorted(ui.SortOrder{Column: "0", Descending: true}); !slices.Equal(got, []int{3, 0, 2, 4, 1, 5}) {
		t.Fatalf("descending = %v", got)
	}
	if got := p.sorted(ui.SortOrder{}); !slices.Equal(got, []int{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("unsorted = %v", got)
	}
}

func TestLocalsKeepRecentCards(t *testing.T) {
	host := &Host{Locals: NewStore(2)}
	local := func(call, element string) *int {
		return Local(Context{Host: host, CallID: call, Element: gateway.GenuiElement{ID: element}}, "n", func() *int { return new(int) })
	}
	a, b := local("a", "x"), local("b", "x")
	if a == local("a", "y") || a != local("a", "x") {
		t.Fatal("state is not kept per element")
	}
	local("c", "x")
	if local("a", "x") != a {
		t.Fatal("the card used last was dropped")
	}
	if local("b", "x") == b {
		t.Fatal("the card unused longest was kept past the limit")
	}
}

func testHost() *Host {
	host := NewHost(theme.NewThemeState())
	host.Markdown = func(_, text string) { ui.Text(text) }
	host.HoldPlace = func() {}
	return host
}

func TestRegisteredRendererShows(t *testing.T) {
	raw := `[{"id":"g","type":"group","title":"媒体","children":["v"]},{"id":"v","type":"video","alt":"演示视频","source":{"kind":"file","path":"C:/demo.mp4"}}]`
	card := &session.GenuiCard{CallID: "c", Surface: &gateway.GenuiSurface{Version: 1, Elements: elements(t, raw)}}
	show := func(host *Host) *ui.Tester {
		return ui.NewTester(func() { View(host, func() *session.GenuiCard { return card }) }, 600, 400)
	}
	host := testHost()
	tt := show(host)
	for _, want := range []string{"无法显示「video」", "演示视频"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("placeholder does not show %q", want)
		}
	}
	type videoProps struct {
		Source gateway.GenuiMediaSource `json:"source"`
	}
	host.Renderers["video"] = Define(wideWidth, func(c Context, p videoProps) {
		path, _ := c.MediaPath(p.Source)
		ui.Text("播放 " + path)
	})
	if _, ok := show(host).Find("播放 C:/demo.mp4"); !ok {
		t.Fatal("registered renderer did not show")
	}
}

func TestDrawingShowsWithoutFrameAndTellsWhatWasNotChecked(t *testing.T) {
	picture := func(check string) string {
		return `{"id":"d","type":"svg","alt":"消息怎么走","check":"` + check + `","svg":"<svg viewBox='0 0 300 100'><text x='20' y='50'>桌面端</text></svg>"}`
	}
	show := func(raw string) *ui.Tester {
		card := &session.GenuiCard{CallID: "c", Surface: &gateway.GenuiSurface{Version: 1, Elements: elements(t, raw)}}
		return ui.NewTester(func() { View(testHost(), func() *session.GenuiCard { return card }) }, 600, 400)
	}
	for check, want := range map[string]string{"skipped": "未检查排版", "failed": "有文字可能没排好"} {
		if _, ok := show("[" + picture(check) + "]").Find(want); !ok {
			t.Fatalf("check %q does not say %q", check, want)
		}
	}
	alone, mixed := show("["+picture("")+"]"), show("["+picture("")+`,{"id":"t","type":"text","text":"说明"}]`)
	at := func(tt *ui.Tester) float32 {
		at, ok := tt.Find("消息怎么走")
		if !ok {
			t.Fatal("the drawing is missing")
		}
		return at.X
	}
	if at(alone) != 0 || at(mixed) == 0 {
		t.Fatalf("a lone drawing sits at %v, one in a card at %v", at(alone), at(mixed))
	}
	broken := show(`[{"id":"d","type":"svg","alt":"坏图","svg":"<svg>"}]`)
	for _, want := range []string{"无法显示「svg」", "坏图"} {
		if _, ok := broken.Find(want); !ok {
			t.Fatalf("a broken drawing does not show %q", want)
		}
	}
}

func TestLocalStateSurvivesUnmount(t *testing.T) {
	raw := `[{"id":"t","type":"tabs","tabs":[{"label":"甲","children":["a"]},{"label":"乙","children":["b"]}]},{"id":"a","type":"text","text":"第一页"},{"id":"b","type":"text","text":"第二页"}]`
	card := &session.GenuiCard{CallID: "c", Surface: &gateway.GenuiSurface{Version: 1, Elements: elements(t, raw)}}
	host, shown := testHost(), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Show(shown.Get, func() {
			ui.Box().Style(style.Width(500)).Children(func() { View(host, func() *session.GenuiCard { return card }) })
		})
	}, 600, 400)
	if err := tt.Click("乙"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	shown.Set(false)
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	if _, ok := tt.Find("第二页"); !ok {
		t.Fatal("the tab chosen was lost as the card was made again")
	}
}
