package extensions

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type promptClient struct {
	gateway.GatewayClient
	release chan struct{}
	listErr error
}

func (c *promptClient) DoJSON(_ context.Context, method, path string, _, out any) error {
	switch {
	case method == http.MethodPost:
		<-c.release
		out.(*gateway.PromptCreatePayload).FilePath = "new.md"
	case strings.Contains(path, "/file?"):
	case c.listErr != nil:
		return c.listErr
	default:
		out.(*gateway.PromptScopePayload).Prompts = []gateway.PromptTemplateItem{{Name: "new", FilePath: "new.md", Enabled: true}}
	}
	return nil
}

func startCreate(listErr error) (*State, *session.Hub, func()) {
	client := &promptClient{release: make(chan struct{}), listErr: listErr}
	queue := make(chan func(), 16)
	hub := session.NewHub(nil, "", session.HubHooks{RunUI: func(fn func()) { queue <- fn }})
	hub.Client = client
	st := newTestState()
	st.PromptsUI.openNew()
	st.PromptsUI.NewName.Set("new")
	createPrompt(st, hub)
	return st, hub, func() {
		close(client.release)
		(<-queue)()
	}
}

func TestCreatedPromptOpensOnceItIsListed(t *testing.T) {
	st, _, finish := startCreate(nil)
	finish()
	pui := st.PromptsUI
	if pui.NewOpen.Peek() || pui.SelectedPath.Peek() != "new.md" {
		t.Fatalf("open=%v selected=%q", pui.NewOpen.Peek(), pui.SelectedPath.Peek())
	}
}

func TestFailedRefreshLeavesNoPendingSelection(t *testing.T) {
	st, _, finish := startCreate(errors.New("offline"))
	finish()
	pui := st.PromptsUI
	if pui.NewOpen.Peek() || pui.SelectedPath.Peek() != "" {
		t.Fatalf("open=%v selected=%q", pui.NewOpen.Peek(), pui.SelectedPath.Peek())
	}
}

func TestLateCreateResponseDoesNotTouchWhatCameAfter(t *testing.T) {
	for name, move := range map[string]func(*State){
		"dialog reopened": func(st *State) { st.PromptsUI.closeNew(); st.PromptsUI.openNew() },
		"page left":       func(st *State) { st.PromptsUI.resetDetail() },
		"scope changed":   func(st *State) { st.ScopeCwd.Set("other") },
	} {
		st, _, finish := startCreate(nil)
		move(st)
		open := st.PromptsUI.NewOpen.Peek()
		finish()
		pui := st.PromptsUI
		if pui.NewOpen.Peek() != open || pui.SelectedPath.Peek() != "" || pui.NewError.Peek() != "" {
			t.Errorf("%s: open=%v selected=%q error=%q", name, pui.NewOpen.Peek(), pui.SelectedPath.Peek(), pui.NewError.Peek())
		}
	}
}
