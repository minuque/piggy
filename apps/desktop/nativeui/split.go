package nativeui

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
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
		OnCiteElement: func(sessionID, tabID, pageURL, selector, summary string) {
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
			if w.workspace != nil {
				w.workspace.Close()
			}
			if w.composer != nil {
				w.composer.AppendTerminalReference(w.hub, sessionID, termID, title, text)
			}
		},
	}
}

func (w *Workbench) bindHostRPC(client GatewayClient) {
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

func (w *Workbench) viewTerminalToggle() {
	if w.terminal == nil {
		return
	}
	activeFn := func() bool { return w.terminal.Open.Get() }
	btn := ui.ButtonBase().Key("view-terminal").Label(locales.TerminalToggle).Tooltip(locales.TerminalToggle).Style(
		style.MinWidth(30),
		style.Height(30),
		style.Padding(0, 8),
		style.Radius(9),
		style.Gap(5),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Background(func() style.Color {
			if activeFn() {
				return theme.SelectedBg
			}
			return style.Transparent
		}),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(w.toggleTerminal)
	btn.Children(func() {
		ui.Dynamic(func() {
			col := style.Palette.TextMuted
			if activeFn() {
				col = style.Palette.Accent
			}
			theme.StaticIcon("terminal", 14, col)
			if n := w.terminal.RunningCount(w.activeSessionID.Get()); n > 0 {
				ui.Box().Style(style.Width(5), style.Height(5), style.Radius(999), style.Background(theme.Cyan), style.NoShrink(true))
				if n > 1 {
					ui.Text(strconv.Itoa(n)).Style(
						style.Font(w.themeState.MonoFont),
						style.FontSize(11),
						style.TextColor(theme.Cyan),
					)
				}
			}
		})
	})
}

func (w *Workbench) viewBrowserToggle() {
	if w.browser == nil {
		return
	}
	activeFn := func() bool { return w.browser.Open.Get() }
	btn := ui.ButtonBase().Key("view-browser").Label(locales.BrowserToggle).Tooltip(locales.BrowserToggle).Style(
		style.MinWidth(30),
		style.Height(30),
		style.Padding(0, 8),
		style.Radius(9),
		style.Gap(5),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Background(func() style.Color {
			if activeFn() {
				return theme.SelectedBg
			}
			return style.Transparent
		}),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(w.toggleBrowser)
	btn.Children(func() {
		ui.Dynamic(func() {
			col := style.Palette.TextMuted
			if activeFn() {
				col = style.Palette.Accent
			}
			theme.StaticIcon("globe", 14, col)
			if n := w.browser.TabCount(w.activeSessionID.Get()); n > 0 {
				ui.Box().Style(style.Width(5), style.Height(5), style.Radius(999), style.Background(style.Palette.Accent), style.NoShrink(true))
				if n > 1 {
					ui.Text(strconv.Itoa(n)).Style(
						style.Font(w.themeState.MonoFont),
						style.FontSize(11),
						style.TextColor(style.Palette.Accent),
					)
				}
			}
		})
	})
}

func (w *Workbench) viewRightBrowser() {
	if w.browser == nil {
		return
	}
	ui.Show(w.browser.Open, func() {
		browserpanel.View(w.themeState, w.browser, func() string { return w.activeSessionID.Peek() })
	})
}

func (w *Workbench) viewBottomTerminal() {
	if w.terminal == nil {
		return
	}
	ui.Show(w.terminal.Open, func() {
		ui.Box().Style(
			style.Width(style.Fill),
			style.NoShrink(true),
			style.Radius(12),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Overflow(style.Clip),
		).Children(func() {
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
	})
}

func (w *Workbench) viewMain(slotW func() float32) {
	ui.Column().Style(
		style.Grow(1),
		style.Height(style.Fill),
		style.MinHeight(0),
		style.Background(style.Palette.Background),
		style.Radius(12),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	).Children(func() {
		w.viewHeader(slotW)
		w.viewBanners()

		ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0)).Children(func() {
			dockHeightSig := ui.NewSignal(float32(0))
			transcript.View(w.themeState, w.transcript, w.hub, dockHeightSig.Get)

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
					transcript.ScrollToEndButton(w.transcript)
				})
				ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.Background)).Children(func() {
					ui.Show(w.board.HasActive, func() {
						board.View(w.themeState, w.board, w.hub)
					})

					board.ViewExtensionStatus(w.themeState, w.board, w.hub)
					composer.View(w.themeState, w.composer, w.hub, composer.Actions{
						HasPickFiles: w.pickFiles != nil,
						PickFiles:    w.pickAndStageFiles,
					})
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
