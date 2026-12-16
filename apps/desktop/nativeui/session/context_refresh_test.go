package session

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type usageClient struct {
	gateway.GatewayClient
	calls   atomic.Int32
	release chan struct{}
}

func (c *usageClient) OnEvent(func(gateway.ServerEvent)) {}

func (c *usageClient) OnDisconnect(func(error)) {}

func (c *usageClient) ContextUsage(context.Context, string) (*gateway.ContextUsageEstimate, error) {
	n := c.calls.Add(1)
	<-c.release
	return &gateway.ContextUsageEstimate{Used: int(n)}, nil
}

func TestContextUsageRefreshesOnFinishedItemsWithOneRequestInFlight(t *testing.T) {
	client := &usageClient{release: make(chan struct{})}
	ui := make(chan func(), 8)
	hub := NewHub(client, "", HubHooks{RunUI: func(fn func()) { ui <- fn }})
	hub.ActiveSessionID = "s"

	finished := gateway.TranscriptProgress{Type: "item_finished"}
	hub.ApplySessionProgress("s", finished)
	hub.ApplySessionProgress("s", finished)
	hub.ApplySessionProgress("s", gateway.TranscriptProgress{Type: "item_updated"})
	hub.ApplySessionProgress("other", finished)
	hub.ApplySessionProgress("s", finished)

	client.release <- struct{}{}
	(<-ui)()
	if hub.ContextUsage == nil || hub.ContextUsage.Used != 1 {
		t.Fatalf("first refresh not applied: %+v", hub.ContextUsage)
	}

	client.release <- struct{}{}
	(<-ui)()
	if hub.ContextUsage.Used != 2 {
		t.Fatalf("coalesced refresh not applied: %+v", hub.ContextUsage)
	}
	if got := client.calls.Load(); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
	if len(hub.contextFetch) != 0 {
		t.Fatalf("fetch state left behind: %v", hub.contextFetch)
	}
}
