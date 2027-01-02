package workspace

import (
	"context"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type pagedCommitsClient struct {
	gateway.GatewayClient
	pages [][]gateway.GitCommit
	total int
	calls []int
}

func (c *pagedCommitsClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *pagedCommitsClient) OnDisconnect(func(error)) {}

func (c *pagedCommitsClient) OnHostRequest(func(gateway.HostRequest) gateway.HostResponse) {}

func (c *pagedCommitsClient) GitCommits(_ context.Context, _ string, limit, offset int) (*gateway.GitCommitsResponse, error) {
	c.calls = append(c.calls, offset)
	index := offset / max(limit, 1)
	var page []gateway.GitCommit
	if index < len(c.pages) {
		page = c.pages[index]
	}
	return &gateway.GitCommitsResponse{Commits: page, Total: c.total}, nil
}

func TestLoadMoreCommitsAppendsPagesOnceAndStopsAtTotal(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	page1 := make([]gateway.GitCommit, 60)
	for i := range page1 {
		page1[i] = gateway.GitCommit{Hash: "h" + string(rune('a'+i%26)) + string(rune('a'+i/26))}
	}
	page2 := []gateway.GitCommit{
		page1[len(page1)-1],
		{Hash: "tail-1", Subject: "tail one"},
		{Hash: "tail-2", Subject: "tail two"},
	}
	client := &pagedCommitsClient{pages: [][]gateway.GitCommit{page1, page2}, total: len(page1) + 2}
	hub, settle := loadHub(client)
	st := NewState()
	st.Cwd.Set("/w/repo")

	st.LoadGitCommits(hub)
	settle(t)
	if len(st.GitCommits.Peek()) != len(page1) {
		t.Fatalf("first page = %d, want %d", len(st.GitCommits.Peek()), len(page1))
	}

	st.LoadMoreGitCommits(hub)
	settle(t)
	if len(client.calls) != 2 || client.calls[1] != len(page1) {
		t.Fatalf("load more offsets = %v, want second call at %d", client.calls, len(page1))
	}
	if got := len(st.GitCommits.Peek()); got != len(page1)+2 {
		t.Fatalf("after load more = %d, want %d", got, len(page1)+2)
	}
	if st.GitCommitsLoading.Peek() {
		t.Fatal("loading stays true after page arrived")
	}

	st.LoadMoreGitCommits(hub)
	if len(client.calls) != 2 {
		t.Fatalf("loaded all %d/%d but still requested offset %v", len(st.GitCommits.Peek()), st.GitCommitsTotal.Peek(), client.calls)
	}
}
