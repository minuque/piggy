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
	dockFoldWidth        = 800
	dockMinWidth         = 320
	dockMainMinWidth     = 360
	dockDefaultShare     = 50
	sidebarAutoFoldWidth = 860
	sidebarDockFoldWidth = 1040
)

type dockState struct {
	share      *ui.Signal[float32]
	full       *ui.Signal[bool]
	frameW     *ui.Signal[float32]
	lastShown  *ui.Signal[dockView]
	sbAutoFold bool
	sbPinned   bool
}

func newDockState() dockState {
	return dockState{
		share:     ui.NewSignal(float32(dockDefaultShare)),
		full:      ui.NewSignal(false),
		frameW:    ui.NewSignal(float32(0)),
		lastShown: ui.NewSignal(dockNone),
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

func (w *Workbench) shownDock() dockView {
	if v := w.currentDock(); v != dockNone {
		return v
	}
	return w.dock.lastShown.Get()
}

func (w *Workbench) cardWidth() float32 {
	return max(0, w.dock.frameW.Get()-2*framePad-w.sidebarSlot())
}

func (w *Workbench) dockNarrow() bool {
	width := w.cardWidth()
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
		w.side.contextView.Close()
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

func (w *Workbench) sidebarWantFold(frameW float32, dockOpen bool) bool {
	if frameW <= 0 {
		return false
	}
	if frameW < sidebarAutoFoldWidth {
		return true
	}
	return dockOpen && frameW < sidebarDockFoldWidth
}

func (w *Workbench) syncSidebarAutoFold(frameW float32, dockOpen bool) {
	w.dock.frameW.Set(frameW)
	wantFold := w.sidebarWantFold(frameW, dockOpen)
	if wantFold {
		if w.sidebar.Open.Peek() && !w.dock.sbPinned {
			w.sidebar.Open.Set(false)
			w.dock.sbAutoFold = true
		}
		return
	}
	w.dock.sbPinned = false
	if w.dock.sbAutoFold {
		w.dock.sbAutoFold = false
		if !w.sidebar.Open.Peek() {
			w.sidebar.Open.Set(true)
		}
	}
}

func (w *Workbench) toggleSidebar() {
	next := !w.sidebar.Open.Peek()
	w.dock.sbAutoFold = false
	w.dock.sbPinned = next && w.sidebarWantFold(w.dock.frameW.Peek(), w.currentDock() != dockNone)
	w.sidebar.Open.Set(next)
}

func clampedDockWidth(room, share float32) float32 {
	if room <= 0 {
		return 0
	}
	w := room * share / 100
	maxW := room - dockMainMinWidth
	if maxW < dockMinWidth {
		return max(0, room/2)
	}
	return min(max(w, dockMinWidth), maxW)
}

func (w *Workbench) viewDockedBody(actions workspace.Actions, slotAnim *ui.Animated) {
	closed := ui.NewMemo(func() bool { return w.currentDock() == dockNone })
	openAnim := ui.NewAnimated(ui.Untrack(func() float32 {
		if closed.Get() {
			return 0
		}
		return 1
	}), kit.DockAnim)
	gone := ui.NewMemo(func() bool { return closed.Get() && openAnim.Get() < 0.001 })
	var filled bool
	fills := ui.NewMemo(func() bool {
		if !closed.Get() {
			filled = w.dockFull()
		}
		return filled
	})
	fullAnim := ui.AnimateTo(func() float32 {
		if fills.Get() {
			return 1
		}
		return 0
	}, kit.SlotAnim)
	ui.Watch(closed.Get, func(none, _ bool) {
		if none {
			openAnim.Animate(0, kit.DockAnim)
			return
		}
		if openAnim.Peek() < 0.001 {
			if fills.Get() {
				fullAnim.Jump(1)
			} else {
				fullAnim.Jump(0)
			}
		}
		openAnim.Animate(1, kit.DockAnim)
	})
	ui.Watch(w.currentDock, func(v, _ dockView) {
		if v != dockNone {
			w.dock.lastShown.Set(v)
		}
	})
	ui.Watch(gone.Get, func(done, _ bool) {
		if done {
			w.dock.lastShown.Set(dockNone)
		}
	})

	row := ui.Row().Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinWidth(0),
		style.MinHeight(0),
		style.Align(style.Stretch),
	)
	settledRoom := func() float32 { return max(0, w.cardWidth()-2*theme.PaneBorder) }
	shownRoom := func() float32 { return max(0, settledRoom()+w.sidebarSlot()-slotAnim.Get()) }
	baseDockWidth := func() float32 {
		room := shownRoom()
		if room <= 0 {
			return 0
		}
		return clampedDockWidth(room, w.dock.share.Get())
	}
	targetDockWidth := func() float32 {
		room := shownRoom()
		if room <= 0 {
			return 0
		}
		base := baseDockWidth()
		return base + (room-base)*fullAnim.Get()
	}
	shownDockWidth := func() float32 {
		return targetDockWidth() * openAnim.Get()
	}
	divided := func() bool { return !gone.Get() && (closed.Get() || fullAnim.Get() < 0.999) }
	leftWidth := func() float32 {
		room := shownRoom()
		if room <= 0 {
			return 0
		}
		div := float32(0)
		if divided() {
			div = 1
		}
		return max(0, room-shownDockWidth()-div)
	}
	moving := ui.NewMemo(func() bool {
		return !slotAnim.Settled() || !openAnim.Settled() || !fullAnim.Settled()
	})
	var dockWidth float32
	settledDock := ui.NewMemo(func() float32 {
		if closed.Get() {
			return dockWidth
		}
		dockWidth = settledRoom()
		if !fills.Get() {
			dockWidth = clampedDockWidth(dockWidth, w.dock.share.Get())
		}
		return dockWidth
	}).Get
	chatNow := func() float32 {
		room := shownRoom()
		if gone.Get() {
			return room
		}
		return max(0, room-clampedDockWidth(room, w.dock.share.Get())*openAnim.Get()-1)
	}
	chatSettled := func() float32 {
		room := settledRoom()
		if closed.Get() {
			return room
		}
		return max(0, room-clampedDockWidth(room, w.dock.share.Get())-1)
	}
	chatColumnLeft := func(width float32) float32 {
		if column := w.themeState.ChatMaxWidth.Get(); column > 0 {
			return max(theme.Space6, (width-column)/2)
		}
		return theme.Space6
	}
	chatHeld := ui.NewMemo(func() bool {
		if !moving.Get() {
			return false
		}
		column := w.themeState.ChatMaxWidth.Get()
		wraps := column <= 0 || min(chatNow(), chatSettled()) < column+2*theme.Space6
		return wraps || fullAnim.Get() > 0
	})
	actions.PaneWidth = settledDock
	enter := actions.Enter
	actions.Enter = func() style.Attr {
		if openAnim.Peek() < 0.999 {
			return style.Of()
		}
		return enter()
	}
	chatHidden := func() bool {
		return !gone.Get() && fullAnim.Get() >= 0.999 && openAnim.Get() >= 0.999
	}

	row.Children(func() {
		ui.Box().Hidden(chatHidden).Style(
			style.Width(func() style.Length {
				if gone.Get() {
					return style.Fill
				}
				return style.Px(leftWidth())
			}),
			style.Grow(func() float32 {
				if gone.Get() {
					return 1
				}
				return 0
			}),
			style.NoShrink(func() bool { return !gone.Get() }),
			style.MinWidth(0),
			style.Height(style.Fill),
			style.MinHeight(0),
			style.Overflow(style.Clip),
		).Children(func() {
			ui.Column().Style(
				kit.SettledWidth(chatHeld.Get, chatSettled),
				style.X(func() float32 {
					if !chatHeld.Get() || closed.Get() && fills.Get() {
						return 0
					}
					return chatColumnLeft(chatNow()) - chatColumnLeft(chatSettled())
				}),
				style.Height(style.Fill),
				style.MinHeight(0),
			).Children(w.viewMain)
		})
		ui.Show(divided, func() {
			hovered := ui.NewSignal(false)
			var dragging bool
			var lastX float32
			ui.Box().Style(
				style.Width(1),
				style.NoShrink(true),
				style.Height(style.Fill),
				style.Background(func() style.Color {
					if hovered.Get() {
						return style.Palette.Accent
					}
					return style.Palette.Border
				}),
			)
			ui.Show(func() bool { return !closed.Get() && !w.dockFull() && fullAnim.Get() < 0.001 && openAnim.Get() > 0.999 }, func() {
				ui.Box().Key("dock-resize").Label(locales.DockResize()).Style(
					style.Position(style.Absolute),
					style.Left(func() style.Length { return style.Px(leftWidth() - 3) }),
					style.Top(0),
					style.Bottom(0),
					style.Width(6),
					style.ZIndex(10),
					style.Cursor(style.CursorResizeEW),
				).OnHover(hovered.Set).OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Clicks == 2 {
							w.dock.share.Set(dockDefaultShare)
							return
						}
						dragging = true
						lastX = ev.Window.X
					case ui.PointerMove:
						if !dragging {
							return
						}
						room := settledRoom()
						if room <= 0 {
							return
						}
						dx := ev.Window.X - lastX
						lastX = ev.Window.X
						curW := clampedDockWidth(room, w.dock.share.Peek())
						nextW := clampedDockWidth(room, (curW-dx)*100/room)
						w.dock.share.Set(nextW * 100 / room)
					case ui.PointerRelease, ui.PointerCancel:
						dragging = false
					}
				})
			})
		})
		ui.Show(func() bool { return !gone.Get() }, func() {
			ui.Box().Style(
				style.Width(func() style.Length {
					if openAnim.Get() >= 0.999 {
						return style.Fill
					}
					return style.Px(shownDockWidth())
				}),
				style.Grow(func() float32 {
					if openAnim.Get() >= 0.999 {
						return 1
					}
					return 0
				}),
				style.NoShrink(func() bool { return openAnim.Get() < 0.999 }),
				style.MinWidth(0),
				style.Height(style.Fill),
				style.MinHeight(0),
				style.Overflow(style.Clip),
			).Children(func() {
				ui.Column().Style(
					style.Width(func() style.Length {
						if openAnim.Get() >= 0.999 {
							return style.Fill
						}
						if tw := targetDockWidth(); tw > 0 {
							return style.Px(tw)
						}
						return style.Fill
					}),
					style.Height(style.Fill),
					style.MinHeight(0),
				).Children(func() {
					w.viewDockPane(actions, kit.SettledWidth(moving.Get, settledDock))
				})
			})
		})
	})
}

