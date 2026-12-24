package nativeui

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

type keyScope int

const (
	scopeAnywhere keyScope = iota
	scopeEmptyInput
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
	showView := func(tab workspace.Tab) func() bool {
		return func() bool {
			if !hasView() {
				return false
			}
			w.daily.Close()
			w.closeBrowserPanel()
			w.boardPanel.Close()
			if tab == "" {
				w.workspace.Close()
			} else {
				w.workspace.ShowTab(w.hub, tab)
			}
			return true
		}
	}
	stepView := func(step int) func() bool {
		return func() bool {
			if !canAct() {
				return false
			}
			next, ok := nextPanelView(w.currentPanelView(), step, w.panelAvailable)
			if !ok {
				return false
			}
			w.activatePanelView(next)
			return true
		}
	}
	return map[string]keyAction{
		"piggy.search":         {run: act(w.sidebar.OpenSearch)},
		"piggy.session.new":    {run: act(func() { w.hub.OpenDraftSession("") })},
		"piggy.sidebar.toggle": {run: act(func() { w.sidebar.Open.Set(!w.sidebar.Open.Peek()) })},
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
		"piggy.view.chat":              {run: showView("")},
		"piggy.view.files":             {run: showView(workspace.TabFiles)},
		"piggy.view.git":               {run: showView(workspace.TabGit)},
		"piggy.terminal.toggle":        {run: act(w.toggleTerminal)},
		"piggy.browser.toggle":         {run: act(w.toggleBrowser)},
		"piggy.board.toggle":           {run: act(w.boardPanel.Toggle)},
		"piggy.daily.toggle":           {run: act(w.daily.Toggle)},
		"piggy.view.previous":          {scope: scopeEmptyInput, run: stepView(-1)},
		"piggy.view.next":              {scope: scopeEmptyInput, run: stepView(1)},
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
	w.composer.OnShortcut = func(key ui.Key, mods ui.Modifiers, empty bool) bool {
		runs := matching(func(a keyAction, k ui.KeyShortcut) bool {
			return k.Key == key && k.Mods == mods && (empty || a.scope != scopeEmptyInput)
		})
		return runAll(runs[ui.KeyShortcut{Mods: mods, Key: key}])
	}
	ui.Shortcut(0, ui.KeyEscape, func() {
		if w.contextView.HasOpenPopover() {
			w.contextView.Close()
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
