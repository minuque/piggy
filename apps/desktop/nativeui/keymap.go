package nativeui

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

type keyScope int

const (
	scopeAnywhere keyScope = iota
	scopeInput
)

type keyAction struct {
	scope keyScope
	run   func() bool
}

func (w *Workbench) keyActions() map[string]keyAction {
	canAct := func() bool {
		return !w.onboarding.Active.Peek() && !w.settings.Open.Peek() && !w.usage.Open.Peek()
	}
	act := func(fn func()) func() bool {
		return func() bool {
			if !canAct() {
				return false
			}
			fn()
			return true
		}
	}
	hasView := func() bool {
		return canAct() && w.workspace != nil && w.header.CwdPath.Peek() != ""
	}
	showDock := func(v dockView) func() bool {
		return func() bool {
			if !hasView() {
				return false
			}
			w.toggleDock(v)
			return true
		}
	}
	return map[string]keyAction{
		"piggy.search":         {run: act(w.sidebar.OpenSearch)},
		"piggy.session.new":    {run: act(func() { w.hub.OpenDraftSession("") })},
		"piggy.sidebar.toggle": {run: act(w.toggleSidebar)},
		"piggy.settings.toggle": {run: func() bool {
			if w.onboarding.Active.Peek() {
				return false
			}
			if w.settings.Open.Peek() {
				w.settings.Open.Set(false)
			} else {
				w.usage.CloseDialog()
				w.settings.OpenPage(w.hub)
			}
			return true
		}},
		"piggy.usage.toggle": {run: func() bool {
			if w.onboarding.Active.Peek() {
				return false
			}
			if w.usage.Open.Peek() {
				w.usage.CloseDialog()
			} else {
				w.settings.Open.Set(false)
				w.usage.OpenDialog()
			}
			return true
		}},
		"piggy.view.files":             {run: showDock(dockFiles)},
		"piggy.view.git":               {run: showDock(dockGit)},
		"piggy.terminal.toggle":        {run: act(w.toggleTerminal)},
		"piggy.browser.toggle":         {run: act(w.toggleBrowser)},
		"piggy.board.toggle":           {run: act(func() { w.toggleDock(dockBoard) })},
		"piggy.sidechat.toggle": {run: func() bool {
			if !canAct() || !w.hub.CanSideChat(w.hub.ActiveSessionID) {
				return false
			}
			w.toggleDock(dockSideChat)
			return true
		}},
		"piggy.daily.toggle":           {run: act(w.daily.Toggle)},
		"piggy.session.previousActive": {run: act(func() { w.hub.StepActiveSession(-1) })},
		"piggy.session.nextActive":     {run: act(func() { w.hub.StepActiveSession(1) })},
		"piggy.interrupt": {run: func() bool {
			if !canAct() || w.hub.CurrentPhase() == "idle" {
				return false
			}
			w.composer.RequestStop(w.hub)
			return true
		}},
		"piggy.model.next":     {run: act(func() { w.hub.StepModel(1) })},
		"piggy.model.previous": {run: act(func() { w.hub.StepModel(-1) })},
		"piggy.thinking.cycle": {scope: scopeInput, run: act(w.hub.StepThinkingLevel)},
		"piggy.composer.stash": {run: func() bool {
			if !canAct() {
				return false
			}
			return w.composerStash()
		}},
	}
}

func globalKey(k ui.KeyShortcut) bool {
	return k.Mods&^ui.Shift != 0 || k.Key >= ui.KeyF1 && k.Key <= ui.KeyF12
}

func keybindingsSignature(v gateway.KeybindingsView) string {
	var b strings.Builder
	for _, kb := range v.Bindings {
		b.WriteString(kb.ID)
		b.WriteByte('=')
		b.WriteString(kb.Key)
		b.WriteByte(';')
	}
	return b.String()
}

func (w *Workbench) bindKeybindings() {
	w.keybindingsSig = ui.NewSignal(keybindingsSignature(w.hub.Keybindings))
	w.hub.Hooks.OnKeybindingsChange = func(v gateway.KeybindingsView) {
		w.keybindingsSig.Set(keybindingsSignature(v))
	}
}

func (w *Workbench) handleGlobalShortcuts() {
	actions := w.keyActions()
	matching := func(match func(keyAction, ui.KeyShortcut) bool) map[ui.KeyShortcut][]func() bool {
		out := map[ui.KeyShortcut][]func() bool{}
		for _, kb := range w.hub.Keybindings.Bindings {
			a, ok := actions[kb.ID]
			if !ok {
				continue
			}
			if k, ok := kit.ParseKeybinding(kb.Key); ok && match(a, k) {
				out[k] = append(out[k], a.run)
			}
		}
		return out
	}
	runAll := func(runs []func() bool) bool {
		took := false
		for _, run := range runs {
			took = run() || took
		}
		return took
	}
	w.composer.OnShortcut = func(key ui.Key, mods ui.Modifiers, _ bool) bool {
		runs := matching(func(_ keyAction, k ui.KeyShortcut) bool {
			return k.Key == key && k.Mods == mods
		})
		return runAll(runs[ui.KeyShortcut{Mods: mods, Key: key}])
	}
	w.side.composer.OnShortcut = func(key ui.Key, mods ui.Modifiers, empty bool) bool {
		for _, kb := range w.hub.Keybindings.Bindings {
			k, ok := kit.ParseKeybinding(kb.Key)
			if !ok || k.Key != key || k.Mods != mods {
				continue
			}
			switch kb.ID {
			case "piggy.composer.stash":
				return false
			case "piggy.model.next":
				w.side.hub.StepModel(1)
			case "piggy.model.previous":
				w.side.hub.StepModel(-1)
			case "piggy.thinking.cycle":
				w.side.hub.StepThinkingLevel()
			case "piggy.interrupt":
				if w.side.hub.CurrentPhase() == "idle" {
					return false
				}
				w.side.composer.RequestStop(w.side.hub)
			default:
				return w.composer.OnShortcut(key, mods, empty)
			}
			return true
		}
		return false
	}
	ui.Shortcut(0, ui.KeyEscape, func() {
		if w.contextView.HasOpenPopover() {
			w.contextView.Close()
		}
		if w.side != nil && w.side.contextView != nil && w.side.contextView.HasOpenPopover() {
			w.side.contextView.Close()
		}
	})
	ui.DynamicOn(w.keybindingsSig.Get, func(string) {
		for k, runs := range matching(func(a keyAction, k ui.KeyShortcut) bool {
			return a.scope != scopeInput && globalKey(k)
		}) {
			ui.Shortcut(k.Mods, k.Key, func() { runAll(runs) })
		}
	})
}
