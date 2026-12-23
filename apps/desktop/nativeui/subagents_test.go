package nativeui

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestSubagentConversationFlow(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	sub := func(id, name, outcome string) gateway.SessionMetadata {
		return gateway.SessionMetadata{ID: id, ParentSessionID: "main", Subagent: true, SessionName: name, Cwd: dropCwd, SubagentInfo: &gateway.SubagentInfo{Name: name, Outcome: outcome}}
	}
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions:        []gateway.SessionMetadata{{ID: "main", SessionName: "主会话", Cwd: dropCwd, UpdatedAt: 9}, sub("s1", "reviewer", "idle"), sub("s2", "searcher", "idle")},
		RunningSessions: map[string]int64{"s2": 1},
	})
	wb.hub.HandleServerEvent(gateway.ServerEvent{Type: "session_archives_changed", Archives: map[string]int64{"s1": 1}})
	tt := ui.NewTester(wb.View, 1100, 720)
	open := func(id string, items ...gateway.TranscriptItem) {
		wb.hub.SelectSession(id)
		wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: id, Phase: "idle", Attached: true, Revision: 1, Transcript: items})
		tt.Advance(time.Second)
	}
	placeholder := func() string {
		for _, info := range tt.AccessAll() {
			if info.Placeholder != "" {
				return info.Placeholder
			}
		}
		return ""
	}
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatalf("click %q: %v", name, err)
		}
		tt.Advance(time.Second)
	}

	open("main", gateway.TranscriptItem{ID: "report", Role: "system", Event: &gateway.SystemEvent{
		Kind: "extension_message", CustomType: "piggy.subagent",
		Content: []gateway.ContentPart{{Type: "text", Text: "<sender kind=\"subagent\" name=\"reviewer\" state=\"idle\">\n没有问题\n</sender>"}},
		Subject: json.RawMessage(`{"name":"reviewer","sessionId":"s1","state":"idle","kind":"report"}`),
	}})
	var bar ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Name == "searcher" && info.Bounds.Y > bar.Bounds.Y {
			bar = info
		}
	}
	tt.ClickAt(bar.Bounds.Center())
	tt.Advance(time.Second)
	if !tt.HasText(locales.SubagentGroupRunning()) || !tt.HasText(locales.SubagentGroupArchived()) || tt.HasText(locales.SubagentRestore()) {
		t.Fatal("panel must show the running group and a folded archive")
	}
	click(locales.SubagentGroupArchived())
	if !tt.HasText(locales.SubagentRestore()) {
		t.Fatal("opened archive must offer restore")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	click(locales.SubagentReported("reviewer") + " 没有问题")
	click(locales.SubagentOpen())
	if wb.hub.ActiveSessionID != "s1" {
		t.Fatalf("report opened %q", wb.hub.ActiveSessionID)
	}
	open("s1")
	if wb.composer.DisabledSig.Peek() || placeholder() != locales.ComposerPlaceholderArchived() {
		t.Fatal("an archived subagent must accept input and say that sending restores it")
	}
	wb.hub.HandleServerEvent(gateway.ServerEvent{Type: "session_archives_changed", Archives: map[string]int64{}})
	tt.Advance(time.Second)
	if placeholder() != locales.ComposerPlaceholderSubagent("reviewer") {
		t.Fatal("a restored subagent must take messages by name")
	}
	click(locales.SidebarOpenParent())
	if wb.hub.ActiveSessionID != "main" {
		t.Fatalf("back opened %q", wb.hub.ActiveSessionID)
	}
}
