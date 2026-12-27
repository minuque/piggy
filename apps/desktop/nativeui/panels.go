package nativeui

import (
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

type panelView int

const (
	panelChat panelView = iota
	panelFiles
	panelGit
	panelTerminal
	panelBrowser
	panelBoard
	panelDaily
)

var panelCycle = []panelView{panelChat, panelFiles, panelGit, panelTerminal, panelBrowser, panelBoard, panelDaily}

func nextPanelView(cur panelView, step int, available func(panelView) bool) (panelView, bool) {
	n := len(panelCycle)
	at := slices.Index(panelCycle, cur)
	if at < 0 && step < 0 {
		at = n
	}
	for i := 1; i <= n; i++ {
		idx := ((at+step*i)%n + n) % n
		if available(panelCycle[idx]) {
			return panelCycle[idx], true
		}
	}
	return cur, false
}

func (w *Workbench) currentPanelView() panelView {
	if w.daily.Open.Peek() {
		return panelDaily
	}
	if w.boardPanel.Open.Peek() {
		return panelBoard
	}
	if w.browser != nil && w.browser.Open.Peek() {
		return panelBrowser
	}
	if w.terminal != nil && w.terminal.Open.Peek() {
		return panelTerminal
	}
	if w.workspace != nil && w.workspace.Open.Peek() {
		if w.workspace.ActiveTab.Peek() == workspace.TabGit {
			return panelGit
		}
		return panelFiles
	}
	return panelChat
}

func (w *Workbench) panelAvailable(v panelView) bool {
	switch v {
	case panelChat, panelBoard, panelDaily:
		return true
	case panelTerminal:
		return w.terminal != nil
	case panelBrowser:
		return w.browser != nil
	case panelGit:
		return w.workspace != nil && w.header.CwdPath.Peek() != "" && w.workspace.GitRepo.Peek()
	default:
		return w.workspace != nil && w.header.CwdPath.Peek() != ""
	}
}

func (w *Workbench) activatePanelView(v panelView) {
	if v != panelDaily {
		w.daily.Close()
	}
	if v != panelBoard {
		w.boardPanel.Close()
	}
	switch v {
	case panelChat:
		w.closeBrowserPanel()
		w.closeTerminalPanel()
		w.workspace.Close()
	case panelFiles:
		w.closeBrowserPanel()
		w.closeTerminalPanel()
		w.workspace.ShowTab(w.hub, workspace.TabFiles)
	case panelGit:
		w.closeBrowserPanel()
		w.closeTerminalPanel()
		w.workspace.ShowTab(w.hub, workspace.TabGit)
	case panelTerminal:
		w.closeBrowserPanel()
		if !w.terminal.Open.Peek() {
			w.toggleTerminal()
		}
	case panelBrowser:
		if !w.browser.Open.Peek() {
			w.toggleBrowser()
		}
	case panelBoard:
		w.boardPanel.Show()
	case panelDaily:
		w.daily.Show("")
	}
}

func (w *Workbench) closeBrowserPanel() {
	if w.browser != nil {
		w.browser.Open.Set(false)
	}
}

func (w *Workbench) closeTerminalPanel() {
	if w.terminal != nil {
		w.terminal.Open.Set(false)
	}
}

func (w *Workbench) terminalOpen() bool {
	return w.terminal != nil && w.terminal.Open.Get()
}

func (w *Workbench) toggleTerminal() {
	if w.terminal == nil {
		return
	}
	sid := w.activeSessionID.Peek()
	cwd := w.header.CwdPath.Peek()
	if cwd == "" && w.hub != nil {
		cwd = w.hub.DefaultCwd
	}
	w.terminal.Toggle(sid, cwd)
}

func (w *Workbench) toggleBrowser() {
	if w.browser == nil {
		return
	}
	w.browser.Toggle(w.activeSessionID.Peek())
}

func (w *Workbench) initHostPanels() {
	sendEvent := func(ev gateway.HostEvent) {
		if w.hub != nil && w.hub.Client != nil {
			_ = w.hub.Client.SendHostEvent(ev)
		}
	}
	w.browser = browserpanel.NewState()
	w.browser.Actions = browserpanel.Actions{
		RunUI:          w.runUI,
		OnHostEvent:    sendEvent,
		OnOpenExternal: w.openExternal,
		IsBusy: func(sessionID string) bool {
			return w.hub.IsSessionRunning(sessionID)
		},
		OnCiteElement: func(sessionID, tabID, pageURL, selector, summary string) {
			w.browser.Open.Set(false)
			if w.workspace != nil {
				w.workspace.Close()
			}
			if w.composer != nil {
				w.composer.AppendBrowserReference(w.hub, sessionID, tabID, pageURL, selector, summary)
			}
		},
	}

	w.terminal = terminalpanel.NewState()
	w.terminal.Actions = terminalpanel.Actions{
		RunUI:       w.runUI,
		OnHostEvent: sendEvent,
		OnOpenFile: func(p string) {
			if w.workspace != nil {
				w.workspace.OpenFile(w.hub, p, 0)
			}
		},
		OnOpenURL: func(raw string) {
			if w.browser != nil {
				w.browser.OpenURL(w.activeSessionID.Peek(), raw)
				return
			}
			if w.openExternal != nil {
				w.openExternal(raw)
			}
		},
		OnCiteTerminal: func(sessionID, termID, title, text string) {
			w.terminal.Open.Set(false)
			if w.workspace != nil {
				w.workspace.Close()
			}
			if w.composer != nil {
				w.composer.AppendTerminalReference(w.hub, sessionID, termID, title, text)
			}
		},
	}
	w.initBoardPanel()
	w.sidebar.ChildrenOf = w.sessionChildren
	w.sidebar.CurrentChild = w.currentSessionChild
}

func (w *Workbench) bindHostRPC(client gateway.HostRPCPort) {
	if client == nil {
		return
	}
	client.SetHostCapabilities([]string{"terminal", "browser", "board"})
	client.OnHostRequest(w.handleHostRequest)
}

func (w *Workbench) handleHostRequest(req gateway.HostRequest) gateway.HostResponse {
	if strings.HasPrefix(req.Call.Op, "terminal.") && w.terminal != nil {
		return w.terminal.HandleHostRequest(req)
	}
	if strings.HasPrefix(req.Call.Op, "browser.") && w.browser != nil {
		return w.browser.HandleHostRequest(req)
	}
	if strings.HasPrefix(req.Call.Op, "board.") {
		return w.boardPanel.HandleHostRequest(req)
	}
	return gateway.HostResultErr(req.ID, "unsupported", "Unsupported host operation: "+req.Call.Op)
}

func (w *Workbench) sessionChildren(sessionID string) []sidebar.Child {
	var out []sidebar.Child
	if w.terminal != nil {
		for _, p := range w.terminal.PanesOf(sessionID) {
			out = append(out, sidebar.Child{Kind: sidebar.ChildTerminal, ID: p.ID, Label: p.Title})
		}
	}
	if w.browser != nil {
		for _, t := range w.browser.TabsOf(sessionID) {
			out = append(out, sidebar.Child{Kind: sidebar.ChildBrowser, ID: t.ID, Label: t.Title})
		}
	}
	return out
}

func (w *Workbench) sessionChildrenKey() string {
	if w.terminal != nil {
		w.terminal.Rev.Get()
	}
	if w.browser != nil {
		w.browser.Rev.Get()
	}
	var lines []string
	collect := func(id string) {
		for _, c := range w.sessionChildren(id) {
			lines = append(lines, id+"\x00"+c.Kind+"\x00"+c.ID+"\x00"+c.Label)
		}
	}
	for i := range w.hub.Sessions {
		collect(w.hub.Sessions[i].ID)
	}
	for id := range w.hub.Drafts {
		collect(id)
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

func (w *Workbench) currentSessionChild() string {
	active := w.activeSessionID.Get()
	if w.terminal != nil && w.terminal.Open.Get() && w.terminal.ActiveSession.Get() == active {
		return sidebar.ChildTerminal + ":" + w.terminal.ActivePaneID.Get()
	}
	if w.browser != nil && w.browser.Open.Get() && w.browser.ActiveSession.Get() == active {
		return sidebar.ChildBrowser + ":" + w.browser.ActiveTabID.Get()
	}
	return ""
}

func (w *Workbench) openSessionChild(sessionID, kind, id string) {
	w.hub.SelectSession(sessionID)
	switch kind {
	case sidebar.ChildTerminal:
		if w.terminal == nil {
			return
		}
		w.closeBrowserPanel()
		w.terminal.SelectTab(sessionID, id)
		cwd := w.hub.DefaultCwd
		if sess, ok := w.hub.SessionByID(sessionID); ok && sess.Cwd != "" {
			cwd = sess.Cwd
		}
		w.terminal.EnsureOpen(sessionID, cwd)
	case sidebar.ChildBrowser:
		if w.browser == nil {
			return
		}
		w.browser.SelectTab(sessionID, id)
		w.browser.EnsureOpen(sessionID)
	}
}

func (w *Workbench) closeSessionChild(sessionID, kind, id string) {
	switch kind {
	case sidebar.ChildTerminal:
		if w.terminal == nil {
			return
		}
		item := session.TerminalWorkItem(session.TerminalSubject{TerminalID: id}, func(string) (session.TerminalSnapshot, bool) {
			for _, snap := range w.hub.Hooks.ListTerminals(sessionID) {
				if snap.ID == id {
					return snap, true
				}
			}
			return session.TerminalSnapshot{}, false
		}, 0)
		if item.CanStop {
			w.hub.RequestStop(sessionID, item)
			return
		}
		w.terminal.CloseTab(sessionID, id)
	case sidebar.ChildBrowser:
		if w.browser != nil {
			w.browser.CloseTab(sessionID, id)
		}
	}
}
