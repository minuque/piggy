package nativeui

import (
	"testing"
)

func TestNextPanelViewCyclesEveryPanel(t *testing.T) {
	all := func(panelView) bool { return true }
	want := []panelView{panelFiles, panelGit, panelTerminal, panelBrowser, panelBoard, panelDaily, panelChat}
	cur := panelChat
	for _, w := range want {
		next, ok := nextPanelView(cur, 1, all)
		if !ok || next != w {
			t.Fatalf("next from %v = %v, %v; want %v", cur, next, ok, w)
		}
		cur = next
	}
	wantBack := []panelView{panelDaily, panelBoard, panelBrowser, panelTerminal, panelGit, panelFiles, panelChat}
	for _, w := range wantBack {
		next, ok := nextPanelView(cur, -1, all)
		if !ok || next != w {
			t.Fatalf("previous from %v = %v, %v; want %v", cur, next, ok, w)
		}
		cur = next
	}
}

func TestNextPanelViewSkipsUnavailable(t *testing.T) {
	noMain := func(v panelView) bool { return v == panelTerminal || v == panelBrowser }
	if next, ok := nextPanelView(panelTerminal, 1, noMain); !ok || next != panelBrowser {
		t.Fatalf("terminal next = %v, %v; want browser", next, ok)
	}
	if next, ok := nextPanelView(panelBrowser, 1, noMain); !ok || next != panelTerminal {
		t.Fatalf("browser next = %v, %v; want terminal", next, ok)
	}
	if next, ok := nextPanelView(panelChat, -1, noMain); !ok || next != panelBrowser {
		t.Fatalf("chat previous = %v, %v; want browser", next, ok)
	}
	if _, ok := nextPanelView(panelChat, 1, func(panelView) bool { return false }); ok {
		t.Fatal("expected no available panel")
	}
}
