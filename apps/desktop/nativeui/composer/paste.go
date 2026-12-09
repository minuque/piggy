package composer

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func pasteMarkdown(clip ui.Clipboard, ts *theme.ThemeState, st *State, hub *session.Hub, parse bool) bool {
	text := clip.Text()
	if text == "" {
		return handlePaste(hub, "")
	}
	if !parse || st.Answering() {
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
		if png := mygo.Clipboard.ReadImage(); len(png) > 0 {
			name := fmt.Sprintf("clipboard-%d.png", time.Now().Unix())
			hub.StageBytes(name, "image/png", png)
			return true
		}
	}
	return false
}
