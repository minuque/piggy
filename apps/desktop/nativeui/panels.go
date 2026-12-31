package nativeui

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
)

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
		OnCiteElement: func(sessionID, tabID, pageURL, selector, summary string, dest kit.CiteDest) {
			w.citeInto(dest, func(c *composer.State, hub *session.Hub) {
				c.AppendBrowserReference(hub, sessionID, tabID, pageURL, selector, summary)
			})
		},
		OnCitePage: func(sessionID, tabID, pageURL, title string) {
			w.citeInto(kit.CiteDest{}, func(c *composer.State, hub *session.Hub) {
				c.AppendPageReference(hub, sessionID, tabID, pageURL, title)
			})
		},
		CanAttach: func() bool { return w.transcript.CanAttach() },
		OnAnnotate: func(title string, picture ui.ImageSource) {
			w.annotateCapture(title, "page", picture)
		},
		Notify: w.notices.FromHub,
		Side:   w.sideCite(),
		Drags:  w.cites,
	}

	w.terminal = terminalpanel.NewState()
	w.composer.FocusTaken = w.renaming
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
		OnCiteTerminal: func(sessionID, termID, title, text string, dest kit.CiteDest) {
			w.citeInto(dest, func(c *composer.State, hub *session.Hub) {
				c.AppendTerminalReference(hub, sessionID, termID, title, text)
			})
		},
		Side:  w.sideCite(),
		Drags: w.cites,
	}
	w.initBoardPanel()
	w.sidebar.ChildrenOf = w.sessionChildren
	w.sidebar.CurrentChild = w.currentSessionChild
}

func (w *Workbench) bindHostRPC(client gateway.HostRPCPort) {
	if client == nil {
		return
	}
	client.SetHostCapabilities([]string{"terminal", "browser", "board", "svg"})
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
	if req.Call.Op == "svg.check" {
		return w.checkSVG(req)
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
	if w.side.open.Get() {
		w.sidebar.SessionsRev.Get()
		return sidebar.ChildSideChat + ":" + w.side.hub.ActiveSessionID
	}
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
	case sidebar.ChildSideChat:
		w.openSideChat(id)
	case sidebar.ChildTerminal:
		if w.terminal == nil {
			return
		}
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
