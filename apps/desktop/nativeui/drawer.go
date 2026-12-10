package nativeui

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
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
	ui.Row().Style(style.Gap(6), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		if w.workspace != nil {
			ui.Show(func() bool { return w.headerCwdPath.Get() != "" }, func() {
				workspace.ViewSwitch(w.themeState, w.workspace, w.hub)
			})
		}
		w.viewTerminalToggle()
		w.viewBrowserToggle()
	})
}

func (w *Workbench) viewMainWithWorkspace(slotW func() float32) {
	actions := w.workspaceActions(slotW)
	ui.Column().Style(
		style.Grow(1),
		style.Height(style.Fill),
		style.MinWidth(0),
		style.MinHeight(0),
		style.Gap(framePad),
	).Children(func() {
		ui.Row().Style(
			style.Grow(1),
			style.Width(style.Fill),
			style.MinWidth(0),
			style.MinHeight(0),
			style.Gap(framePad),
		).Children(func() {
			ui.Show(w.workspace.Open, func() {
				ui.Box().Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					workspace.View(w.themeState, w.workspace, w.hub, actions)
				})
			}, func() {
				w.viewMain(slotW)
			})
			w.viewRightBrowser()
		})
		w.viewBottomTerminal()
		if w.browser != nil {
			browserpanel.ViewStaged(w.browser)
		}
	})
}
