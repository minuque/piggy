package nativeui

import (
	"testing"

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
