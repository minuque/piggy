package nativeui

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

func (w *Workbench) handleGlobalShortcuts() {
	canAct := func() bool {
		return !w.onboarding.Active.Peek() && !w.settings.Open.Peek()
	}
	toggleSearch := func() {
		if !canAct() {
			return
		}
		w.sidebar.OpenSearch()
	}
	newSession := func() {
		if !canAct() {
			return
		}
		w.hub.OpenDraftSession("")
	}
	toggleSidebar := func() {
		if !canAct() {
			return
		}
		w.sidebar.Open.Set(!w.sidebar.Open.Peek())
	}
	toggleSettings := func() {
		if w.onboarding.Active.Peek() {
			return
		}
		if w.settings.Open.Peek() {
			w.settings.Open.Set(false)
			return
		}
		w.settings.OpenPage(w.hub)
	}

	ui.Shortcut(ui.Ctrl, ui.KeyK, toggleSearch)
	ui.Shortcut(ui.Super, ui.KeyK, toggleSearch)
	ui.Shortcut(ui.Ctrl, ui.KeyN, newSession)
	ui.Shortcut(ui.Super, ui.KeyN, newSession)
	ui.Shortcut(ui.Ctrl, ui.KeyB, toggleSidebar)
	ui.Shortcut(ui.Super, ui.KeyB, toggleSidebar)
	ui.Shortcut(ui.Ctrl, ui.KeyComma, toggleSettings)
	ui.Shortcut(ui.Super, ui.KeyComma, toggleSettings)
	showView := func(tab workspace.Tab) func() {
		return func() {
			if !canAct() || w.workspace == nil || w.headerCwdPath.Peek() == "" {
				return
			}
			if tab == "" {
				w.workspace.Close()
				return
			}
			w.workspace.ShowTab(w.hub, tab)
		}
	}
	for key, tab := range map[ui.Key]workspace.Tab{ui.Key1: "", ui.Key2: workspace.TabFiles, ui.Key3: workspace.TabGit} {
		ui.Shortcut(ui.Ctrl, key, showView(tab))
		ui.Shortcut(ui.Super, key, showView(tab))
	}
}
