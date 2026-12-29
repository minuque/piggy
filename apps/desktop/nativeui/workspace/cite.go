package workspace

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	draftHeight   float32 = 128
	commentHeight float32 = 88
)

type lineComment struct {
	id    int
	scope string
	side  editor.DiffSide
	start int
	end   int
	code  string
	body  string
}

type commentDraft struct {
	lineComment
	text *ui.Signal[string]
}

type commentStore struct {
	CommentRev *ui.Signal[uint64]
	comments   []*lineComment
	draft      *commentDraft
	commentSeq int
	heights    map[int]float32
}

func newCommentStore() commentStore {
	return commentStore{CommentRev: ui.NewSignal(uint64(0)), heights: map[int]float32{}}
}

func (s *commentStore) touch() { s.CommentRev.Set(s.CommentRev.Peek() + 1) }

func (s *commentStore) resetComments() {
	s.comments, s.draft = nil, nil
	clear(s.heights)
	s.touch()
}

func (s *commentStore) openDraft(scope string, d *editor.DiffState, r editor.DiffLineRange) {
	buf := d.New
	if r.Side == editor.DiffOld {
		buf = d.Old
	}
	code := bufferLines(buf, r.Start, r.End)
	if strings.TrimSpace(code) == "" {
		return
	}
	s.commentSeq++
	s.draft = &commentDraft{
		lineComment: lineComment{id: s.commentSeq, scope: scope, side: r.Side, start: r.Start, end: r.End, code: code},
		text:        ui.NewSignal(""),
	}
	s.touch()
}

func (s *commentStore) closeDraft() {
	s.draft = nil
	s.touch()
}

func (s *commentStore) submitDraft(path string) (session.CodeQuote, bool) {
	draft := s.draft
	if draft == nil {
		return session.CodeQuote{}, false
	}
	comment := draft.lineComment
	s.commentSeq++
	comment.id = s.commentSeq
	comment.body = strings.TrimSpace(draft.text.Peek())
	quote, ok := comment.quote(path)
	if !ok {
		return session.CodeQuote{}, false
	}
	if comment.body != "" {
		s.comments = append(s.comments, &comment)
	}
	s.closeDraft()
	return quote, true
}

func (s *commentStore) removeComment(id int) {
	s.comments = slices.DeleteFunc(s.comments, func(c *lineComment) bool { return c.id == id })
	s.touch()
}

func fileCommentScope(cwd, relPath string) string {
	return "file:" + cwd + "\x00" + relPath
}

func (s *commentStore) addFileComment(scope string, line int, code, body string) *lineComment {
	s.commentSeq++
	c := &lineComment{
		id:    s.commentSeq,
		scope: scope,
		start: line,
		end:   line,
		code:  code,
		body:  body,
	}
	s.comments = append(s.comments, c)
	s.touch()
	return c
}

func (s *commentStore) commentsAtLine(scope string, line int) []*lineComment {
	var out []*lineComment
	for _, c := range s.comments {
		if c.scope == scope && line >= c.start && line <= c.end {
			out = append(out, c)
		}
	}
	return out
}

func (s *commentStore) fileGutterMarks(scope string) []editor.GutterMark {
	if scope == "" || len(s.comments) == 0 {
		return nil
	}
	seen := map[int]string{}
	var order []int
	for _, c := range s.comments {
		if c.scope != scope {
			continue
		}
		if prev, ok := seen[c.start]; ok {
			seen[c.start] = prev + "\n" + c.body
			continue
		}
		seen[c.start] = c.body
		order = append(order, c.start)
	}
	out := make([]editor.GutterMark, 0, len(order))
	for _, line := range order {
		out = append(out, editor.GutterMark{
			Line:    line,
			Color:   theme.Cyan,
			Icon:    editor.GutterInfo,
			Tooltip: seen[line],
		})
	}
	return out
}

