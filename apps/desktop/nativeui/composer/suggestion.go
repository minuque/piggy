package composer

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	suggestionKeyLabel = "Tab"
	suggestionMaxLines = 3
)

func (st *State) syncSuggestion(hub *session.Hub) {
	if st.Composing && st.inputFocused() {
		return
	}
	next := gateway.PromptSuggestion{}
	if hub.ActiveSessionID != "" && hub.Transcript != nil && hub.Transcript.Snapshot.ID == hub.ActiveSessionID {
		if p := hub.Transcript.Snapshot.PromptSuggestion; p != nil {
			next = *p
		}
	}
	blocked := len(hub.ActiveQueue()) > 0 || len(hub.Attachments) > 0 || len(hub.Pasted) > 0 || hub.EditingQueue()
	if blocked || st.dismissedSuggestions[next.ID] {
		next = gateway.PromptSuggestion{}
	}
	st.SuggestionSig.Set(next)
}

func (st *State) offeredSuggestion() string {
	text := st.SuggestionSig.Get().Text
	if text == "" || st.AnswerSig.Get().Key != "" || st.ShellMode() || st.HomeMode.Get() {
		return ""
	}
	if st.StreamingSig.Get() || st.UnfinishedSig.Get() || st.DisabledSig.Get() || st.SubagentSig.Get().Name != "" {
		return ""
	}
	return text
}

func (st *State) acceptSuggestion(ts *theme.ThemeState, hub *session.Hub) bool {
	text := st.offeredSuggestion()
	if text == "" || !st.Empty() || st.Composing {
		return false
	}
	setDraft(ts, st, hub, text)
	end := st.Doc.Text().Len()
	st.Doc.SetSelection(end, end)
	hub.SaveActiveToBucket()
	st.GuardType(ui.Current().Now())
	return true
}

func (st *State) dismissSuggestion(ts *theme.ThemeState, hub *session.Hub) bool {
	if st.offeredSuggestion() == "" || !st.Empty() || st.Composing {
		return false
	}
	st.dismissedSuggestions[st.SuggestionSig.Peek().ID] = true
	st.SuggestionSig.Set(gateway.PromptSuggestion{})
	st.UpdateMultiline(ts, hub)
	return true
}

func suggestionKeyWidth(ts *theme.ThemeState) float32 {
	label := ui.ShapeText(suggestionKeyLabel, s.Of(s.Font(ts.UIFont.Get()), s.FontSize(ts.FontPx(theme.TextXS)), s.SingleLine(true)), 0)
	return label.Width + theme.Space1*2 + theme.Space2 + theme.SpaceHalf
}

func suggestionDescription(st *State) string {
	text := st.offeredSuggestion()
	if text == "" || st.DraftSig.Get() != "" {
		return ""
	}
	return locales.ComposerSuggestionHint(text)
}

type suggestionLayout struct {
	Text      string
	Lines     int
	LastWidth float32
}

func layoutSuggestion(text string, font s.Attr, width float32, maxLines int) suggestionLayout {
	if width <= 0 {
		return suggestionLayout{Text: text, Lines: 1}
	}
	l := ui.ShapeText(text, font, width)
	rows := make([]string, 0, maxLines)
	for i, line := range l.Lines {
		if i == maxLines-1 {
			rest := strings.ReplaceAll(string(l.Runes[line.Start:]), "\n", " ")
			rows = append(rows, fitOneLine(rest, s.Of(font, s.SingleLine(true)), width))
			break
		}
		rows = append(rows, strings.TrimRight(string(l.Runes[line.Start:line.End]), " \n"))
	}
	if len(rows) == 0 {
		return suggestionLayout{Text: text, Lines: 1}
	}
	return suggestionLayout{
		Text:      strings.Join(rows, "\n"),
		Lines:     len(rows),
		LastWidth: ui.ShapeText(rows[len(rows)-1], font, 0).Width,
	}
}

func viewSuggestionKey(ts *theme.ThemeState, st *State, hub *session.Hub, layout func() suggestionLayout, lineH func() float32, inset float32) {
	visible := func() bool {
		return st.DraftSig.Get() == "" && !st.ComposingSig.Get() && st.offeredSuggestion() != ""
	}
	ui.Show(visible, func() {
		ui.Row().Style(
			s.Position(s.Absolute),
			s.Top(func() float32 { return float32(layout().Lines-1) * lineH() }),
			s.Height(lineH),
			s.Left(func() float32 { return inset + layout().LastWidth + theme.Space2 }),
			s.Align(s.Center),
		).Children(func() {
			key := ui.ButtonBase().Key("composer-suggestion").Label(locales.ComposerSuggestionAccept()).
				TabStop(false).KeepFocus().
				Style(s.Cursor(s.CursorPointer), s.NoShrink(true))
			key.Children(func() { kit.KeyCap(suggestionKeyLabel) })
			key.OnClick(func() {
				if st.acceptSuggestion(ts, hub) && st.Input.Valid() {
					st.Input.Focus()
				}
			})
		})
	})
}
