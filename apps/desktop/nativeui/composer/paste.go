package composer

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Clipboard interface {
	Text() string
	Formats() []transfer.Format
}

func pasteMarkdown(clip Clipboard, ts *theme.ThemeState, st *State, hub *session.Hub, parse bool) bool {
	text := clip.Text()
	if text == "" {
		return handlePaste(hub, "")
	}
	if !parse || (st.Answering() && !st.AnswerSig.Peek().AllowAttachments) {
		return false
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if pasteCollapses(text) {
		hub.AddPasted(text)
		return true
	}
	if !st.RichText.Peek() {
		st.Doc.Insert(richtext.NewText(text))
		syncDraft(ts, st, hub)
		return true
	}
	for _, f := range clip.Formats() {
		if f == richtext.Format || f == transfer.HTML || f == richtext.RTF || f == transfer.Markdown {
			return false
		}
	}
	st.Doc.Insert(richtext.ParseMarkdown(text))
	syncDraft(ts, st, hub)
	return true
}

func (st *State) FocusEnd() {
	n := st.Doc.Text().Len()
	st.Doc.SetSelection(n, n)
	st.Doc.SetTypingAttributes(richtext.Attributes{})
	st.RefocusInput = true
	if st.Input.Valid() {
		st.Input.Focus()
	}
}

func PasteAtEnd(ts *theme.ThemeState, st *State, hub *session.Hub) bool {
	st.FocusEnd()
	clip := currentClipboard()
	if pasteMarkdown(clip, ts, st, hub, true) {
		return true
	}
	text := strings.ReplaceAll(clip.Text(), "\r\n", "\n")
	if text == "" {
		return false
	}
	if st.Answering() {
		st.Doc.Insert(richtext.NewText(text))
	} else {
		st.Doc.Insert(st.draftText(text))
	}
	syncDraft(ts, st, hub)
	return true
}

func expandPasted(ts *theme.ThemeState, st *State, hub *session.Hub, idx int) {
	if idx < 0 || idx >= len(hub.Pasted) {
		return
	}
	st.Doc.Insert(st.draftText(hub.Pasted[idx]))
	syncDraft(ts, st, hub)
	hub.RemovePastedAt(idx)
	if st.Input.Valid() {
		st.Input.Focus()
	}
}

const (
	pasteCollapseLines = 20
	pasteCollapseRunes = 4000
)

func pastedLineCount(text string) int {
	return strings.Count(strings.TrimRight(text, "\n"), "\n") + 1
}

func pasteCollapses(text string) bool {
	return pastedLineCount(text) >= pasteCollapseLines || utf8.RuneCountInString(text) >= pasteCollapseRunes
}

func handlePaste(hub *session.Hub, text string) bool {
	if text == "" {
		if png := readClipboardImage(); len(png) > 0 {
			name := fmt.Sprintf("clipboard-%d.png", time.Now().Unix())
			hub.StageBytes(name, "image/png", png)
			return true
		}
	}
	return false
}
