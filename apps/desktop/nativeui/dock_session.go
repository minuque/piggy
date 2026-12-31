package nativeui

import "github.com/minuque/piggy/apps/desktop/nativeui/workspace"

type dockMemo struct {
	view dockView
	full bool
}

func (w *Workbench) leaveSessionDock(id string) (restore func()) {
	prev := w.activeSessionID.Peek()
	if prev == id {
		return nil
	}
	current := w.currentDock()
	w.dock.memos[prev] = dockMemo{view: current, full: w.dock.full.Peek()}
	next := w.dock.memos[id]
	w.dock.snap = (current == dockNone) != (next.view == dockNone)
	if current != next.view {
		w.closeOtherPanels(dockNone)
	}
	return func() { w.restoreDock(id, next) }
}

func (w *Workbench) restoreDock(id string, memo dockMemo) {
	switch memo.view {
	case dockSideChat:
		if !w.hub.CanSideChat(id) {
			w.closeDock()
			return
		}
		w.showSideChat(id, "")
		w.side.open.Set(true)
	case dockFiles:
		if w.workspace != nil {
			w.workspace.ShowTab(w.hub, workspace.TabFiles)
		}
	case dockGit:
		if w.workspace != nil {
			w.workspace.ShowTab(w.hub, workspace.TabGit)
		}
	case dockTerminal:
		if w.terminal != nil {
			w.terminal.Open.Set(true)
		}
	case dockBrowser:
		if w.browser != nil {
			w.browser.Open.Set(true)
		}
	case dockBoard:
		w.boardPanel.Show()
	}
	w.dock.full.Set(memo.full)
}
