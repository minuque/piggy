package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestOpeningASessionClosesItsOwnNotices(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "a", SessionName: "会话甲", Cwd: "/w/piggy", UpdatedAt: 300},
			{ID: "b", SessionName: "会话乙", Cwd: "/w/piggy", UpdatedAt: 200},
			{ID: "c", SessionName: "会话丙", Cwd: "/w/piggy", UpdatedAt: 100},
		},
	})
	wb.hub.SelectSession("a")
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	for _, n := range []struct{ id, title string }{
		{"sess:b:input", "乙在等回答"},
		{"sess:b:complete", "乙已完成"},
		{"sess:c:input", "丙在等回答"},
		{"pi-updated", "其他通知"},
	} {
		wb.notices.Show(ui.Toast{ID: n.id, Title: n.title, Timeout: -1})
	}
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("乙在等回答") {
		t.Fatal("notice not shown before its session is opened")
	}

	if err := tt.Click("会话乙"); err != nil {
		t.Fatalf("open session from the sidebar: %v", err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	for _, gone := range []string{"乙在等回答", "乙已完成"} {
		if tt.HasText(gone) {
			t.Fatalf("%q must close once its session is open", gone)
		}
	}
	for _, kept := range []string{"丙在等回答", "其他通知"} {
		if !tt.HasText(kept) {
			t.Fatalf("%q belongs elsewhere and must stay", kept)
		}
	}
}
