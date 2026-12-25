package sidebar

import (
	"fmt"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func benchHub(b *testing.B, sessions int) (*State, *session.Hub) {
	b.Helper()
	b.Setenv("PIGGY_HOME", b.TempDir())
	metas := make([]gateway.SessionMetadata, 0, sessions+sessions/10)
	for i := range sessions {
		metas = append(metas, gateway.SessionMetadata{
			ID:          fmt.Sprintf("session-%06d", i),
			SessionName: fmt.Sprintf("Refactor the sync pipeline #%d", i),
			Cwd:         fmt.Sprintf(`C:\work\project-%02d`, i%40),
			CreatedAt:   int64(1_000_000 + i),
			UpdatedAt:   int64(9_000_000 - i*7),
		})
		if i%10 == 0 {
			metas = append(metas, gateway.SessionMetadata{
				ID:              fmt.Sprintf("subagent-%06d", i),
				ParentSessionID: fmt.Sprintf("session-%06d", i),
				Subagent:        true,
				Cwd:             fmt.Sprintf(`C:\work\project-%02d`, i%40),
				UpdatedAt:       int64(9_000_000 - i*7),
			})
		}
	}
	dispatches := make([]gateway.DispatchRecord, 0, sessions/20)
	for i := range sessions / 20 {
		status := gateway.DispatchRunning
		if i%2 == 0 {
			status = gateway.DispatchWaiting
		}
		dispatches = append(dispatches, gateway.DispatchRecord{
			ID:             fmt.Sprintf("task-%d", i),
			Title:          "task",
			Status:         status,
			ChildSessionID: fmt.Sprintf("session-%06d", i*20),
			ProjectCwd:     fmt.Sprintf(`C:\work\project-%02d`, i%40),
			UpdatedAt:      int64(i),
		})
	}
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: metas, Dispatches: dispatches})
	hub.ActiveSessionID = "session-000000"
	st := NewState()
	st.Rebuild(hub)
	return st, hub
}

func benchSizes(b *testing.B, run func(b *testing.B, sessions int)) {
	for _, n := range []int{120, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) { run(b, n) })
	}
}

func BenchmarkRebuild(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		st, hub := benchHub(b, n)
		b.ReportAllocs()
		for b.Loop() {
			st.Rebuild(hub)
		}
	})
}

func BenchmarkSyncStatus(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		st, hub := benchHub(b, n)
		b.ReportAllocs()
		for b.Loop() {
			st.SyncStatus(hub)
		}
	})
}

func BenchmarkSearchKeystroke(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		st, hub := benchHub(b, n)
		size := func() float32 { return 12 }
		queries := []string{"s", "sy", "syn", "sync"}
		entries := sessionEntries(st, hub, size)
		i := 0
		b.ReportAllocs()
		for b.Loop() {
			matchSessions(entries, queries[i%len(queries)])
			i++
		}
	})
}

func BenchmarkSearchOpen(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		st, hub := benchHub(b, n)
		size := func() float32 { return 12 }
		b.ReportAllocs()
		for b.Loop() {
			sessionEntries(st, hub, size)
		}
	})
}

func BenchmarkToggleFolded(b *testing.B) {
	st, hub := benchHub(b, 120)
	b.ReportAllocs()
	for b.Loop() {
		st.ToggleFolded("session-000000", hub)
	}
}
