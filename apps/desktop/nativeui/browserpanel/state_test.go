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
	if got := normalizeURL("file:///C:/tmp/christmas.html"); got != "file:///C:/tmp/christmas.html" {
		t.Fatalf("local file url got %q", got)
	}
	if got := normalizeURL("file://evil/share/a.html"); got != BlankURL {
		t.Fatalf("remote file url must be rejected, got %q", got)
	}
	if got := tabFallbackTitle("file:///C:/tmp/christmas.html"); got != "christmas.html" {
		t.Fatalf("file tab title got %q", got)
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
			Op:        "browser.act",
			SessionID: "s1",
			TabID:     tab.ID,
			Action:    "click",
			Ref:       "e1",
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

func TestHostCallsStayInCallerSession(t *testing.T) {
	st := NewState()
	st.SyncSession("s1")
	tab, _, err := st.OpenTab("s1", "http://127.0.0.1:5173", true, false)
	if err != nil {
		t.Fatalf("open tab: %v", err)
	}

	nav := st.HandleHostRequest(gateway.HostRequest{
		ID:   "req-nav",
		Call: gateway.HostCall{Op: "browser.navigate", SessionID: "s2", TabID: tab.ID, URL: "http://127.0.0.1:3000"},
	})
	if nav.OK || nav.Error == nil || nav.Error.Code != "not_found" {
		t.Fatalf("expected not_found for foreign session, got %+v", nav)
	}

	closeResp := st.HandleHostRequest(gateway.HostRequest{
		ID:   "req-close",
		Call: gateway.HostCall{Op: "browser.close", SessionID: "s2", TabID: tab.ID},
	})
	if !closeResp.OK || closeResp.Result == nil || closeResp.Result.Closed == nil || *closeResp.Result.Closed {
		t.Fatalf("expected foreign close to be a no-op, got %+v", closeResp)
	}
	if got := st.TabCount("s1"); got != 1 {
		t.Fatalf("expected s1 tab to survive, got %d tabs", got)
	}

	if _, _, err := st.OpenTab("s2", "http://127.0.0.1:3000", true, true); err != nil {
		t.Fatalf("open s2 tab: %v", err)
	}
	if st.Open.Peek() {
		t.Fatal("background session reveal must not open the panel")
	}
	if st.ActiveSession.Peek() != "s1" {
		t.Fatalf("active session changed to %q", st.ActiveSession.Peek())
	}
}

func TestUnpaintedTabStaysCovered(t *testing.T) {
	st := NewState()
	tab := &Tab{URL: "http://localhost:3000"}
	if !st.covered(tab) {
		t.Fatal("网页画出来之前要盖住，否则会透出窗口背后的画面")
	}
	tab.painted = true
	if st.covered(tab) {
		t.Fatal("网页画好后必须撤掉遮罩")
	}
	tab.URL = BlankURL
	if !st.covered(tab) {
		t.Fatal("空白标签没有内容，不能露出 WebView 的底色")
	}
}
