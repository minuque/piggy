package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestSessionEventNoticesStayInTopRightStack(t *testing.T) {
	for _, kind := range []string{"complete", "input", "error"} {
		toast, ok := sessionEventNotice(kind, "s1", "Title", "Body")
		if !ok {
			t.Fatalf("%s should be a session notice", kind)
		}
		if toast.Timeout >= 0 {
			t.Fatalf("%s timeout = %v, want a resident notice", kind, toast.Timeout)
		}
		if toast.ID != "sess:s1:"+kind {
			t.Fatalf("%s id = %q", kind, toast.ID)
		}
		if toast.Action == "" {
			t.Fatalf("%s has no action", kind)
		}
	}
	if _, ok := sessionEventNotice("info", "s1", "Title", "Body"); ok {
		t.Fatal("info should not be a session notice")
	}
}

func TestConnErrorNoticeTopRight(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.connError.Set("gateway disconnected")
	tt := ui.NewTester(wb.View, 1100, 720)
	tt.Frame()
	tt.Advance(600_000_000)
	r, ok := tt.Find("gateway disconnected")
	if !ok {
		t.Fatal("connection notice not showing")
	}
	if r.X <= 550 || r.X+r.W > 1088 {
		t.Fatalf("connection notice x = %v..%v, want in the right column", r.X, r.X+r.W)
	}
}

func TestOSNotifyEnabled(t *testing.T) {
	all := gateway.UserPreferences{Notify: true, NotifyComplete: true, NotifyInput: true, NotifyError: true}
	for _, kind := range []string{"complete", "input", "error"} {
		if !osNotifyEnabled(all, kind) {
			t.Fatalf("%s should notify when master and its switch are on", kind)
		}
	}
	if osNotifyEnabled(all, "info") {
		t.Fatalf("only session notification kinds go through the OS path")
	}
	off := all
	off.Notify = false
	for _, kind := range []string{"complete", "input", "error"} {
		if osNotifyEnabled(off, kind) {
			t.Fatalf("%s should stay silent with the master switch off", kind)
		}
	}
	for _, tc := range []struct {
		kind  string
		prefs gateway.UserPreferences
	}{
		{"complete", gateway.UserPreferences{Notify: true, NotifyComplete: false, NotifyInput: true, NotifyError: true}},
		{"input", gateway.UserPreferences{Notify: true, NotifyComplete: true, NotifyInput: false, NotifyError: true}},
		{"error", gateway.UserPreferences{Notify: true, NotifyComplete: true, NotifyInput: true, NotifyError: false}},
	} {
		if osNotifyEnabled(tc.prefs, tc.kind) {
			t.Fatalf("%s should stay silent when its own switch is off", tc.kind)
		}
	}
}
