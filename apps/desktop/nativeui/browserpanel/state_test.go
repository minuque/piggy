package browserpanel

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestNormalizeURLAndPort(t *testing.T) {
	if got := normalizeURL("localhost:5173"); got != "http://localhost:5173" {
		t.Fatalf("got %q", got)
	}
	if got := normalizeURL(":3000"); got != "http://localhost:3000" {
		t.Fatalf("got %q", got)
	}
	if got := normalizeURL("example.com"); got != "https://example.com" {
		t.Fatalf("got %q", got)
	}
	if got := urlFromPort(8080); got != "http://127.0.0.1:8080" {
		t.Fatalf("got %q", got)
	}
}

func TestSessionControlHumanArbitration(t *testing.T) {
	st := NewState()
	var events []gateway.HostEvent
	st.Actions.OnHostEvent = func(ev gateway.HostEvent) {
		events = append(events, ev)
	}
	tab, _, err := st.OpenTab("s1", "http://127.0.0.1:5173", true, false)
	if err != nil {
		t.Fatalf("open tab: %v", err)
	}
	if tab.HumanControl || tab.Epoch != 1 {
		t.Fatalf("unexpected initial tab state: %+v", tab)
	}

	if !st.TakeControl("s1", tab.ID) {
		t.Fatal("expected TakeControl to succeed")
	}
	if !tab.HumanControl || tab.Epoch != 2 {
		t.Fatalf("expected human control and epoch=2, got %+v", tab)
	}

	resp := st.HandleHostRequest(gateway.HostRequest{
		ID: "req-1",
		Call: gateway.HostCall{
			Op:     "browser.act",
			SessionID: "s1",
			TabID:  tab.ID,
			Action: "click",
			Ref:    "e1",
		},
	})
	if resp.OK || resp.Error == nil || resp.Error.Code != "human_control" {
		t.Fatalf("expected human_control rejection, got %+v", resp)
	}

	if !st.ReleaseControl("s1", tab.ID) {
		t.Fatal("expected ReleaseControl to succeed")
	}
	if tab.HumanControl || tab.Epoch != 3 {
		t.Fatalf("expected agent control and epoch=3, got %+v", tab)
	}
	if len(events) != 2 || events[0].Type != "browser_control_changed" || !events[0].HumanControl || events[1].HumanControl {
		t.Fatalf("unexpected control events: %+v", events)
	}
}
