package dailynotes

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const sessionScheme = "piggy://session/"

func sessionURL(id string) string {
	return sessionScheme + url.PathEscape(id)
}

func sessionOf(link string) (string, bool) {
	rest, ok := strings.CutPrefix(link, sessionScheme)
	if !ok {
		return "", false
	}
	if at := strings.IndexAny(rest, "?#"); at >= 0 {
		rest = rest[:at]
	}
	id, err := url.PathUnescape(strings.TrimSuffix(rest, "/"))
	if err != nil || id == "" || strings.ContainsAny(id, `/\`) {
		return "", false
	}
	return id, true
}

func (s *State) openLink(link string) {
	id, ok := sessionOf(link)
	switch {
	case !ok:
		if url, ok := webURL(link); ok {
			link = url
		}
		if s.Actions.OpenExternal != nil {
			s.Actions.OpenExternal(link)
		}
	case s.known(id):
		s.Actions.OpenSession(id)
	}
}

func (s *State) known(id string) bool {
	_, ok := s.hub.SessionByID(id)
	return ok || s.hub.IsDispatcher(id)
}

func (s *State) capsule(id string) style.Attr {
	text, fill := style.Palette.Accent, theme.SelectedBg
	switch s.hub.SessionState(id) {
	case "running":
		text, fill = theme.Cyan, theme.CyanSubtle
	case "waiting":
		text, fill = style.Palette.Warning, theme.WarningSubtle
	case "error":
		text, fill = style.Palette.Danger, theme.DangerSubtle
	case "unread":
		text, fill = style.Palette.Success, theme.SuccessSubtle
	default:
		if !s.known(id) {
			text, fill = style.Palette.TextMuted, theme.HoverBg
		}
	}
	return style.Of(
		style.TextColor(text),
		style.Background(fill),
		style.Underline(false),
	)
}

type mark struct {
	start, end int
	look       style.Attr
}

func (s *State) spans(n *note, p int, spans []ui.Span) []ui.Span {
	return ui.Untrack(func() []ui.Span {
		text := n.doc.Text()
		start, end := bounds(text, p)
		var marks []mark
		for _, q := range n.quotes() {
			if q.start < end && q.end > start {
				marks = append(marks, mark{max(q.start, start) - start, min(q.end, end) - start, style.Background(theme.WarningSubtle)})
			}
		}
		at := 0
		for _, para := range text.Slice(start, end).Paragraphs() {
			for _, r := range para.Runs {
				size := len([]rune(r.Text))
				if id, ok := sessionOf(r.Attributes.Link); ok {
					marks = append(marks, mark{at, at + size, s.capsule(id)})
				}
				at += size
			}
		}
		return paint(spans, marks)
	})
}

func paint(spans []ui.Span, marks []mark) []ui.Span {
	for _, m := range marks {
		var out []ui.Span
		at := 0
		for _, span := range spans {
			text := []rune(span.Text)
			from, to := max(m.start-at, 0), min(m.end-at, len(text))
			at += len(text)
			if from >= to {
				out = append(out, span)
				continue
			}
			for i, piece := range [][]rune{text[:from], text[from:to], text[to:]} {
				if len(piece) == 0 {
					continue
				}
				part := span
				part.Text = string(piece)
				if i == 1 {
					part.Style = style.Of(span.Style, m.look)
				}
				out = append(out, part)
			}
		}
		spans = out
	}
	return spans
}

func (s *State) syncLooks(n *note) {
	if key := s.looks(n); key != n.lookKey {
		n.lookKey = key
		n.repaint()
	}
}

func (s *State) looks(n *note) string {
	var b strings.Builder
	for _, p := range n.doc.Text().Paragraphs() {
		for _, r := range p.Runs {
			if id, ok := sessionOf(r.Attributes.Link); ok {
				b.WriteString(id + "=" + s.hub.SessionState(id))
				if s.known(id) {
					b.WriteByte('+')
				}
				b.WriteByte(';')
			}
		}
	}
	return b.String()
}

func (n *note) repaint() {
	n.looks.Update(func(v int) int { return v + 1 })
}

type textRange struct{ start, end int }

func flatten(t richtext.Text) string {
	lines := make([]string, 0, t.ParagraphCount())
	for _, p := range t.Paragraphs() {
		lines = append(lines, textOf(p))
	}
	return strings.ReplaceAll(strings.Join(lines, "\n"), string(richtext.LineSeparator), "\n")
}

func (n *note) quotes() []textRange {
	open := session.OpenComments(n.comments.Peek())
	if len(open) == 0 {
		return nil
	}
	if version := n.doc.Version(); n.quoted == nil || n.quotedAt != version {
		n.quotedAt = version
		n.quoted = []textRange{}
		flat := flatten(n.doc.Text())
		for _, c := range open {
			if at, ok := locate(flat, c.Quote); ok {
				n.quoted = append(n.quoted, at)
			}
		}
	}
	return n.quoted
}

func locate(flat, quote string) (textRange, bool) {
	at := strings.Index(flat, quote)
	if at < 0 || quote == "" {
		return textRange{}, false
	}
	start := len([]rune(flat[:at]))
	return textRange{start, start + len([]rune(quote))}, true
}
