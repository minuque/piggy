package extensions

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type detailCall struct {
	ctx    context.Context
	method string
	path   string
	out    any
	done   chan error
}

type detailClient struct {
	gateway.GatewayClient
	calls chan detailCall
}

func (c *detailClient) DoJSON(ctx context.Context, method, path string, _, out any) error {
	call := detailCall{ctx, method, path, out, make(chan error, 1)}
	c.calls <- call
	select {
	case err := <-call.done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *detailClient) next(t *testing.T, part string) detailCall {
	t.Helper()
	select {
	case call := <-c.calls:
		if !strings.Contains(call.path, part) {
			t.Fatalf("请求了 %s，应当是 %s", call.path, part)
		}
		return call
	case <-time.After(2 * time.Second):
		t.Fatalf("没有请求 %s", part)
		return detailCall{}
	}
}

func openDetailPage(t *testing.T, view func(*theme.ThemeState, *State, *session.Hub, Actions)) (*State, *session.Hub, *detailClient, *ui.Tester) {
	t.Helper()
	client := &detailClient{calls: make(chan detailCall, 8)}
	var c *ui.Context
	hub := session.NewHub(nil, "", session.HubHooks{RunUI: func(fn func()) { c.Post(fn) }})
	hub.Client = client
	st := newTestState()
	st.ToastFn = func(ui.Toast) {}
	st.ReloadTab = func(*session.Hub, bool) { st.BumpData() }
	st.Skills.Skills = []gateway.SkillItem{{Name: "one", FilePath: "/s/one/SKILL.md", Enabled: true}}
	st.Extensions.Piggy = []gateway.ExtensionItem{{Path: "/e/one.ts", Name: "one", Enabled: true}}
	ts := theme.NewThemeState()
	tt := newDrillTester(func() {
		c = ui.Current()
		view(ts, st, hub, Actions{})
	})
	t.Cleanup(tt.Close)
	return st, hub, client, tt
}

func TestSkillAssetNeverShowsAnotherFile(t *testing.T) {
	st, _, client, tt := openDetailPage(t, viewSkills)
	st.SkillsUI.openDetail("/s/one/SKILL.md")
	tt.Frame()
	call := client.next(t, "skill-settings/file")
	*call.out.(*gateway.SkillFilePayload) = gateway.SkillFilePayload{Raw: "main body", Files: []string{"a.md", "b.md"}}
	call.done <- nil
	waitText(t, tt, "main body")

	st.SkillsUI.selectFile("a.md")
	tt.Frame()
	first := client.next(t, "file=a.md")
	if tt.HasText("main body") || !tt.HasText("b.md") {
		t.Fatalf("附件加载时只留文件标签: %v", tt.Texts())
	}
	first.out.(*gateway.FileTextResponse).Content = "asset a"
	first.done <- nil
	waitText(t, tt, "asset a")

	st.SkillsUI.selectFile("b.md")
	tt.Frame()
	second := client.next(t, "file=b.md")
	if tt.HasText("asset a") {
		t.Fatal("新文件加载时不能显示上一个文件的内容")
	}
	second.done <- errors.New("boom")
	waitText(t, tt, locales.EmptyFileReadFailedTitle())
	if !tt.HasText("a.md") {
		t.Fatal("附件失败时文件标签要留着")
	}

	st.SkillsUI.selectFile("a.md")
	tt.Frame()
	pending := client.next(t, "file=a.md")
	st.SkillsUI.selectFile("")
	waitText(t, tt, "main body")
	select {
	case <-pending.ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("切走后附件请求要取消")
	}
}

func TestExtensionDetailKeepsPatchesAndRefreshesOnToggle(t *testing.T) {
	st, hub, client, tt := openDetailPage(t, viewExtensions)
	path := "/e/one.ts"
	st.ExtensionsUI.openDetail(path)
	tt.Frame()
	load := func(config string) gateway.ExtensionDetailPayload {
		return gateway.ExtensionDetailPayload{
			Settings: []gateway.ExtensionSettingField{{Key: "name", Title: "Name field", Type: "string"}},
			Config:   map[string]any{"name": config},
		}
	}
	draft := func() string { return st.ExtensionsUI.draftFor("name", "").Peek() }
	waitDraft := func(want string) {
		t.Helper()
		for range 200 {
			tt.Frame()
			if draft() == want {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("配置是 %q，应当是 %q", draft(), want)
	}

	call := client.next(t, "extensions/detail")
	call.done <- errors.New("boom")
	waitText(t, tt, locales.EmptyDetailFailedTitle())
	if err := tt.Click(locales.CommonRetry()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	call = client.next(t, "extensions/detail")
	*call.out.(*gateway.ExtensionDetailPayload) = load("loaded")
	call.done <- nil
	waitText(t, tt, "Name field")
	waitDraft("loaded")

	patchExtensionConfigValues(st, hub, path, map[string]any{"name": "patched"})
	call = client.next(t, "extensions/config")
	*call.out.(*gateway.ExtensionConfigPatchPayload) = gateway.ExtensionConfigPatchPayload{Config: map[string]any{"name": "patched"}, Overridden: []string{"name"}}
	call.done <- nil
	waitDraft("patched")
	st.BumpData()
	tt.Frame()
	if draft() != "patched" || !extIsOverridden(st.ExtensionsUI.Detail.Peek(), "name") || len(client.calls) != 0 {
		t.Fatal("列表刷新不能丢掉刚保存的配置，也不能重新加载详情")
	}

	toggleExtensionEnabled(st, hub, path, false)
	call = client.next(t, "extensions/enabled")
	if call.method != http.MethodPatch {
		t.Fatalf("method %s", call.method)
	}
	call.done <- nil
	for range 200 {
		tt.Frame()
		if len(client.calls) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	call = client.next(t, "extensions/detail")
	if !tt.HasText("Name field") {
		t.Fatal("重新加载时要留着当前内容")
	}
	*call.out.(*gateway.ExtensionDetailPayload) = load("fresh")
	call.done <- nil
	waitDraft("fresh")
}
