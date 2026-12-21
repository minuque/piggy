package nativeui

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/contextview"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/sessiontree"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
)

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
			b := w.hub.PeekBucket(sessionID)
			return b != nil && b.LiveRunning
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
	w.sidebar.ChildrenOf = w.sessionChildren
	w.sidebar.CurrentChild = w.currentSessionChild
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
	var b strings.Builder
	for _, s := range w.hub.AllSessions() {
		for _, c := range w.sessionChildren(s.ID) {
			b.WriteString(s.ID + "\x00" + c.Kind + "\x00" + c.ID + "\x00" + c.Label + "\n")
		}
	}
	return b.String()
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

func (w *Workbench) closeSessionChild(sessionID, kind, id string) {
	switch kind {
	case sidebar.ChildTerminal:
		if w.terminal != nil {
			w.terminal.CloseTab(sessionID, id)
		}
	case sidebar.ChildBrowser:
		if w.browser != nil {
			w.browser.CloseTab(sessionID, id)
		}
	}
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

func (w *Workbench) bindHostRPC(client gateway.HostRPCPort) {
	if client == nil {
		return
	}
	client.SetHostCapabilities([]string{"terminal", "browser"})
	client.OnHostRequest(w.handleHostRequest)
}

func (w *Workbench) handleHostRequest(req gateway.HostRequest) gateway.HostResponse {
	if strings.HasPrefix(req.Call.Op, "terminal.") && w.terminal != nil {
		return w.terminal.HandleHostRequest(req)
	}
	if strings.HasPrefix(req.Call.Op, "browser.") && w.browser != nil {
		return w.browser.HandleHostRequest(req)
	}
	return gateway.HostResultErr(req.ID, "unsupported", "Unsupported host operation: "+req.Call.Op)
}

func (w *Workbench) toggleTerminal() {
	if w.terminal == nil {
		return
	}
	sid := w.activeSessionID.Peek()
	cwd := w.headerCwdPath.Peek()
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

func (w *Workbench) viewTerminalDot() {
	ui.Dynamic(func() {
		if w.terminal.RunningCount(w.activeSessionID.Get()) == 0 {
			return
		}
		viewSwitchDot()
	})
}

func (w *Workbench) viewBrowserDot() {
	ui.Dynamic(func() {
		if w.browser.TabCount(w.activeSessionID.Get()) == 0 {
			return
		}
		viewSwitchDot()
	})
}

func viewSwitchDot() {
	ui.Box().Style(
		style.Position(style.Absolute),
		style.Top(-3),
		style.Right(-3),
		style.Width(8),
		style.Height(8),
		style.Radius(999),
		style.Background(theme.Cyan),
		style.BorderWidth(2),
		style.BorderColor(style.Palette.Background),
		style.NoShrink(true),
	)
}

func (w *Workbench) terminalOpen() bool {
	return w.terminal != nil && w.terminal.Open.Get()
}

func (w *Workbench) viewTerminal() {
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), w.viewEnter()).Children(func() {
		terminalpanel.View(
			w.themeState,
			w.terminal,
			func() string { return w.activeSessionID.Peek() },
			func() string {
				if cwd := w.headerCwdPath.Peek(); cwd != "" {
					return cwd
				}
				if w.hub != nil {
					return w.hub.DefaultCwd
				}
				return ""
			},
		)
	})
}

func (w *Workbench) viewMain() {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		w.viewEnter(),
	).Children(func() {
		w.chatArea = ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0)).Focusable().TabStop(false).
			OnKey(func(ev ui.KeyEvent) bool { return w.handleChatKey(ev) }).
			ObserveInput(func(ev ui.InputEvent) { w.handleChatInput(ev) })
		w.chatArea.Children(func() {
			dockHeightSig := ui.NewSignal(float32(0))
			var pickFolder func()
			if w.pickDirectory != nil {
				pickFolder = w.pickAndAddWorkspace
			}
			transcript.View(w.themeState, w.transcript, w.hub, dockHeightSig.Get, pickFolder)

			dock := ui.Column().Key("dock").Style(
				style.Position(style.Absolute),
				style.Left(theme.ScrollTrack),
				style.Right(theme.ScrollTrack),
				style.Bottom(0),
			)
			dock.Children(func() {
				ui.Box().Style(
					style.Width(style.Fill),
					style.Height(dockFade),
					style.Justify(style.Center),
					style.Align(style.Center),
					ui.GradientFill(ui.LinearGradient{
						Angle: 180,
						From:  style.Palette.Background.Alpha(0),
						To:    style.Palette.Background,
					}),
				).PassThrough(true).Children(func() {
					transcript.ScrollToEndButton(w.themeState, w.transcript, w.hub)
				})
				ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.Background)).Children(func() {
					ui.Show(w.sessionTree.Open.Get, func() {
						sessiontree.View(w.themeState, w.sessionTree, w.hub)
					})
					ui.Show(w.board.HasActive, func() {
						board.View(w.themeState, w.board, w.hub)
					})

					w.viewDockNotices()
					board.ViewExtensionStatus(w.themeState, w.board, w.hub)
					composer.View(w.themeState, w.composer, w.hub, composer.Actions{
						HasPickFiles:      w.pickFiles != nil,
						PickFiles:         w.pickAndStageFiles,
						SessionDragged:    w.sidebar.SessionDragged,
						RenderContextRing: func() { contextview.Ring(w.themeState, w.contextView, w.hub) },
						PreviewImages:     w.previewImages,
						OpenProviders:     func() { w.settings.OpenPage(w.hub) },
					})
					contextview.PreviewDialog(w.themeState, w.contextView, w.hub)
				})
			})
			dockSize := dock.Size()
			ui.Watch(func() float32 { return dockSize.Get().Height }, func(h, _ float32) {
				if h > 0 {
					dockHeightSig.Set(h)
				}
			})
		})
	})
}

func (w *Workbench) dropSessionReference(meta gateway.SessionMetadata, at ui.Point) {
	if !w.chatArea.Valid() || !w.chatArea.Bounds().Contains(at) {
		return
	}
	w.sidebar.RestoreSelectionForDrag(w.hub, meta.ID)
	if meta.ID == w.hub.ActiveSessionID {
		return
	}
	if cur, ok := w.hub.SessionByID(meta.ID); ok {
		meta = cur
	}
	w.composer.AppendSessionReference(w.hub, meta.ID, w.hub.SessionTitle(meta))
}
