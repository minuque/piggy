package nativeui

import "github.com/egoist/mygo/ui"

func (w *Workbench) handleGlobalShortcuts() {
	canAct := func() bool {
		return !w.onboarding.Active.Peek() && !w.settings.Open.Peek()
	}
	toggleSearch := func() {
		if !canAct() {
			return
		}
		w.sidebar.SearchModalOpen.Set(!w.sidebar.SearchModalOpen.Peek())
		w.sidebar.SearchSelectedIdx.Set(0)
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

	ui.Shortcut(ui.Ctrl, ui.KeyK, toggleSearch)
	ui.Shortcut(ui.Super, ui.KeyK, toggleSearch)
	ui.Shortcut(ui.Ctrl, ui.KeyN, newSession)
	ui.Shortcut(ui.Super, ui.KeyN, newSession)
	ui.Shortcut(ui.Ctrl, ui.KeyB, toggleSidebar)
	ui.Shortcut(ui.Super, ui.KeyB, toggleSidebar)
}