func (s *commentStore) annotations(scope string) []editor.DiffAnnotation {
	var out []editor.DiffAnnotation
	add := func(c lineComment, fallback float32) {
		if c.scope != scope {
			return
		}
		height := s.heights[c.id]
		if height == 0 {
			height = fallback
		}
		out = append(out, editor.DiffAnnotation{Side: c.side, Line: c.end, Height: height, Key: c.id})
	}
	for _, c := range s.comments {
		add(*c, commentHeight)
	}
	if s.draft != nil {
		add(s.draft.lineComment, draftHeight)
	}
	return out
}

func (c lineComment) quote(path string) (session.CodeQuote, bool) {
	side := "new"
	if c.side == editor.DiffOld {
		side = "old"
	}
	return session.NewCodeQuote(path, c.start+1, c.end+1, c.code, side, c.body)
}

func (c lineComment) lines() string {
	if c.start == c.end {
		return "L" + strconv.Itoa(c.start+1)
	}
	return "L" + strconv.Itoa(c.start+1) + "-" + strconv.Itoa(c.end+1)
}

func bufferLines(buf *editor.Buffer, start, end int) string {
	var lines []string
	for i := max(start, 0); i <= end && i < buf.LineCount(); i++ {
		lines = append(lines, buf.Line(i))
	}
	return strings.Join(lines, "\n")
}

func bindDiffCite(st *State, d *editor.DiffState, path, scope string, actions Actions) {
	if actions.CiteCode == nil {
		return
	}
	d.LineSelection = true
	syncSelection := func() {
		d.LineActions = nil
		if r, ok := d.SelectedLines(); ok {
			d.LineActions = []editor.DiffLineAction{{Side: r.Side, Line: r.End, Key: fmt.Sprint("cite ", r.Side, r.Start, r.End)}}
		}
		d.Refresh()
	}
	d.OnLineSelection = func(editor.DiffLineRange) { syncSelection() }
	d.OnGutterButton = func(r editor.DiffLineRange) {
		if sel, ok := d.SelectedLines(); ok && sel.Side == r.Side && r.Start >= sel.Start && r.Start <= sel.End {
			r = sel
		}
		st.openDraft(scope, d, r)
	}
	d.RenderLineActions = func(bar ui.Element, _ editor.DiffLineAction) {
		r, ok := d.SelectedLines()
		if !ok {
			return
		}
		bar.Style(style.Background(theme.SurfaceCard), style.Radius(theme.RadiusSM))
		bar.Children(func() {
			kit.CiteActions(kit.CiteSpec{
				ChatKey: "diff-cite",
				Height:  d.Font.Size * d.LineHeight,
				SideKey: "diff-cite-side",
				Side:    actions.Side,
				Cite: func(dest kit.CiteDest) {
					buf := d.New
					if r.Side == editor.DiffOld {
						buf = d.Old
					}
					c := lineComment{side: r.Side, start: r.Start, end: r.End, code: bufferLines(buf, r.Start, r.End)}
					if quote, ok := c.quote(path); ok {
						actions.CiteCode(quote, dest)
					}
				},
			})
		})
	}
	d.RenderAnnotation = func(a editor.DiffAnnotation) {
		id, _ := a.Key.(int)
		if st.draft != nil && st.draft.id == id {
			viewCommentDraft(st, path, actions)
			return
		}
		if i := slices.IndexFunc(st.comments, func(c *lineComment) bool { return c.id == id }); i >= 0 {
			viewComment(st, st.comments[i], path, actions)
		}
	}
	ui.Effect(func() {
		st.CommentRev.Get()
		d.Annotations = st.annotations(scope)
		d.Refresh()
	})
}

func commentBox(st *State, id int, key string, children func()) {
	box := ui.Column().Key(key).Style(
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Padding(theme.Space2),
		style.Gap(theme.Space2),
		style.Background(theme.SurfaceCard),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(1, 0, 1, 0),
	)
	size := box.Size()
	ui.Watch(func() float32 { return size.Get().Height }, func(h, _ float32) {
		if h > 0 && st.heights[id] != h {
			st.heights[id] = h
			st.touch()
		}
	})
	box.Children(children)
}

func commentLines(label string) {
	ui.Text(label).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
}

func commentFooter(children func()) {
	ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space1), style.Align(style.Center), style.Justify(style.End)).Children(children)
}

