package app

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type piClient struct {
	gateway.GatewayClient
	bodies chan map[string]any
	reply  gateway.PiSettingsPayload
}

func (c *piClient) DoJSON(_ context.Context, _, _ string, body, out any) error {
	c.bodies <- body.(map[string]any)
	raw, err := json.Marshal(c.reply)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func TestSwitchSaveKeepsUnsavedTextDraft(t *testing.T) {
	store := newPiStore(globalScope)
	proxy := store.draft(fieldProxy)
	proxy.Text.Set("http://127.0.0.1:7890")
	store.apply(gateway.PiSettingsPayload{HideThinkingBlock: true})
	if proxy.Text.Peek() != "http://127.0.0.1:7890" {
		t.Fatalf("开关保存的返回值不能覆盖没保存的草稿，得到 %q", proxy.Text.Peek())
	}
}

func TestLateSaveResponseKeepsNewerDraft(t *testing.T) {
	store := newPiStore(globalScope)
	proxy := store.draft(fieldProxy)
	proxy.Text.Set("http://a")
	first, ok := proxy.submit()
	if !ok {
		t.Fatal("改过的草稿应该提交")
	}
	proxy.Text.Set("http://b")
	second, ok := proxy.submit()
	if !ok {
		t.Fatal("在途时改成别的值应该再提交")
	}
	store.apply(gateway.PiSettingsPayload{HTTPProxy: "http://a"})
	if proxy.done(first, true) || proxy.Text.Peek() != "http://b" {
		t.Fatalf("旧请求的返回覆盖了新草稿: %q", proxy.Text.Peek())
	}
	store.apply(gateway.PiSettingsPayload{HTTPProxy: "http://b"})
	if !proxy.done(second, true) || proxy.dirty() {
		t.Fatal("新请求返回后应算已保存")
	}
}

func TestFailedSaveKeepsDraftForRetry(t *testing.T) {
	d := newPiDraft("")
	d.Text.Set("x")
	v, _ := d.submit()
	d.done(v, false)
	if _, ok := d.submit(); !ok || d.Text.Peek() != "x" {
		t.Fatal("保存失败要保留草稿并能重试")
	}
}

func TestSerialQueueRunsOneAtATime(t *testing.T) {
	var q serialQueue
	var order []int
	var release []func()
	for i := range 3 {
		q.push(func(done func()) {
			order = append(order, i)
			release = append(release, done)
		})
	}
	if len(order) != 1 {
		t.Fatalf("前一个没结束就发了下一个: %v", order)
	}
	release[0]()
	release[1]()
	release[2]()
	if len(order) != 3 || q.busy {
		t.Fatalf("order = %v busy = %v", order, q.busy)
	}
}

func TestIdleTimeoutIsEditedInSeconds(t *testing.T) {
	if got := idleSeconds(float64(300_000)); got != "300" {
		t.Fatalf("seconds = %q", got)
	}
	patch, ok := piFields[fieldIdleTimeout].patch("1.5")
	if !ok || patch["httpIdleTimeoutMs"] != int64(1500) {
		t.Fatalf("patch = %v", patch)
	}
	if _, ok := piFields[fieldIdleTimeout].patch("abc"); ok {
		t.Fatal("非数字不能发给网关")
	}
}

func TestTextSavesWhenFocusMovesInAppButNotOnWindowSwitch(t *testing.T) {
	host := shared.NewHost(gateway.UserPreferences{})
	st := NewState(host, gateway.UserPreferences{})
	client := &piClient{bodies: make(chan map[string]any, 4), reply: gateway.PiSettingsPayload{ShellPath: "zsh"}}
	posted := make(chan func(), 4)
	hub := &session.Hub{Client: client, Hooks: session.HubHooks{RunUI: func(fn func()) { posted <- fn }}}
	ts := theme.NewThemeState()
	other := ui.NewSignal("")
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Effect(func() { ts.Apply(c) })
		piInput(st, hub, st.globalPi, inputSpec{field: fieldShellPath, key: "shell", label: "shell"})
		ui.TextInput(other).Label("other")
	}, 600, 200)
	if err := tt.Focus("shell"); err != nil {
		t.Fatal(err)
	}
	tt.Type("zsh")
	tt.SetWindowActive(false)
	tt.SetFocused(false)
	tt.SetFocused(true)
	tt.SetWindowActive(true)
	select {
	case body := <-client.bodies:
		t.Fatalf("切走窗口不该保存: %v", body)
	case <-time.After(100 * time.Millisecond):
	}
	if err := tt.Focus("other"); err != nil {
		t.Fatal(err)
	}
	select {
	case body := <-client.bodies:
		if body["shellPath"] != "zsh" {
			t.Fatalf("body = %v", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("焦点移到别的控件应自动保存")
	}
	(<-posted)()
	tt.Frame()
	if !st.globalPi.draft(fieldShellPath).Saved.Peek() {
		t.Fatal("保存成功要显示已保存")
	}
}

func TestQueuedToolToggleBuildsOnPreviousResponse(t *testing.T) {
	st := NewState(shared.NewHost(gateway.UserPreferences{}), gateway.UserPreferences{})
	client := &piClient{bodies: make(chan map[string]any, 4), reply: gateway.PiSettingsPayload{ProjectTools: []string{"+grep"}}}
	posted := make(chan func(), 4)
	hub := &session.Hub{Client: client, Hooks: session.HubHooks{RunUI: func(fn func()) { posted <- fn }}}
	alpha := st.projectStore("alpha")
	st.patchPi(hub, alpha, toolPatch("grep", "on"), nil)
	st.patchPi(hub, alpha, toolPatch("bash", "off"), nil)
	st.projectPi = st.projectStore("beta")
	st.projectPi.apply(gateway.PiSettingsPayload{ProjectTools: []string{"+find"}})
	<-client.bodies
	(<-posted)()
	body := <-client.bodies
	if body["scope"] != "alpha" || !slices.Equal(body["defaultTools"].([]string), []string{"+grep", "-bash"}) {
		t.Fatalf("排队的工具请求要基于同一项目的最新结果: %v", body)
	}
	(<-posted)()
}

func TestSaveWithoutClientReleasesDraft(t *testing.T) {
	st := NewState(shared.NewHost(gateway.UserPreferences{}), gateway.UserPreferences{})
	d := st.globalPi.draft(fieldProxy)
	d.Text.Set("http://a")
	st.commitPiField(&session.Hub{}, st.globalPi, fieldProxy)
	if _, ok := d.submit(); !ok {
		t.Fatal("没发出去的保存要能用同一个值重试")
	}
}

func TestStaleLoadDoesNotOverrideSave(t *testing.T) {
	store := newPiStore(globalScope)
	load := store.beginLoad()
	store.writes.start()
	store.apply(gateway.PiSettingsPayload{HTTPProxy: "http://new"})
	store.writes.finish()
	load(gateway.PiSettingsPayload{HTTPProxy: "http://old"})
	if store.Data.HTTPProxy != "http://new" {
		t.Fatalf("保存前发出的读取不能盖掉新值: %q", store.Data.HTTPProxy)
	}
	store.beginLoad()(gateway.PiSettingsPayload{HTTPProxy: "http://later"})
	if store.Data.HTTPProxy != "http://later" {
		t.Fatal("没有保存交叉时读取要生效")
	}
}
