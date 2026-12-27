package board

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestDismissAllLeavesUnmergedWorkAlone(t *testing.T) {
	rows := []session.AttentionRow{
		{TaskID: "ask", Group: session.AttentionWaiting},
		{TaskID: "fail", Group: session.AttentionFailed},
		{TaskID: "fail-wt", Group: session.AttentionFailed, Worktree: true, Unmerged: true},
		{TaskID: "wt", Group: session.AttentionDone, Worktree: true},
		{TaskID: "busy", Group: session.AttentionDone, Busy: true},
		{TaskID: "done", Group: session.AttentionDone},
		{TaskID: "run", Group: session.AttentionRunning},
	}
	if got := dismissibleTasks(rows); !slices.Equal(got, []string{"fail", "done"}) {
		t.Fatalf("got %v", got)
	}
}

func TestOnlyRunningWorkDoesNotAskForAttention(t *testing.T) {
	running := session.AttentionRow{Group: session.AttentionRunning}
	for _, c := range []struct {
		rows []session.AttentionRow
		want bool
	}{
		{nil, false},
		{[]session.AttentionRow{running, running}, false},
		{[]session.AttentionRow{{Group: session.AttentionWaiting}, running}, true},
	} {
		if got := needsAttention(c.rows); got != c.want {
			t.Fatalf("%+v: needsAttention = %v", c.rows, got)
		}
	}
}
