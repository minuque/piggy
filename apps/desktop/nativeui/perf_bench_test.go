package nativeui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func benchManySessions(b *testing.B, n int) (*Workbench, *ui.Tester) {
	b.Helper()
	b.Setenv("PIGGY_HOME", b.TempDir())
	metas := make([]gateway.SessionMetadata, n)
	for i := range metas {
		metas[i] = gateway.SessionMetadata{
			ID: fmt.Sprintf("session-%06d", i), SessionName: fmt.Sprintf("Refactor the sync pipeline #%d", i),
			Cwd: fmt.Sprintf(`C:\work\project-%02d`, i%40), UpdatedAt: int64(9_000_000 - i),
		}
	}
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: metas})
	wb.hub.SelectSession("session-000000")
	tt := ui.NewTester(wb.View, 1280, 800)
	tt.Advance(time.Second)
	return wb, tt
}

func BenchmarkManySessionsChanged(b *testing.B) {
	for _, n := range []int{120, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			wb, tt := benchManySessions(b, n)
			b.ReportAllocs()
			for b.Loop() {
				wb.hub.Hooks.OnSessionsChange()
				tt.Frame()
			}
		})
	}
}

func BenchmarkManySessionsStateSync(b *testing.B) {
	for _, n := range []int{120, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			wb, tt := benchManySessions(b, n)
			b.ReportAllocs()
			for b.Loop() {
				wb.hub.Hooks.OnStateChange()
				tt.Frame()
			}
		})
	}
}

func BenchmarkManySessionsSwitch(b *testing.B) {
	wb, tt := benchManySessions(b, 1000)
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		i++
		wb.hub.SelectSession(fmt.Sprintf("session-%06d", i%4))
		tt.Frame()
	}
}

func BenchmarkManySessionsIdleFrame(b *testing.B) {
	_, tt := benchManySessions(b, 1000)
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkManySessionsRunningSecond(b *testing.B) {
	wb, tt := benchManySessions(b, 1000)
	wb.hub.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "session-000001", RunningSince: 1})
	tt.Advance(time.Second)
	now := time.Now().UnixMilli()
	b.ReportAllocs()
	for b.Loop() {
		now += 1000
		wb.sidebar.ClockSig.Set(now)
		tt.Frame()
	}
}
