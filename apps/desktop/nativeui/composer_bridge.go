package nativeui

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func (w *Workbench) boardAnswers() composer.AnswerPort {
	return composer.AnswerPort{
		Current: func() composer.Answer {
			a := w.board.Answer()
			return composer.Answer{
				Key:              a.Key,
				RequestID:        a.RequestID,
				Text:             a.Text,
				Placeholder:      a.Placeholder,
				Editable:         a.Editable,
				AllowAttachments: a.AllowAttachments,
			}
		},
		SubmitLabel: w.board.SubmitLabel,
		CanSubmit:   w.board.CanSubmit,
		Change:      w.board.SetCustom,
		Submit:      func() { w.board.Submit(w.hub) },
	}
}

func (w *Workbench) readDraft() string {
	if w.composer.Answering() {
		return w.hub.Draft
	}
	return w.composer.Draft()
}

func (w *Workbench) composerStash() bool {
	if w.composer.Answering() || w.hub.EditingQueue() {
		return false
	}
	if w.hub.ActiveDraftHasContent() {
		w.composer.CloseMenu()
		w.hub.StashActiveDraft()
		return true
	}
	w.composer.CloseMenu()
	w.composer.StashOpen.Set(!w.composer.StashOpen.Peek())
	return true
}

func (w *Workbench) dropSessionReference(meta gateway.SessionMetadata, at ui.Point) {
	target, hub := w.composer, w.hub
	switch {
	case w.side.open.Peek() && w.side.area.Valid() && w.side.area.Bounds().Contains(at):
		target, hub = w.side.composer, w.side.hub
	case !w.chatArea.Valid() || !w.chatArea.Bounds().Contains(at):
		return
	}
	w.sidebar.RestoreSelectionForDrag(w.hub, meta.ID)
	if meta.ID == hub.ActiveSessionID {
		return
	}
	if cur, ok := w.hub.SessionByID(meta.ID); ok {
		meta = cur
	}
	target.AppendSessionReference(hub, meta.ID, w.hub.SessionTitle(meta))
}

func printableKey(ev ui.KeyEvent) bool {
	if ev.Mods&^ui.Shift != 0 {
		return false
	}
	switch ev.Key {
	case ui.KeySpace, ui.KeyMinus, ui.KeyEqual, ui.KeyComma, ui.KeyPeriod, ui.KeySlash, ui.KeySemicolon, ui.KeyQuote,
		ui.KeyBracketLeft, ui.KeyBracketRight, ui.KeyBackslash, ui.KeyBackquote:
		return true
	}
	return ev.Key >= ui.Key0 && ev.Key <= ui.Key9 || ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ
}

func (w *Workbench) shortcutClaimed(ev ui.KeyEvent) bool {
	if w.hub == nil {
		return false
	}
	for _, kb := range w.hub.Keybindings.Bindings {
		k, ok := kit.ParseKeybinding(kb.Key)
		if ok && k.Key == ev.Key && k.Mods == ev.Mods {
			return true
		}
	}
	return false
}

func (w *Workbench) printableKeyClaimed(ev ui.KeyEvent) bool {
	if w.shortcutClaimed(ev) {
		return true
	}
	return w.board != nil && w.board.HasActive() && ev.Mods == 0 && ev.Key >= ui.Key1 && ev.Key <= ui.Key9
}

func (w *Workbench) redirectToComposerAllowed() bool {
	if !w.chatArea.Valid() || w.composer == nil || !w.composer.Input.Valid() {
		return false
	}
	if w.onboarding == nil || w.onboarding.Active.Peek() || w.settings == nil || w.settings.Open.Peek() || w.closeConfirmOpen.Peek() || w.changelog.Open.Peek() {
		return false
	}
	if w.sidebar == nil || w.sidebar.Palette.Open.Peek() || w.sidebar.ScopeMenuOpen.Peek() || w.sidebar.DeleteConfirmOpen.Peek() || w.sidebar.RenamingSessionID.Peek() != "" {
		return false
	}
	if w.composer.ModelMenuOpen.Peek() || w.composer.MenuOpen() || w.composer.DisabledSig.Peek() {
		return false
	}
	if w.homeProjectPopOpen != nil && w.homeProjectPopOpen.Peek() {
		return false
	}
	if a := w.composer.AnswerSig.Peek(); a.Key != "" && !a.Editable {
		return false
	}
	if w.contextView == nil || w.contextView.HasOpenPopover() {
		return false
	}
	if w.transcript != nil && w.transcript.LightboxOpen.Peek() {
		return false
	}
	if w.workspace != nil && w.workspace.ScopeMenuOpen.Peek() {
		return false
	}
	c := ui.Current()
	if c == nil || c.FocusTakesText() || c.FocusInOverlay() || c.PopoverMenuOpen() {
		return false
	}
	return true
}

func (w *Workbench) addNote(entryID, quote, comment string, send bool) {
	if w.composer.AppendQuote(w.hub, entryID, quote, comment) && send && !w.hub.HasFailedAttachments() {
		w.hub.SubmitTextWithMode(w.composer.Draft(), false)
	}
}

func (w *Workbench) focusTakesSpace() bool {
	return !w.chatArea.Focused() && !w.transcript.ListFocused() && !ui.Current().FocusSelectsText()
}

func (w *Workbench) handleChatKey(ev ui.KeyEvent) bool {
	if ev.Key == ui.KeyV && ev.Mods == ui.Cmd {
		if !w.redirectToComposerAllowed() || w.shortcutClaimed(ev) {
			return false
		}
		composer.PasteAtEnd(w.themeState, w.composer, w.hub)
		return true
	}
	if !printableKey(ev) || ev.Key == ui.KeySpace && w.focusTakesSpace() {
		return false
	}
	if !w.redirectToComposerAllowed() || w.printableKeyClaimed(ev) {
		return false
	}
	w.composer.FocusEnd()
	return false
}

func (w *Workbench) handleChatInput(ev ui.InputEvent) {
	switch ev.Kind {
	case ui.InputText:
		if ev.Text == "" {
			return
		}
	case ui.InputCompose:
		if ev.Text == "" {
			return
		}
	default:
		return
	}
	if !w.redirectToComposerAllowed() {
		return
	}
	w.composer.FocusEnd()
}
