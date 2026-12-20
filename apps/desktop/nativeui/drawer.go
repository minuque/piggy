package nativeui

import (
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

func (w *Workbench) workspaceActions(slotW func() float32) workspace.Actions {
	return workspace.Actions{
		Window: w.window,
		HeaderLeftPad: func(b ui.TitleBar) float32 {
			toggleRight := w.toggleLeft(b) + w.sidebar.ToggleWidth.Get()
			return max(float32(8), toggleRight+8-(framePad+slotW()+panelBorder))
		},
		CiteFile: func(relPath string) {
			w.workspace.Close()
			w.composer.AppendReference(w.hub, relPath)
		},
		CopyText: func(text string) {
			mygo.Clipboard.WriteText(text)
		},
		OpenExternal:  w.openExternal,
		OpenPath:      w.openPath,
		PickDirectory: w.pickAndAddWorkspace,
		ViewSwitch:    w.viewSwitch,
		Enter:         w.viewEnter,
	}
}

func (w *Workbench) syncWorkspaceState(cwd, prevPhase, nextPhase string) {
	if w.workspace == nil {
		return
	}
	w.workspace.SyncWorkspace(w.hub, cwd)
	if prevPhase == "turn" && nextPhase != "turn" {
		w.workspace.RefreshGitSummary(w.hub)
	}
}

func (w *Workbench) viewSwitch() {
	ui.Row().Key("view-switch").Style(
		style.Padding(2),
		style.Gap(2),
		style.Radius(9),
		style.Background(theme.RaisedTrack),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Align(style.Center),
		style.NoShrink(true),
	).Children(func() {
		browserOpen := func() bool { return w.browser != nil && w.browser.Open.Get() }
		overlayOpen := func() bool { return browserOpen() || w.terminalOpen() }
		closeBrowser := func() {
			w.closeBrowserPanel()
			w.closeTerminalPanel()
		}
		if w.workspace != nil {
			ui.Show(func() bool { return w.headerCwdPath.Get() != "" }, func() {
				w.viewSwitchButton("view-chat", "piggy.view.chat", "message-square", locales.WorkspaceChat, func() bool {
					return !overlayOpen() && !w.workspace.Open.Get()
				}, func() {
					closeBrowser()
					w.workspace.Close()
				}, nil, nil)
				w.viewSwitchButton("view-files", "piggy.view.files", "folder", locales.WorkspaceFiles, func() bool {
					return !overlayOpen() && w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabFiles
				}, func() {
					closeBrowser()
					w.workspace.ShowTab(w.hub, workspace.TabFiles)
				}, nil, nil)
				ui.Show(w.workspace.GitRepo.Get, func() {
					w.viewSwitchButton("view-git", "piggy.view.git", "git-compare", locales.WorkspaceGit, func() bool {
						return !overlayOpen() && w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabGit
					}, func() {
						closeBrowser()
						w.workspace.ShowTab(w.hub, workspace.TabGit)
					}, nil, w.viewGitTotals)
				})
			})
		}
		if w.terminal != nil {
			w.viewSwitchButton("view-terminal", "piggy.terminal.toggle", "terminal", locales.TerminalToggle, func() bool { return w.terminal.Open.Get() }, w.toggleTerminal, w.viewTerminalDot, nil)
		}
		if w.browser != nil {
			w.viewSwitchButton("view-browser", "piggy.browser.toggle", "globe", locales.BrowserToggle, browserOpen, w.toggleBrowser, w.viewBrowserDot, nil)
		}
	})
}

func (w *Workbench) viewSwitchButton(key, binding, icon string, labelFn func() string, activeFn func() bool, onClick func(), iconBadge func(), extra func()) {
	btn := ui.ButtonBase().Key(key).Label(labelFn).Style(
		style.MinWidth(30),
		style.Height(26),
		style.Padding(0, 7),
		style.Radius(7),
		style.Gap(5),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Background(func() style.Color {
			if activeFn() {
				return theme.RaisedBg
			}
			return style.Transparent
		}),
		theme.RaisedHover(activeFn),
		theme.RaisedLift(activeFn),
	).OnClick(onClick)
	theme.ShortcutTooltip(w.themeState, btn, labelFn, kit.KeybindingHint(w.hub.KeyFor, binding))
	btn.Children(func() {
		ui.Box().Style(style.Width(16), style.Height(16), style.NoShrink(true)).Children(func() {
			theme.GlyphForFunc(btn, func() string { return icon }, 16, func() style.Color {
				if activeFn() {
					return style.Palette.Accent
				}
				return style.Palette.TextMuted
			})
			if iconBadge != nil {
				iconBadge()
			}
		})
		if extra != nil {
			extra()
		}
	})
}

func (w *Workbench) viewGitTotals() {
	ui.Dynamic(func() {
		diff := w.workspace.GitDiff.Get()
		if diff == nil || len(diff.Files) == 0 {
			return
		}
		added, deleted := 0, 0
		for _, f := range diff.Files {
			if f.Added != nil {
				added += *f.Added
			}
			if f.Deleted != nil {
				deleted += *f.Deleted
			}
		}
		count := func(text string, col style.Color) {
			ui.Text(text).Style(
				style.Font(w.themeState.MonoFont),
				style.FontSize(11.5),
				style.TextColor(col),
			)
		}
		if added == 0 && deleted == 0 {
			count(strconv.Itoa(len(diff.Files)), style.Palette.TextMuted)
			return
		}
		if added > 0 {
			count("+"+strconv.Itoa(added), style.Palette.Success)
		}
		if deleted > 0 {
			count("-"+strconv.Itoa(deleted), theme.DangerSolid)
		}
	})
}

func (w *Workbench) viewMainWithWorkspace(slotW func() float32) {
	actions := w.workspaceActions(slotW)
	browserOpen := func() bool { return w.browser != nil && w.browser.Open.Get() }
	ui.Column().Style(
		style.Grow(1),
		style.Height(style.Fill),
		style.MinWidth(0),
		style.MinHeight(0),
		style.Gap(framePad),
	).Children(func() {
		ui.Column().Key("main-card").Style(
			style.Grow(1),
			style.Width(style.Fill),
			style.MinWidth(0),
			style.MinHeight(0),
			style.Background(style.Palette.Background),
			style.Radius(12),
			theme.GlassPane(theme.GlassMaterial(w.themeState)),
			style.Overflow(style.Clip),
		).Children(func() {
			ui.Show(func() bool { return !browserOpen() && !w.terminalOpen() && w.workspace.Open.Get() }, func() {
				workspace.Header(w.themeState, w.workspace, w.hub, actions)
			}, func() {
				w.viewHeader(slotW)
			})
			ui.Column().Style(
				style.Grow(1),
				style.Width(style.Fill),
				style.MinHeight(0),
				style.Overflow(style.Clip),
			).Children(func() {
				ui.Show(browserOpen, func() {
					ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), w.viewEnter()).Children(func() {
						browserpanel.View(w.themeState, w.browser, func() string { return w.activeSessionID.Peek() })
					})
				}, func() {
					ui.Show(w.terminalOpen, func() {
						w.viewTerminal()
					}, func() {
						ui.Show(w.workspace.Open, func() {
							workspace.Body(w.themeState, w.workspace, w.hub, actions)
						}, func() {
							w.viewMain()
						})
					})
				})
			})
		})
		if w.browser != nil {
			browserpanel.ViewStaged(w.browser)
		}
	})
}

var viewEnterTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}

func (w *Workbench) viewEnter() style.Attr {
	cur := w.currentPanelView()
	dx := float32(24)
	if cur < w.shownPanel {
		dx = -dx
	}
	w.shownPanel = cur
	return style.Of(ui.Animate(viewEnterTx), style.Enter(style.Opacity(0), style.X(dx)))
}
