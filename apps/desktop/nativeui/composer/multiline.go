package composer

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (st *State) UpdateMultiline(ts *theme.ThemeState, hub *session.Hub) {
	if st.Composing && st.inputFocused() {
		return
	}
	next := shouldUseMultiline(ts, st, hub)
	if next != st.Multiline.Peek() {
		if st.inputFocused() {
			st.RefocusInput = true
		}
		st.Multiline.Set(next)
	}
}

func shouldUseMultiline(ts *theme.ThemeState, st *State, hub *session.Hub) bool {
	if st.HomeMode != nil && st.HomeMode.Peek() {
		return true
	}
	if st.EditingQueueSig.Peek() {
		return true
	}
	ans := st.AnswerSig.Peek()
	allowAttach := ans.Key == "" || ans.AllowAttachments
	if allowAttach && (len(hub.Attachments) > 0 || len(hub.Pasted) > 0) {
		return true
	}
	draft := st.PlainDraft()
	reserved := float32(0)
	if st.Empty() {
		draft = st.offeredSuggestion()
		if draft != "" && ts != nil {
			reserved = suggestionKeyWidth(ts)
		}
	}
	if draft == "" {
		return false
	}
	if strings.Contains(draft, "\n") {
		return true
	}
	maxW := float32(720)
	uiFont := ""
	uiSize := float32(14)
	if ts != nil {
		if w := ts.ChatMaxWidth.Peek(); w > 0 {
			maxW = w
		} else {
			maxW = 1200
		}
		uiFont = ts.UIFont.Peek()
		uiSize = ts.UISize.Peek()
	}
	slotW := st.SingleLineWidth
	if slotW < 120 {
		slotW = max(180, maxW-140)
	}
	textW := ui.ShapeText(draft, s.Of(s.Font(uiFont), s.FontSize(uiSize)), 0).Width + st.chipWidth() + reserved
	if st.Multiline.Peek() {
		return textW > slotW-40
	}
	return textW > slotW-12
}
