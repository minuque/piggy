package nativeui

import "github.com/egoist/mygo/ui"

func (w *Workbench) handleGlobalShortcuts(c *ui.Context) {
	if w.onboarding.Active || w.settings.Open {
		return
	}
	if c.Shortcut(ui.Ctrl, ui.KeyK) || c.Shortcut(ui.Super, ui.KeyK) {
		w.sidebar.SearchModalOpen = !w.sidebar.SearchModalOpen
		w.sidebar.SearchSelectedIdx = 0
	}
	if c.Shortcut(ui.Ctrl, ui.KeyN) || c.Shortcut(ui.Super, ui.KeyN) {
		w.hub.CreateSession("")
	}
	if c.Shortcut(ui.Ctrl, ui.KeyB) || c.Shortcut(ui.Super, ui.KeyB) {
		w.sidebar.Open = !w.sidebar.Open
	}
}
