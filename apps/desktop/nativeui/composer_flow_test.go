package nativeui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
)

type promptEchoClient struct{ promptCaptureClient }

func (c *promptEchoClient) Prompt(ctx context.Context, id, message, batch, requestID string) (*gateway.SessionSnapshot, error) {
	snap, err := c.CreateSession(ctx, `G:\AICode\piggy`)
	snap.ID, snap.Phase, snap.Revision = id, "turn", 2
	snap.Transcript = []gateway.TranscriptItem{{
		ID: "u1", Role: "user", Timestamp: time.Now().UnixMilli(),
		Content: []gateway.ContentPart{{Type: "text", Text: message}},
	}}
	return snap, err
}

func TestSentMessageKeepsOneBubbleWhenTheReplyCarriesIt(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "旧会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
	})
	wb.hub.Client = &promptEchoClient{}
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Advance(500 * time.Millisecond)
	if err := tt.Focus("消息输入框"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("只能有一个气泡")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	replaced := func() bool {
		return slices.ContainsFunc(wb.transcript.ActivePane().RowsSig.Peek(), func(slot *transcript.RowSlot) bool { return slot.ID == "u1" })
	}
	for deadline := time.Now().Add(2 * time.Second); !replaced(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the reply never arrived")
		}
		tt.Frame()
	}
	users := 0
	for _, slot := range wb.transcript.ActivePane().RowsSig.Peek() {
		if slot.Role == "user" {
			users++
		}
	}
	if users != 1 {
		t.Fatalf("the sent message is in the transcript %d times, want once", users)
	}
}

func rectCenter(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func TestComposerFileDragShowsDropVeilAndStillTakesTheDrop(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.composer.DisabledSig.Set(false)
	tt.Frame()

	btn, ok := tt.Find(locales.ComposerAddAttachment())
	if !ok {
		t.Fatal("composer attach button not found")
	}
	at := ui.Point{X: btn.X + btn.W + 40, Y: btn.Y + btn.H/2}
	if tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil shown before any drag")
	}
	if !tt.DragFiles(at) {
		t.Fatal("composer card does not take files")
	}
	tt.Frame()
	if !tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil not shown while files are dragged over the composer")
	}
	tt.DragFilesOut()
	tt.Advance(time.Second)
	if tt.HasText(locales.ComposerDropFiles()) {
		t.Fatal("drop veil still shown after the files left")
	}

	tt.DragFiles(at)
	tt.Frame()
	file := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !tt.DropFiles(at, file) {
		t.Fatal("drop veil swallows the file drop")
	}
}

func TestWelcomeHomeProjectPopoverSwitch(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions: []gateway.SessionMetadata{
			{ID: "s1", SessionName: "甲", Cwd: "/w/piggy", UpdatedAt: 200},
			{ID: "s2", SessionName: "乙", Cwd: "/w/other-repo", UpdatedAt: 100},
		},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	defer tt.Close()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	if err := tt.Click(locales.HomeSwitchProject()); err != nil {
		t.Fatalf("click inline project switcher: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("other-repo"); err != nil {
		t.Fatalf("pick other-repo in popover: %v", err)
	}
	tt.Frame()
	if got := wb.header.Cwd.Peek(); got != "other-repo" {
		t.Fatalf("header project after switch = %q, want other-repo", got)
	}
}

func newIdleWorkbench(t *testing.T, transcript []gateway.TranscriptItem) (*Workbench, *ui.Tester) {
	t.Helper()
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{
		ServerID:        "srv-1",
		ProtocolVersion: gateway.ProtocolVersion,
		Sessions:        []gateway.SessionMetadata{{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200}},
	})
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true, Revision: 1, Transcript: transcript})
	wb.hub.Client = &promptCaptureClient{}
	tt := ui.NewTester(wb.View, 1100, 720)
	t.Cleanup(tt.Close)
	tt.Advance(time.Second)
	tt.Frame()
	return wb, tt
}
