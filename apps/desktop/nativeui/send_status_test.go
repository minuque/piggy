package nativeui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type heldPromptClient struct {
	promptCaptureClient
	reply chan error
}

func (c *heldPromptClient) Prompt(context.Context, string, string, string, string) (*gateway.SessionSnapshot, error) {
	if err := <-c.reply; err != nil {
		return nil, err
	}
	return &gateway.SessionSnapshot{ID: "s1", Phase: "idle", Revision: 9}, nil
}

func sendHeldPrompt(t *testing.T) (*Workbench, *ui.Tester, *heldPromptClient) {
	t.Helper()
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "会话", Cwd: "/repo", UpdatedAt: 200}},
	})
	client := &heldPromptClient{reply: make(chan error, 1)}
	wb.hub.Client = client
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle", Revision: 1, Attached: true})
	tt := ui.NewTester(wb.View, 1100, 720)
	t.Cleanup(tt.Close)
	tt.Advance(500 * time.Millisecond)
	wb.hub.SubmitText("你好")
	tt.Frame()
	return wb, tt, client
}

func showsStatus(tt *ui.Tester, label string) bool {
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, label) {
			return true
		}
	}
	return false
}

func TestSentMessageShowsItWaitsUntilTheTurnStarts(t *testing.T) {
	wb, tt, client := sendHeldPrompt(t)
	defer close(client.reply)
	if !showsStatus(tt, locales.ActivityAwaiting()) {
		t.Fatalf("nothing tells the message is on its way: %q", tt.Texts())
	}

	user := gateway.TranscriptItem{ID: "u1", Role: "user", Timestamp: time.Now().UnixMilli(), Content: []gateway.ContentPart{{Type: "text", Text: "你好"}}}
	wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_started", Item: &user})
	tt.Frame()
	if !showsStatus(tt, locales.ActivityAwaiting()) {
		t.Fatal("the status went away between the message arriving and the turn starting")
	}

	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "turn", Revision: 2, Attached: true, Transcript: []gateway.TranscriptItem{user}})
	tt.Advance(time.Second)
	if showsStatus(tt, locales.ActivityAwaiting()) || !showsStatus(tt, locales.ActivityWorking()) {
		t.Fatalf("a started turn still waits: %q", tt.Texts())
	}

	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Phase: "idle", Revision: 3, Attached: true, Transcript: []gateway.TranscriptItem{user}})
	tt.Advance(time.Second)
	if showsStatus(tt, locales.ActivityAwaiting()) || showsStatus(tt, locales.ActivityWorking()) {
		t.Fatalf("a finished turn whose request has not returned shows a status: %q", tt.Texts())
	}
}

func TestFailedSendStopsWaiting(t *testing.T) {
	wb, tt, client := sendHeldPrompt(t)
	client.reply <- errors.New("offline")
	for deadline := time.Now().Add(2 * time.Second); wb.hub.AwaitingTurn(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("a failed send waits forever")
		}
		tt.Frame()
	}
	tt.Advance(time.Second)
	if showsStatus(tt, locales.ActivityAwaiting()) {
		t.Fatal("a failed send still shows it waits")
	}
}
