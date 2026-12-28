package nativeui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func dragOver(tt *ui.Tester, from, to ui.Point) {
	tt.PressButton(from, 0, 1)
	tt.MoveTo(ui.Point{X: from.X, Y: from.Y + 12})
	tt.Advance(100 * time.Millisecond)
	tt.MoveTo(to)
	tt.Advance(300 * time.Millisecond)
}

func dropAt(tt *ui.Tester, at ui.Point) {
	tt.ReleaseButton(at, 0)
	tt.Advance(time.Second)
}

func TestSessionDropsAnywhereInTheConversation(t *testing.T) {
	wb, tt := newDropWorkbench(t)
	wb.composer.DisabledSig.Set(false)
	tt.Frame()
	area := wb.chatArea.Bounds()
	top := ui.Point{X: area.X + area.W/2, Y: area.Y + 60}

	dragOver(tt, dockBounds(t, tt, "目标会话").Center(), top)
	if wb.hub.ActiveSessionID != "s1" {
		t.Fatalf("dragging a session switched to %q, hiding the conversation it is dropped on", wb.hub.ActiveSessionID)
	}
	veil := dockBounds(t, tt, locales.ComposerDropSession())
	if veil.W < area.W*0.9 || veil.H < area.H*0.9 {
		t.Fatalf("veil %+v must cover the conversation %+v, not only the composer", veil, area)
	}
	dropAt(tt, top)
	if got := wb.composer.Draft(); !strings.Contains(got, "piggy-context://v1/session/s2") {
		t.Fatalf("draft = %q", got)
	}
	if wb.hub.ActiveSessionID != "s1" || tt.HasText(locales.ComposerDropSession()) {
		t.Fatalf("active %q, veil still shown %v", wb.hub.ActiveSessionID, tt.HasText(locales.ComposerDropSession()))
	}

	dragOver(tt, dockBounds(t, tt, "当前会话").Center(), top)
	if tt.HasText(locales.ComposerDropSession()) {
		t.Fatal("a session cannot reference itself")
	}
	dropAt(tt, top)
}

func TestSideChatTakesItsOwnDrops(t *testing.T) {
	wb, tt := sideChatWorkbench(t)
	wb.hub.ApplyServerSnapshot(gateway.ServerSnapshot{Sessions: []gateway.SessionMetadata{
		{ID: "s1", SessionName: "主会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 200},
		{ID: "s2", SessionName: "别的会话", Cwd: `G:\AICode\piggy`, UpdatedAt: 190},
		{ID: "k1", SessionName: "侧聊", SideChat: true, SideChatParentID: "s1", UpdatedAt: 100},
	}})
	wb.openSideChat("k1")
	tt.Advance(time.Second)
	wb.composer.DisabledSig.Set(false)
	wb.side.composer.DisabledSig.Set(false)
	tt.Frame()
	side := wb.side.area.Bounds()
	at := ui.Point{X: side.X + side.W/2, Y: side.Y + 60}

	dragOver(tt, dockBounds(t, tt, "别的会话").Center(), at)
	if veil := dockBounds(t, tt, locales.ComposerDropSession()); veil.X < side.X {
		t.Fatalf("veil %+v must light the side chat %+v only", veil, side)
	}
	dropAt(tt, at)
	if !strings.Contains(wb.side.composer.Draft(), "session/s2") || wb.composer.Draft() != "" {
		t.Fatalf("side %q main %q", wb.side.composer.Draft(), wb.composer.Draft())
	}
}

func TestCommitDragsIntoTheConversation(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1600)
	wb.composer.DisabledSig.Set(false)
	wb.workspace.Cwd.Set(dropCwd)
	wb.workspace.GitRepo.Set(true)
	wb.openDock(dockGit)
	wb.workspace.TreeOpen.Set(true)
	wb.workspace.GitCommits.Set([]gateway.GitCommit{{Hash: "e4e33fb46a1b2c3d", ShortHash: "e4e33fb46", Subject: "消除掉帧"}})
	tt.Advance(time.Second)
	area := wb.chatArea.Bounds()
	at := ui.Point{X: area.X + area.W/2, Y: area.Y + 60}

	dragOver(tt, dockBounds(t, tt, "消除掉帧").Center(), at)
	if !tt.HasText(locales.ComposerDropCommit()) {
		t.Fatal("dragging a commit over the conversation shows no hint")
	}
	dropAt(tt, at)
	if got := wb.composer.Draft(); !strings.HasPrefix(got, "[e4e33fb](piggy-context://v1/commit/e4e33fb46a1b2c3d?subject=") {
		t.Fatalf("draft = %q", got)
	}
}

