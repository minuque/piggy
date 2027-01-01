package extensions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type promptFileReply struct {
	raw string
	err error
}

type promptFileClient struct {
	gateway.GatewayClient
	asked   chan context.Context
	replies chan promptFileReply
}

func (c *promptFileClient) DoJSON(ctx context.Context, _, _ string, _, out any) error {
	c.asked <- ctx
	select {
	case r := <-c.replies:
		out.(*gateway.PromptFilePayload).Raw = r.raw
		return r.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func openPrompts(t *testing.T) (*State, *promptFileClient, *ui.Tester) {
	t.Helper()
	client := &promptFileClient{asked: make(chan context.Context, 4), replies: make(chan promptFileReply, 4)}
	hub := session.NewHub(nil, "", session.HubHooks{RunUI: func(fn func()) { fn() }})
	hub.Client = client
	st := newTestState()
	st.Prompts = gateway.PromptScopePayload{Prompts: []gateway.PromptTemplateItem{
		{Name: "one", FilePath: "/p/one.md", Enabled: true},
		{Name: "two", FilePath: "/p/two.md", Enabled: true},
	}}
	ts := theme.NewThemeState()
	tt := ui.NewTester(func() { viewPrompts(ts, st, hub, Actions{}) }, 800, 600)
	t.Cleanup(tt.Close)
	return st, client, tt
}

func askedFor(t *testing.T, c *promptFileClient) context.Context {
	t.Helper()
	select {
	case ctx := <-c.asked:
		return ctx
	case <-time.After(2 * time.Second):
		t.Fatal("没有请求提示词文件")
		return nil
	}
}

func waitText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	for range 200 {
		tt.Frame()
		if tt.HasText(text) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("没有等到 %q: %v", text, tt.Texts())
}

func TestPromptDetailLoadsOncePerOpen(t *testing.T) {
	st, client, tt := openPrompts(t)
	st.PromptsUI.openDetail("/p/one.md")
	tt.Frame()
	askedFor(t, client)
	client.replies <- promptFileReply{raw: "first body"}
	waitText(t, tt, "first body")

	st.BumpData()
	tt.Frame()
	if !tt.HasText("first body") || len(client.asked) != 0 {
		t.Fatalf("列表刷新不能让详情重新加载: %v", tt.Texts())
	}
}

func TestPromptDetailSwitchCancelsAndHidesPrevious(t *testing.T) {
	st, client, tt := openPrompts(t)
	st.PromptsUI.openDetail("/p/one.md")
	tt.Frame()
	first := askedFor(t, client)

	st.PromptsUI.openDetail("/p/two.md")
	tt.Frame()
	askedFor(t, client)
	select {
	case <-first.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("换条目后上一条请求要取消")
	}
	client.replies <- promptFileReply{raw: "second body"}
	waitText(t, tt, "second body")

	st.PromptsUI.openDetail("/p/one.md")
	tt.Frame()
	if tt.HasText("second body") {
		t.Fatal("新条目加载时不能显示上一条内容")
	}
	last := askedFor(t, client)
	st.PromptsUI.backToList()
	tt.Frame()
	tt.Advance(time.Second)
	select {
	case <-last.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("返回列表后请求要取消")
	}
}

func TestPromptDetailRetriesAfterFailure(t *testing.T) {
	st, client, tt := openPrompts(t)
	st.PromptsUI.openDetail("/p/one.md")
	tt.Frame()
	askedFor(t, client)
	client.replies <- promptFileReply{err: errors.New("boom")}
	waitText(t, tt, locales.EmptyDetailFailedTitle())

	if err := tt.Click(locales.CommonRetry()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	askedFor(t, client)
	client.replies <- promptFileReply{raw: "recovered"}
	waitText(t, tt, "recovered")
	if tt.HasText(locales.EmptyDetailFailedTitle()) {
		t.Fatal("重试成功后要清掉失败状态")
	}
}