func (w *Workbench) viewDockPane(actions workspace.Actions, bodyWidth style.Attr) {
	ui.Show(func() bool { return w.shownDock() != dockNone }, func() {
		ui.Column().Key("right-dock-pane").Style(
			style.Width(style.Fill),
			style.Grow(1),
			style.MinWidth(0),
			style.MinHeight(0),
			style.Background(w.dockBackground),
		).Children(func() {
			w.viewDockHeader(actions)
			ui.Column().Style(
				bodyWidth,
				style.Grow(1),
				style.MinHeight(0),
			).Children(func() {
				ui.DynamicOn(func() dockView {
					if v := w.shownDock(); v != dockGit {
						return v
					}
					return dockFiles
				}, func(v dockView) {
					switch v {
					case dockSideChat:
						w.viewSideChat()
					case dockBoard:
						boardpanel.View(w.boardPanel)
					case dockBrowser:
						browserpanel.View(w.themeState, w.browser, func() string { return w.activeSessionID.Peek() })
					case dockTerminal:
						w.viewTerminal()
					case dockFiles:
						workspace.Body(w.themeState, w.workspace, w.hub, actions)
					}
				})
			})
		})
	})
}

func (w *Workbench) dockBackground() style.Color {
	if w.shownDock() == dockTerminal {
		return theme.TerminalBg()
	}
	return style.Transparent
}
