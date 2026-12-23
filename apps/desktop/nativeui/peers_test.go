package nativeui

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestPeerMessageOpensItsSession(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "main", SessionName: "前端", Cwd: dropCwd, UpdatedAt: 9},
		{ID: "peer", SessionName: "后端", Cwd: dropCwd, UpdatedAt: 8},
	}})
	tt := ui.NewTester(wb.View, 1100, 720)
	wb.hub.SelectSession("main")
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "main", Phase: "idle", Attached: true, Revision: 1, Transcript: []gateway.TranscriptItem{{
		ID: "note", Role: "system", Event: &gateway.SystemEvent{
			Kind: "extension_message", CustomType: "piggy.a2a",
			Content: []gateway.ContentPart{{Type: "text", Text: "<sender kind=\"agent\" session=\"peer\" name=\"后端\">\n接口改好了\n</sender>"}},
			Subject: json.RawMessage(`{"sessionId":"peer","title":"后端","kind":"message"}`),
		},
	}}})
	tt.Advance(time.Second)
	for _, name := range []string{locales.PeerMessage("后端") + " 接口改好了", locales.PeerOpen()} {
		if err := tt.Click(name); err != nil {
			t.Fatalf("click %q: %v", name, err)
		}
		tt.Advance(time.Second)
	}
	if wb.hub.ActiveSessionID != "peer" {
		t.Fatalf("message opened %q", wb.hub.ActiveSessionID)
	}
}