func TestFileTabDragsOutWhileTabsStillReorder(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1600)
	wb.composer.DisabledSig.Set(false)
	wb.openDock(dockFiles)
	wb.workspace.OpenFiles.Set([]string{"src/a.go", "src/b.go"})
	wb.workspace.FileSelectedPath.Set("src/a.go")
	tt.Advance(time.Second)
	area := wb.chatArea.Bounds()
	at := ui.Point{X: area.X + area.W/2, Y: area.Y + 60}

	dragOver(tt, dockBounds(t, tt, "src/b.go").Center(), at)
	dropAt(tt, at)
	if got := wb.composer.Draft(); got != "@src/b.go " {
		t.Fatalf("draft = %q", got)
	}
	a, b := dockBounds(t, tt, "src/a.go"), dockBounds(t, tt, "src/b.go")
	tt.Drag(b.Center(), ui.Point{X: a.X + 2, Y: a.Y + a.H/2})
	tt.Advance(time.Second)
	if got := wb.workspace.OpenFiles.Peek(); got[0] != "src/b.go" {
		t.Fatalf("order = %v", got)
	}
}

func TestBoardSelectionDragsIntoTheConversation(t *testing.T) {
	wb, tt := newDockWorkbench(t, 1600)
	wb.composer.DisabledSig.Set(false)
	wb.openDock(dockBoard)
	wb.boardPanel.Selected.Set(2)
	tt.Advance(time.Second)
	area := wb.chatArea.Bounds()
	at := ui.Point{X: area.X + area.W/2, Y: area.Y + 60}

	dragOver(tt, dockBounds(t, tt, locales.BoardCite(2)).Center(), at)
	if !tt.HasText(locales.ComposerDropBoard()) {
		t.Fatal("dragging the board selection over the conversation shows no hint")
	}
	dropAt(tt, at)
	if tt.HasText(locales.ComposerDropBoard()) {
		t.Fatal("the hint outlived the drag")
	}
}

func TestTextTypedOverAReferenceStaysText(t *testing.T) {
	add := map[string]func(*Workbench){
		"page":    func(wb *Workbench) { wb.composer.AppendPageReference(wb.hub, "s1", "t1", "https://a.com/x", "页面") },
		"file":    func(wb *Workbench) { wb.composer.AppendReference(wb.hub, "src/a.go", false) },
		"session": func(wb *Workbench) { wb.composer.AppendSessionReference(wb.hub, "s2", "目标会话") },
	}
	for name, cite := range add {
		for _, erase := range []bool{false, true} {
			wb, tt := newDockWorkbench(t, 1600)
			wb.composer.DisabledSig.Set(false)
			cite(wb)
			tt.Advance(time.Second)
			if err := tt.Focus(locales.ComposerInputLabel()); err != nil {
				t.Fatal(err)
			}
			cited := strings.TrimSpace(wb.composer.Draft())
			tt.Key(ui.Ctrl, ui.KeyA)
			if erase {
				tt.Key(0, ui.KeyBackspace)
			}
			tt.Type("普通文字")
			tt.Advance(time.Second)
			if got := wb.composer.Draft(); got != "普通文字" {
				t.Fatalf("%s, erased first %v: draft = %q", name, erase, got)
			}
			restored := false
			for range 4 {
				tt.Key(ui.Ctrl, ui.KeyZ)
				restored = restored || strings.TrimSpace(wb.composer.Draft()) == cited
			}
			if !restored {
				t.Fatalf("%s, erased first %v: undo never brings the reference back", name, erase)
			}
		}
	}
}
