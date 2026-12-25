package nativeui

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type dailyClient struct {
	promptCaptureClient
}

func (c *dailyClient) DoJSON(_ context.Context, _, path string, _ any, out any) error {
	if strings.Contains(path, "/daily/note?") && out != nil {
		return json.Unmarshal([]byte(`{"note":{"content":"- [ ] 写周报\n","rev":"r1","exists":true},"comments":[]}`), out)
	}
	return nil
}

func TestDailyPanelTakesTheMainAreaAndGivesItBack(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.hub.Client = &dailyClient{}
	wb.hub.Daily = session.DailyBadge{Date: session.Today(), TodoOpen: 2, CommentOpen: 1}
	wb.sidebar.Rebuild(wb.hub)
	tt.Advance(time.Second)
	entry := "每日笔记 · 2 项待办 · 1 条批注"
	open := func() {
		t.Helper()
		if err := tt.Click(entry); err != nil {
			t.Fatal(err)
		}
		for deadline := time.Now().Add(5 * time.Second); !tt.HasText(locales.DailyDispatch()); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("the note did not open")
			}
			tt.Advance(20 * time.Millisecond)
		}
		if wb.currentPanelView() != panelDaily {
			t.Fatalf("view = %v", wb.currentPanelView())
		}
	}
	wb.workspace.Open.Set(true)
	open()
	tt.Advance(time.Second)
	if wb.workspace.Open.Peek() || wb.sidebar.SelectedKey.Peek() != "" {
		t.Fatal("the daily note must replace the other panels and the selection")
	}
	if _, ok := tt.Find(locales.DailyDispatch()); !ok {
		t.Fatal("the note tools are missing")
	}
	if err := tt.Click(locales.WorkspaceChat()); err != nil {
		t.Fatal(err)
	}
	if wb.currentPanelView() != panelChat {
		t.Fatalf("view = %v", wb.currentPanelView())
	}
	tt.Advance(time.Second)
	open()
	client := wb.hub.Client
	wb.hub.Client = nil
	wb.hub.SelectSession("s2")
	wb.hub.Client = client
	if wb.currentPanelView() != panelChat {
		t.Fatal("opening a session must leave the daily note")
	}
	tt.Advance(time.Second)
	open()
	wb.toggleBrowser()
	tt.Advance(time.Second)
	if wb.currentPanelView() != panelBrowser {
		t.Fatalf("view = %v", wb.currentPanelView())
	}
	if run := wb.keyActions()["piggy.daily.toggle"].run; !run() || !wb.daily.Open.Peek() || !run() || wb.daily.Open.Peek() {
		t.Fatal("the shortcut must toggle the daily note")
	}
}

func TestSteppingFromTheDailyNote(t *testing.T) {
	all := func(panelView) bool { return true }
	if next, _ := nextPanelView(panelDaily, 1, all); next != panelChat {
		t.Fatalf("next = %v", next)
	}
	if prev, _ := nextPanelView(panelDaily, -1, all); prev != panelBoard {
		t.Fatalf("previous = %v", prev)
	}
}

func TestDailyToolCardOpensItsDate(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.hub.Client = &dailyClient{}
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle", Attached: true, Revision: 1, Transcript: []gateway.TranscriptItem{
		{ID: "a", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: "c1", ToolName: "daily_edit", Input: json.RawMessage(`{"mode":"append","text":"- [ ] 甲"}`)}}},
		{ID: "r", Role: "tool", Status: "complete", ToolCallID: "c1", ToolName: "daily_edit", Content: []gateway.ContentPart{{Type: "text", Text: "Edited"}}, Details: json.RawMessage(`{"subject":{"date":"2026-03-04","mode":"append","status":"saved"}}`)},
	}})
	tt.Advance(time.Second)
	for _, name := range []string{"调用 1 次工具", "已修改每日笔记 2026-03-04 · - [ ] 甲", locales.DailyOpenNote()} {
		if err := tt.Click(name); err != nil {
			for _, info := range tt.AccessAll() {
				t.Log(info.Name)
			}
			t.Fatalf("click %q: %v", name, err)
		}
		tt.Advance(time.Second)
	}
	if wb.currentPanelView() != panelDaily || wb.daily.Date() != "2026-03-04" {
		t.Fatalf("view %v date %q", wb.currentPanelView(), wb.daily.Date())
	}
}

func TestTheTopBarSwitchesToTheDailyNote(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.hub.Client = &dailyClient{}
	tt.Advance(time.Second)
	if err := tt.Click(locales.DailyTitle()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if wb.currentPanelView() != panelDaily {
		t.Fatalf("view = %v", wb.currentPanelView())
	}
}

func TestBetaEntriesStayOutOfTheReleaseSidebar(t *testing.T) {
	for _, beta := range []bool{false, true} {
		t.Setenv("PIGGY_HOME", t.TempDir())
		wb := NewWorkbench(WorkbenchOptions{BetaEntries: beta})
		wb.hub.Connected = true
		tt := ui.NewTester(wb.View, 1100, 720)
		for _, title := range []string{locales.DispatcherTitle(), locales.DailyTitle()} {
			if _, shown := tt.Find(title); shown != beta {
				t.Fatalf("beta=%v: entry %q shown=%v", beta, title, shown)
			}
		}
	}
}
