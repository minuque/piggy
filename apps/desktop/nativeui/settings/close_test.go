package settings

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type settingsClient struct {
	gateway.GatewayClient
	patches chan map[string]any
}

func (c *settingsClient) DoJSON(_ context.Context, method, path string, body, out any) error {
	if method == "PATCH" && strings.HasPrefix(path, "/api/v1/platform/pi-settings") {
		c.patches <- body.(map[string]any)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal([]byte("{}"), out)
}

func openCorePage(t *testing.T) (*State, *session.Hub, *settingsClient, *ui.Tester, func()) {
	t.Helper()
	client := &settingsClient{patches: make(chan map[string]any, 4)}
	posted := make(chan func(), 16)
	hub := &session.Hub{Client: client, Hooks: session.HubHooks{RunUI: func(fn func()) { posted <- fn }}}
	st := NewState(gateway.UserPreferences{})
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		View(ts, st, hub, Actions{})
	}, 1200, 760)
	st.LoadTab(hub, tabCore)
	st.Open.Set(true)
	drain := func() {
		select {
		case fn := <-posted:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("没有等到加载结果")
		}
		tt.Frame()
		tt.Frame()
	}
	drain()
	return st, hub, client, tt, drain
}

func TestEveryWayOfClosingSavesTheFocusedDraft(t *testing.T) {
	closers := map[string]func(*State, *ui.Tester){
		"Esc": func(_ *State, tt *ui.Tester) { tt.Key(0, ui.KeyEscape) },
		"快捷键": func(st *State, tt *ui.Tester) { st.Open.Set(false); tt.Frame() },
		"点遮罩": func(_ *State, tt *ui.Tester) { tt.ClickAt(ui.Point{X: 3, Y: 3}) },
		"关闭按钮": func(_ *State, tt *ui.Tester) {
			if err := tt.Click("关闭"); err != nil {
				tt.Click("Close")
			}
		},
	}
	for name, closePage := range closers {
		t.Run(name, func(t *testing.T) {
			st, _, client, tt, _ := openCorePage(t)
			tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 900)
			tt.Frame()
			field, ok := tt.AccessByRole(ui.RoleTextField, locales.PiProxy())
			if !ok || field.Bounds.H == 0 {
				t.Fatalf("代理输入框没有滚进视口: %+v", field.Bounds)
			}
			tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
			tt.Type("http://127.0.0.1:1")
			closePage(st, tt)
			tt.Frame()
			if st.Open.Peek() {
				t.Fatal("设置页没有关掉")
			}
			select {
			case body := <-client.patches:
				if body["httpProxy"] != "http://127.0.0.1:1" {
					t.Fatalf("body = %v", body)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("关掉设置页要保存没回车的文本")
			}
		})
	}
}

func TestRevealOpensAdvancedGroup(t *testing.T) {
	st, _, _, tt, _ := openCorePage(t)
	if st.PiAdvancedOpen.Peek() {
		t.Fatal("高级默认折叠")
	}
	st.NavQuery.Set(locales.PiMaxRetries())
	tt.Frame()
	if err := tt.Click(locales.PiMaxRetries()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !st.PiAdvancedOpen.Peek() {
		t.Fatal("搜索命中折叠组里的行要先展开")
	}
	tt.Advance(time.Second)
	if field, ok := tt.AccessByRole(ui.RoleTextField, locales.PiMaxRetries()); !ok || field.Bounds.H == 0 {
		t.Fatal("展开后要滚动到命中的行")
	}
}

func TestProjectPageSavesDraftOnClose(t *testing.T) {
	st, hub, client, tt, drain := openCorePage(t)
	st.ScopeCwd.Set("alpha")
	st.LoadTab(hub, tabProjects)
	drain()
	st.ProjectTab.Set(1)
	tt.Frame()
	tt.Frame()
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 2000)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, locales.PiShellPath())
	if !ok || field.Bounds.H == 0 {
		t.Fatalf("Shell 输入框没有滚进视口: %+v", field.Bounds)
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("zsh")
	st.Open.Set(false)
	tt.Frame()
	select {
	case body := <-client.patches:
		if body["shellPath"] != "zsh" || body["scope"] != "alpha" {
			t.Fatalf("body = %v", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("关掉项目页要保存没回车的文本")
	}
}

func revealMaxRetries(t *testing.T, st *State, tt *ui.Tester) {
	t.Helper()
	st.NavQuery.Set(locales.PiMaxRetries())
	tt.Frame()
	if err := tt.Click(locales.PiMaxRetries()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !st.PiAdvancedOpen.Peek() {
		t.Fatal("搜索命中折叠组里的行要展开")
	}
}

func TestRevealSameResultReopensAdvancedGroup(t *testing.T) {
	st, _, _, tt, _ := openCorePage(t)
	revealMaxRetries(t, st, tt)
	st.PiAdvancedOpen.Set(false)
	tt.Frame()
	revealMaxRetries(t, st, tt)
}

func TestRevealFromAnotherPageOpensAdvancedGroup(t *testing.T) {
	st, hub, _, tt, drain := openCorePage(t)
	st.LoadTab(hub, tabNotifications)
	tt.Frame()
	st.NavQuery.Set(locales.PiMaxRetries())
	tt.Frame()
	if err := tt.Click(locales.PiMaxRetries()); err != nil {
		t.Fatal(err)
	}
	for drain(); st.Loading.Peek(); {
		drain()
	}
	if !st.PiAdvancedOpen.Peek() {
		t.Fatal("跨页搜索命中折叠组里的行要展开")
	}
}

func TestLeavingForAPageWithoutLoadDropsPendingLoad(t *testing.T) {
	st, _, _, tt, _ := openCorePage(t)
	release := make(chan struct{})
	posted := make(chan func(), 1)
	hub := &session.Hub{Hooks: session.HubHooks{RunUI: func(fn func()) { posted <- fn }}}
	st.StartLoad(hub, false, func(context.Context) (func(), error) {
		<-release
		return nil, context.DeadlineExceeded
	})
	st.Open.Set(false)
	tt.Frame()
	st.LoadTab(hub, tabArchive)
	tt.Frame()
	close(release)
	(<-posted)()
	if st.LoadError.Peek() != "" || st.Loading.Peek() {
		t.Fatalf("晚到的失败不能顶掉当前页: %q", st.LoadError.Peek())
	}
}
