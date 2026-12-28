package nativeui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

type dockView int

const (
	dockNone dockView = iota
	dockFiles
	dockGit
	dockTerminal
	dockBrowser
	dockBoard
	dockSideChat
)

const (
	dockFoldWidth    = 760
	dockMinWidth     = 320
	dockMainMinWidth = 360
	dockDefaultShare = 50
)

type dockState struct {
	share *ui.Signal[float32]
	full  *ui.Signal[bool]
	cardW *ui.Signal[float32]
}

func newDockState() dockState {
	return dockState{
		share: ui.NewSignal(float32(dockDefaultShare)),
		full:  ui.NewSignal(false),
		cardW: ui.NewSignal(float32(0)),
	}
}

func (w *Workbench) currentDock() dockView {
	switch {
	case w.side.open.Get():
		return dockSideChat
	case w.boardPanel.Open.Get():
		return dockBoard
	case w.browser != nil && w.browser.Open.Get():
		return dockBrowser
	case w.terminal != nil && w.terminal.Open.Get():
		return dockTerminal
	case w.workspace != nil && w.workspace.Open.Get():
		if w.workspace.ActiveTab.Get() == workspace.TabGit {
			return dockGit
		}
		return dockFiles
	}
	return dockNone
}

func (w *Workbench) dockNarrow() bool {
	width := w.dock.cardW.Get()
	return width > 0 && width < dockFoldWidth
}

func (w *Workbench) dockFull() bool {
	return w.currentDock() != dockNone && (w.dock.full.Get() || w.dockNarrow())
}

func (w *Workbench) closeOtherPanels(keep dockView) {
	if keep != dockNone {
		w.daily.Close()
	}
	if keep != dockSideChat {
		w.side.open.Set(false)
	}
	if keep != dockBoard {
		w.boardPanel.Close()
	}
	if keep != dockBrowser {
		w.closeBrowserPanel()
	}
	if keep != dockTerminal {
		w.closeTerminalPanel()
	}
	if keep != dockFiles && keep != dockGit && w.workspace != nil {
		w.workspace.Close()
	}
}

func (w *Workbench) openDock(v dockView) {
	if v == dockSideChat {
		w.openSideChat("")
		return
	}
	w.closeOtherPanels(v)
	switch v {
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
			w.terminal.EnsureOpen(w.activeSessionID.Peek(), w.panelCwd())
		}
	case dockBrowser:
		if w.browser != nil {
			w.browser.EnsureOpen(w.activeSessionID.Peek())
		}
	case dockBoard:
		w.boardPanel.Show()
	}
}

func (w *Workbench) closeDock() {
	w.closeOtherPanels(dockNone)
	w.dock.full.Set(false)
}

func (w *Workbench) toggleDock(v dockView) {
	if v == dockGit && w.workspace != nil && !w.workspace.GitRepo.Peek() {
		v = dockFiles
	}
	if w.currentDock() == v {
		w.closeDock()
		return
	}
	w.openDock(v)
}

func (w *Workbench) toggleTerminal() { w.toggleDock(dockTerminal) }

func (w *Workbench) toggleBrowser() { w.toggleDock(dockBrowser) }

func (w *Workbench) revealComposer() { w.dock.full.Set(false) }

func (w *Workbench) showChat() {
	w.daily.Close()
	if w.dockNarrow() {
		w.closeDock()
		return
	}
	w.revealComposer()
}

func (w *Workbench) panelCwd() string {
	if cwd := w.header.CwdPath.Peek(); cwd != "" {
		return cwd
	}
	if w.hub != nil {
		return w.hub.DefaultCwd
	}
	return ""
}

func (w *Workbench) watchDock() {
	claim := func(open func() bool, v func() dockView) {
		ui.Watch(open, func(on, _ bool) {
			if on {
				w.closeOtherPanels(v())
			}
		})
	}
	if w.terminal != nil {
		claim(w.terminal.Open.Get, func() dockView { return dockTerminal })
	}
	if w.browser != nil {
		claim(w.browser.Open.Get, func() dockView { return dockBrowser })
	}
	if w.workspace != nil {
		claim(w.workspace.Open.Get, func() dockView { return dockFiles })
	}
	claim(w.boardPanel.Open.Get, func() dockView { return dockBoard })
	claim(w.side.open.Get, func() dockView { return dockSideChat })
	ui.Watch(w.daily.Open.Get, func(open, _ bool) {
		if open {
			w.closeDock()
		}
		w.sidebar.SyncSelection(w.hub)
	})
	ui.Watch(func() bool { return w.currentDock() == dockNone }, func(none, _ bool) {
		if none {
			w.dock.full.Set(false)
		}
	})
}

