package dailynotes

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const linkEditorWidth = 340

var (
	typedLink   = regexp.MustCompile(`(^|[^!\\])\[([^\[\]]+)\]\(([^()\s<>]+(?:\([^()\s<>]*\)[^()\s<>]*)*)\)$`)
	bareDomain  = regexp.MustCompile(`^(?:localhost|(?:[\p{L}\p{N}-]+\.)+\p{L}{2,})(?::\d+)?(?:[/?#]|$)`)
	linkSchemes = []string{"http", "https", "mailto", "piggy"}
)

type linkState struct {
	open *ui.Signal[bool]
	text *ui.Signal[string]
}

func newLinkState() linkState {
	return linkState{open: ui.NewSignal(false), text: ui.NewSignal("")}
}

func webURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if bareDomain.MatchString(raw) {
		raw = "https://" + raw
	}
	at, err := url.Parse(raw)
	if err != nil || strings.ContainsAny(raw, " \t\n<>") || !slices.Contains(linkSchemes, strings.ToLower(at.Scheme)) {
		return "", false
	}
	return raw, at.Host != "" || at.Opaque != ""
}

func linkAt(doc *richtext.Document) string {
	anchor, caret := doc.Selection()
	at, end := min(anchor, caret), max(anchor, caret)
	text := doc.Text()
	if at < text.Len() {
		if link := text.AttributesAt(at).Link; link != "" {
			return link
		}
	}
	if at == end && at > 0 {
		return text.AttributesAt(at - 1).Link
	}
	return ""
}

func (s *State) startLink() {
	n := s.current.Peek()
	if n == nil || n.load.Peek() != Ready || n.composing {
		return
	}
	link := linkAt(n.doc)
	if link == "" {
		if picked, ok := webURL(selectedQuote(n)); ok {
			link = picked
		}
	}
	s.link.text.Set(link)
	s.link.open.Set(true)
}

func (s *State) linkFits() bool {
	text := strings.TrimSpace(s.link.text.Get())
	_, ok := webURL(text)
	return ok || text == ""
}

func (s *State) saveLink() {
	n := s.current.Peek()
	link, ok := webURL(s.link.text.Peek())
	if n == nil || !ok && strings.TrimSpace(s.link.text.Peek()) != "" {
		return
	}
	s.link.open.Set(false)
	if link == linkAt(n.doc) {
		return
	}
	n.doc.BreakUndoCoalescing()
	n.doc.SetLink(link)
	s.edited(n)
}

func (s *State) linkTyped(n *note) {
	if n.composing || !convertTypedLink(n.doc) {
		return
	}
	s.edited(n)
}

func convertTypedLink(doc *richtext.Document) bool {
	anchor, caret := doc.Selection()
	if anchor != caret {
		return false
	}
	text := doc.Text()
	p := paragraphAt(text, caret)
	start, _ := bounds(text, p)
	if text.ParagraphStyleAt(p).CodeBlock {
		return false
	}
	before := flatten(text.Slice(start, caret))
	m := typedLink.FindStringSubmatchIndex(before)
	if m == nil {
		return false
	}
	link, ok := webURL(before[m[6]:m[7]])
	if !ok {
		return false
	}
	offset := func(at int) int { return start + len([]rune(before[:at])) }
	labelStart, labelEnd := offset(m[4]), offset(m[5])
	for _, r := range text.Runs(labelStart-1, caret) {
		if r.Attributes.Code || r.Attributes.Link != "" || r.Attributes.Attachment != nil {
			return false
		}
	}
	doc.BreakUndoCoalescing()
	doc.Edit(func(e *richtext.Edit) {
		e.Format(labelStart, labelEnd, func(a *richtext.Attributes) { a.Link = link })
		e.ReplaceString(labelEnd, caret, "", richtext.Attributes{})
		e.ReplaceString(labelStart-1, labelStart, "", richtext.Attributes{})
		e.Select(labelEnd-1, labelEnd-1)
	})
	return true
}

func viewLinkEditor(ts *theme.ThemeState, s *State, anchor ui.Element) {
	place := ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: theme.Space1}
	ui.PopoverBase(anchor, s.link.open, func(panel ui.Element) {
		panel.Key("daily-link-editor").Label(locales.DailyLink()).Style(
			theme.PopoverSurface(),
			style.Width(linkEditorWidth),
			style.Padding(theme.Space2),
			style.Gap(theme.Space2),
			kit.PopoverMotion(place.Side),
		)
		panel.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
				ui.TextInput(s.link.text).
					OnSubmit(s.saveLink).
					Placeholder(locales.DailyLinkPlaceholder()).
					Label(locales.DailyLinkPlaceholder()).
					Key("daily-link-url").
					Style(style.Grow(1), style.MinWidth(0), style.FontSize(ts.UISize)).
					AutoFocus()
				kit.SmallButton(kit.ButtonPrimary, locales.CommonSave()).Key("daily-link-save").
					Disabled(func() bool { return !s.linkFits() }).
					OnClick(s.saveLink)
			})
			ui.Show(func() bool { return !s.linkFits() }, func() {
				ui.Text(locales.DailyLinkInvalid()).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.Danger))
			})
		})
	}, place)
}
