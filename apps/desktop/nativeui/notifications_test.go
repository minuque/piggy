package nativeui

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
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

func TestDockNoticeSources(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	order := func() []string {
		var keys []string
		for _, src := range wb.dockNoticeSources() {
			if n, ok := src(); ok {
				keys = append(keys, n.ActionKey)
			}
		}
		return keys
	}
	byKey := func() map[string]kit.DockNotice {
		out := map[string]kit.DockNotice{}
		for _, src := range wb.dockNoticeSources() {
			if n, ok := src(); ok {
				out[n.ActionKey] = n
			}
		}
		return out
	}

	if len(wb.dockNoticeSources()) != 3 {
		t.Fatalf("dock notice sources = %d, want retry, external and reload", len(wb.dockNoticeSources()))
	}
	if got := order(); len(got) != 0 {
		t.Fatalf("idle workbench shows dock notices %v", got)
	}

	wb.connError.Set("连接已断开")
	conn, ok := byKey()["banner-retry"]
	if !ok {
		t.Fatal("connection loss has no dock notice")
	}
	if conn.Tone != kit.NoticeDanger || conn.Icon != "circle-alert" {
		t.Fatalf("connection notice tone/icon = %v/%q", conn.Tone, conn.Icon)
	}
	if conn.Message != "连接已断开" || conn.ActionLabel != locales.CommonRetry() {
		t.Fatalf("connection notice text = %q/%q", conn.Message, conn.ActionLabel)
	}
	if conn.ActionBusy || conn.OnAction == nil {
		t.Fatal("connection notice must be enabled and retry on action")
	}
	wb.connError.Set("")
	if got := order(); len(got) != 0 {
		t.Fatalf("reconnected workbench still shows %v", got)
	}

	wb.hub.ActiveSessionID = "s1"
	bucket := session.NewBucket("s1")
	bucket.ExternalTurn = true
	wb.hub.Buckets = map[string]*session.Bucket{"s1": bucket}
	wb.board.SyncHub(wb.hub)
	external, ok := byKey()["external-fork"]
	if !ok {
		t.Fatal("external turn has no dock notice")
	}
	if external.Tone != kit.NoticeInfo || external.Icon != "eye" {
		t.Fatalf("unfinished notice tone/icon = %v/%q", external.Tone, external.Icon)
	}
	if external.Message != locales.ExternalTurnNotice() || external.ActionLabel != locales.ExternalTurnFork() {
		t.Fatalf("unfinished notice text = %q/%q", external.Message, external.ActionLabel)
	}
	if external.ActionBusy || external.OnAction == nil {
		t.Fatal("external notice must offer a fork")
	}
	external.OnAlt()
	if !wb.board.ContinueOpen.Peek() {
		t.Fatal("continuing an external session must ask for confirmation first")
	}

	bucket.ExternalTurn = false
	wb.board.SyncHub(wb.hub)
	if _, ok := byKey()["external-fork"]; ok {
		t.Fatal("finished turn still shows the external notice")
	}

	wb.board.Outdated.Set(board.Outdated{Show: true})
	reload, ok := byKey()["ext-reload"]
	if !ok {
		t.Fatal("outdated extensions have no dock notice")
	}
	if reload.Tone != kit.NoticeWarning || reload.Icon != "rotate-cw" {
		t.Fatalf("outdated notice tone/icon = %v/%q", reload.Tone, reload.Icon)
	}
	if reload.Message != locales.ExtOutdatedNotice() || reload.ActionLabel != locales.ExtReloadNow() {
		t.Fatalf("outdated notice text = %q/%q", reload.Message, reload.ActionLabel)
	}
	if reload.ActionBusy || reload.OnAction == nil {
		t.Fatal("outdated notice must be enabled and reload on action")
	}
	reload.OnAction()

	wb.board.Outdated.Set(board.Outdated{Show: true, Busy: true})
	busy, ok := byKey()["ext-reload"]
	if !ok {
		t.Fatal("busy outdated extensions lost their dock notice")
	}
	if !busy.ActionBusy {
		t.Fatal("outdated notice must disable its action while streaming")
	}
	if busy.Message != locales.ExtOutdatedStreaming() {
		t.Fatalf("busy outdated notice text = %q, want %q", busy.Message, locales.ExtOutdatedStreaming())
	}
	if busy.ActionLabel != locales.ExtReloadNow() {
		t.Fatalf("busy outdated action label = %q", busy.ActionLabel)
	}
	busy.OnAction()

	wb.board.Outdated.Set(board.Outdated{})
	if _, ok := byKey()["ext-reload"]; ok {
		t.Fatal("current extensions still show the reload notice")
	}

	wb.connError.Set("连接已断开")
	bucket.ExternalTurn = true
	wb.board.SyncHub(wb.hub)
	wb.board.Outdated.Set(board.Outdated{Show: true})
	got := order()
	want := []string{"banner-retry", "external-fork", "ext-reload"}
	if len(got) != len(want) {
		t.Fatalf("dock notice order = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("dock notice order = %v, want %v", got, want)
		}
	}
}
