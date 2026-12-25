package sidebar

import (
	"fmt"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestRowStatesMatchTheHub(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	hub := session.NewHub(nil, "", session.HubHooks{})
	metas := make([]gateway.SessionMetadata, 0, 12)
	for i := range 12 {
		metas = append(metas, gateway.SessionMetadata{
			ID: fmt.Sprintf("s%d", i), Cwd: "/repo/piggy", UpdatedAt: int64(100 - i), AwaitingAnswer: i%4 == 0,
		})
	}
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:   metas,
		Dispatches: []gateway.DispatchRecord{{ID: "t", ChildSessionID: "s2", Status: gateway.DispatchFailed}},
	})
	hub.Finished = map[string]string{"s1": "complete", "s2": "complete", "s3": "error"}
	hub.Bucket("s5").Draft = "unsent"
	hub.Bucket("s6")
	for _, sess := range hub.Sessions {
		row := makeSessionRow(hub, sess, false)
		if want := hub.SessionState(sess.ID); row.State != want {
			t.Errorf("%s: state %q, want %q", sess.ID, row.State, want)
		}
		if want := hub.IsSessionAwaitingAnswer(sess.ID); row.Awaiting != want {
			t.Errorf("%s: awaiting %v, want %v", sess.ID, row.Awaiting, want)
		}
	}
}

func TestDispatcherEntryAgreesWithAttentionRows(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	record := func(status string, closed bool) gateway.DispatchRecord {
		return gateway.DispatchRecord{Status: status, Acknowledged: closed}
	}
	for _, records := range [][]gateway.DispatchRecord{
		nil,
		{record(gateway.DispatchRunning, false)},
		{record(gateway.DispatchStopped, false), record(gateway.DispatchFailed, false)},
		{record(gateway.DispatchFailed, false), record(gateway.DispatchWaiting, false), record(gateway.DispatchRunning, false)},
		{record(gateway.DispatchStopped, false), record(gateway.DispatchFailed, true)},
	} {
		hub.Dispatches = records
		var want DispatcherEntry
		for i, row := range hub.AttentionRows() {
			if row.Group == session.AttentionRunning {
				want.Running++
				continue
			}
			if i == 0 {
				want.State = map[session.AttentionGroup]string{session.AttentionWaiting: "waiting", session.AttentionFailed: "error", session.AttentionDone: "unread"}[row.Group]
			}
			want.Attention++
		}
		if got := dispatcherEntry(hub); got != want {
			t.Errorf("%+v: got %+v, want %+v", records, got, want)
		}
	}
}
