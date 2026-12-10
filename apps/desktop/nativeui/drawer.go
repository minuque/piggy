package nativeui

import (
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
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
		OpenExternal: w.openExternal,
		ViewSwitch:   w.viewSwitch,
		Enter:        w.viewEnter,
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
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Align(style.Center),
		style.NoShrink(true),
	).Children(func() {
		browserOpen := func() bool { return w.browser != nil && w.browser.Open.Get() }
		closeBrowser := func() {
			if w.browser != nil {
				w.browser.Open.Set(false)
			}
		}
		if w.workspace != nil {
			ui.Show(func() bool { return w.headerCwdPath.Get() != "" }, func() {
				viewSwitchButton("view-chat", "message-square", locales.WorkspaceChat, func() bool {
					return !browserOpen() && !w.workspace.Open.Get()
				}, func() {
					closeBrowser()
					w.workspace.Close()
				}, nil)
				viewSwitchButton("view-files", "folder", locales.WorkspaceFiles, func() bool {
					return !browserOpen() && w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabFiles
				}, func() {
					closeBrowser()
					w.workspace.ShowTab(w.hub, workspace.TabFiles)
				}, nil)
				viewSwitchButton("view-git", "git-compare", locales.WorkspaceGit, func() bool {
					return !browserOpen() && w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabGit
				}, func() {
					closeBrowser()
					w.workspace.ShowTab(w.hub, workspace.TabGit)
				}, w.viewGitTotals)
			})
		}
		if w.terminal != nil {
			ui.Box().Style(style.Width(30), style.Height(26), style.NoShrink(true)).Children(func() {
				viewSwitchButton("view-terminal", "terminal", locales.TerminalToggle, func() bool { return w.terminal.Open.Get() }, w.toggleTerminal, nil)
				w.viewTerminalDot()
			})
		}
		if w.browser != nil {
			ui.Box().Style(style.Width(30), style.Height(26), style.NoShrink(true)).Children(func() {
				viewSwitchButton("view-browser", "globe", locales.BrowserToggle, browserOpen, w.toggleBrowser, nil)
				w.viewBrowserDot()
			})
		}
	})
}

func viewSwitchButton(key, icon string, labelFn func() string, activeFn func() bool, onClick func(), extra func()) {
	btn := ui.ButtonBase().Key(key).Label(labelFn).Tooltip(labelFn).Style(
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
				return theme.SelectedBg
			}
			return style.Transparent
		}),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(onClick)
	btn.Children(func() {
		theme.GlyphForFunc(btn, func() string { return icon }, 16, func() style.Color {
			if activeFn() {
				return style.Palette.Accent
			}
			return style.Palette.TextMuted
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
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Overflow(style.Clip),
		).Children(func() {
			ui.Show(func() bool { return !browserOpen() && w.workspace.Open.Get() }, func() {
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
					ui.Show(w.workspace.Open, func() {
						workspace.Body(w.themeState, w.workspace, w.hub, actions)
					}, func() {
						w.viewMain()
					})
				})
			})
		})
		w.viewBottomTerminal()
		if w.browser != nil {
			browserpanel.ViewStaged(w.browser)
		}
	})
}

var viewEnterTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}

func (w *Workbench) viewEnter() style.Attr {
	cur := w.mainPanelView()
	dx := float32(24)
	if cur < w.shownPanel {
		dx = -dx
	}
	w.shownPanel = cur
	return style.Of(ui.Animate(viewEnterTx), style.Enter(style.Opacity(0), style.X(dx)))
}