func viewCommentDraft(st *State, path string, actions Actions) {
	draft := st.draft
	submit := func(dest kit.CiteDest) {
		if quote, ok := st.submitDraft(path); ok {
			actions.CiteCode(quote, dest)
		}
	}
	commentBox(st, draft.id, "line-comment-draft", func() {
		commentLines(draft.lines())
		area := kit.TextArea(draft.text).Lines(2, 6).Placeholder(locales.LineCommentPlaceholder())
		area.OnTextKey(func(k ui.TextKey) bool {
			if area.Composing() {
				return false
			}
			switch {
			case k.Key == ui.KeyEscape && k.Mods == 0:
				st.closeDraft()
			case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
				submit(kit.CiteDest{})
			default:
				return false
			}
			return true
		})
		area.Key("line-comment-text").Label(locales.LineCommentPlaceholder()).Style(style.Width(style.Fill), theme.Text(theme.TextMD))
		area.AutoFocus()
		commentFooter(func() {
			kit.SmallGhostButton(locales.CommonCancel()).Key("line-comment-cancel").OnClick(st.closeDraft)
			kit.CiteActions(kit.CiteSpec{ChatKey: "line-comment-chat", SideKey: "line-comment-side", Side: actions.Side, Cite: submit})
		})
	})
}

func viewComment(st *State, c *lineComment, path string, actions Actions) {
	commentBox(st, c.id, "line-comment:"+strconv.Itoa(c.id), func() {
		commentLines(c.lines())
		ui.Text(c.body).Style(theme.Text(theme.TextMD), style.TextColor(style.Palette.Text), style.MaxLines(8))
		commentFooter(func() {
			theme.SmallIconButton("trash", locales.LineCommentDelete()).Key("line-comment-delete").OnClick(func() { st.removeComment(c.id) })
			kit.CiteActions(kit.CiteSpec{
				ChatKey: "line-comment-resend",
				SideKey: "line-comment-resend-side",
				Side:    actions.Side,
				Cite: func(dest kit.CiteDest) {
					if quote, ok := c.quote(path); ok {
						actions.CiteCode(quote, dest)
					}
				},
			})
		})
	})
}

type fileSelection struct {
	start int
	end   int
}

func selectedLines(ed *editor.State) fileSelection {
	sel := ed.Selection()
	if sel.Empty() || strings.TrimSpace(ed.Buffer.Slice(sel.Start(), sel.End())) == "" {
		return fileSelection{}
	}
	from, to := ed.Buffer.Pos(sel.Start()), ed.Buffer.Pos(sel.End())
	if to.Col == 0 && to.Line > from.Line {
		to.Line--
	}
	return fileSelection{from.Line + 1, to.Line + 1}
}

func fileQuote(path string, ed *editor.State) (session.CodeQuote, bool) {
	lines := selectedLines(ed)
	sel := ed.Selection()
	return session.NewCodeQuote(path, lines.start, lines.end, ed.Buffer.Slice(sel.Start(), sel.End()), "", "")
}

func viewFileSelectionCite(lines *ui.Signal[fileSelection], ed *editor.State, path string, right func() float32, actions Actions) {
	if actions.CiteCode == nil {
		return
	}
	ui.AfterFrame(func() { lines.Set(selectedLines(ed)) })
	ui.Show(func() bool { return lines.Get() != fileSelection{} }, func() {
		ui.Row().Key("ws-selection-cite").Style(
			style.Position(style.Absolute),
			style.Right(right),
			style.Bottom(theme.Space3),
			style.ZIndex(5),
			style.Padding(theme.SpaceHalf),
			theme.PopoverSurface(),
			style.Radius(theme.RadiusLG),
		).Children(func() {
			kit.CiteActions(kit.CiteSpec{
				ChatKey: "file-cite",
				SideKey: "file-cite-side",
				Flat:    true,
				Side:    actions.Side,
				Cite: func(dest kit.CiteDest) {
					if quote, ok := fileQuote(path, ed); ok {
						actions.CiteCode(quote, dest)
					}
				},
			})
		})
	})
}