func (w *Workbench) viewDockedBody(actions workspace.Actions) {
	full := ui.NewMemo(w.dockFull)
	closed := ui.NewMemo(func() bool { return w.currentDock() == dockNone })
	pane := func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0)).Children(func() {
			w.viewDockPane(actions)
		})
	}
	ui.Show(full.Get, pane, func() {
		ui.SplitPercent(w.dock.share, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0)).Children(w.viewMain)
		}, pane).
			Second().
			Reset(dockDefaultShare).
			Limits(ui.SplitLimits{FirstMin: dockMainMinWidth, SecondMin: dockMinWidth}).
			Collapsed(closed.Get).
			Label(locales.DockResize).
			Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	})
}

func (w *Workbench) viewDockPane(actions workspace.Actions) {
	ui.Show(func() bool { return w.currentDock() != dockNone }, func() {
		ui.Column().Key("right-dock-pane").Style(
			style.Width(style.Fill),
			style.Grow(1),
			style.MinWidth(0),
			style.MinHeight(0),
			w.viewEnter(),
		).Children(func() {
			w.viewDockHeader()
			ui.Show(w.side.open, w.viewSideChat)
			ui.Show(w.boardPanel.Open, func() {
				boardpanel.View(w.boardPanel)
			}, func() {
				ui.Show(func() bool { return w.browser != nil && w.browser.Open.Get() }, func() {
					browserpanel.View(w.themeState, w.browser, func() string { return w.activeSessionID.Peek() })
				}, func() {
					ui.Show(w.terminalOpen, w.viewTerminal, func() {
						if w.workspace != nil {
							ui.Show(w.workspace.Open, func() {
								workspace.Body(w.themeState, w.workspace, w.hub, actions)
							})
						}
					})
				})
			})
		})
	})
}

func (w *Workbench) viewDockHeader() {
	ui.Row().Key("right-dock-header").Style(
		style.Width(style.Fill),
		style.Height(theme.ControlLG),
		style.NoShrink(true),
		style.Padding(0, theme.Space2),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		title := func(label func() string) {
			ui.Text(label).Style(
				style.FontSize(w.themeState.UISize),
				style.FontWeight(theme.WeightSemibold),
				style.NoShrink(true),
			)
		}
		ui.DynamicOn(w.currentDock, func(v dockView) {
			switch v {
			case dockFiles, dockGit:
				workspace.Header(w.themeState, w.workspace, w.hub)
			case dockTerminal:
				title(locales.TerminalToggle)
			case dockBrowser:
				title(locales.BrowserToggle)
			case dockBoard:
				title(locales.BoardTitle)
			case dockSideChat:
				ui.Text(w.side.title.Get).Style(
					style.FontSize(w.themeState.UISize),
					style.FontWeight(theme.WeightSemibold),
					style.SingleLine(true),
					style.MinWidth(0),
					style.Shrink(1),
				)
			}
		})
		ui.Box().Style(style.Grow(1), style.MinWidth(0))
		ui.Show(w.side.open, w.viewSideChatActions)
		ui.Show(func() bool { return !w.dockNarrow() }, func() {
			ui.Show(w.dock.full, func() {
				dockButton("minimize-2", locales.DockRestore, func() { w.dock.full.Set(false) }).Key("dock-restore")
			}, func() {
				dockButton("maximize-2", locales.DockExpand, func() { w.dock.full.Set(true) }).Key("dock-expand")
			})
		})
		theme.SmallCloseButton(locales.DockClose()).Key("dock-close").OnClick(w.closeDock)
	})
}

func dockButton(icon string, label func() string, onClick func()) ui.Element {
	btn := kit.SquareButton(label, theme.ControlSM).OnClick(onClick)
	btn.Children(func() {
		theme.StaticIconFor(btn, icon, theme.IconMD, style.Palette.TextMuted, style.Palette.Text)
	})
	return btn
}
