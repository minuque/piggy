package transcript

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	noteLineHeight    = 16
	quoteContextRunes = 40
	quoteMarkHold     = 2400 * time.Millisecond
)

var fileLinkMarkdown = regexp.MustCompile(`\[(?:\\.|[^\]\\])*\]\(` + userPartScheme + `file:([^\s)]*)(?: "(?:\\.|[^"\\])*")?\)`)

type noteSelection struct {
	mark quoteMark
	el   ui.Element
	top  float32
}

type noteState struct {
	quoteMark   *ui.Signal[quoteMark]
	noteSel     noteSelection
	noteText    *ui.Signal[string]
	noteBarOpen *ui.Signal[bool]
	noteEditing *ui.Signal[bool]
	noteAt      *ui.Signal[ui.Point]
	notePointer ui.Point
}

func newNoteState() noteState {
	return noteState{
		noteText:    ui.NewSignal(""),
		noteBarOpen: ui.NewSignal(false),
		noteEditing: ui.NewSignal(false),
		noteAt:      ui.NewSignal(ui.Point{}),
		quoteMark:   ui.NewSignal(quoteMark{}),
	}
}

func selectionMarkdown(parts []ui.SelectedText) string {
	return strings.TrimSpace(fileLinkMarkdown.ReplaceAllStringFunc(markdown.CopyMarkdown(parts), func(link string) string {
		path, err := url.QueryUnescape(fileLinkMarkdown.FindStringSubmatch(link)[1])
		if err != nil {
			return link
		}
		return inlineCode(path)
	}))
}

func selectedParts(root ui.Element) []ui.SelectedText {
	return slices.DeleteFunc(slices.Clone(root.SelectedTexts()), func(p ui.SelectedText) bool { return p.Start >= p.End })
}

func (s *State) selectedReply(parts []ui.SelectedText) (noteSelection, bool) {
	if len(parts) == 0 || s.CanAnnotate == nil || !s.CanAnnotate() || s.hub == nil || session.IsDraftSessionID(s.hub.ActiveSessionID) {
		return noteSelection{}, false
	}
	for _, slot := range s.activePane.slots {
		item := slot.Row.Peek().Item
		if slot.Role != "assistant" || item == nil || slot.body == nil || !slot.body.Valid() || !slot.Done.Peek() {
			continue
		}
		body := slot.body.Bounds()
		outside := func(p ui.SelectedText) bool {
			b := p.Element.Bounds()
			return !body.Contains(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		}
		if outside(parts[0]) {
			continue
		}
		quote := selectionMarkdown(parts)
		if quote == "" || slices.ContainsFunc(parts, outside) {
			return noteSelection{}, false
		}
		before := []rune(parts[0].Text)[:parts[0].Start]
		before = before[max(0, len(before)-quoteContextRunes):]
		before = before[slices.Index(before, '\uFFFC')+1:]
		return noteSelection{
			mark: quoteMark{entryID: item.ID, quote: quote, before: string(before)},
			el:   parts[0].Element,
			top:  parts[0].Element.Bounds().Y,
		}, true
	}
	return noteSelection{}, false
}

func (s *State) watchNoteSelection(root ui.Element) {
	root.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp && !ev.Canceled {
			x, y := root.LocalToWindow(ev.X, ev.Y)
			s.notePointer = ui.Point{X: x, Y: y}
		}
	})
	ui.Watch(func() string {
		if root.Selecting() {
			return ""
		}
		var key strings.Builder
		for _, p := range selectedParts(root) {
			fmt.Fprintf(&key, "%d:%d-%d ", p.Element.ID(), p.Start, p.End)
		}
		return key.String()
	}, func(_, _ string) {
		if root.Selecting() || s.noteEditing.Peek() {
			return
		}
		parts := selectedParts(root)
		sel, ok := s.selectedReply(parts)
		if ok {
			s.noteSel = sel
			first, last := parts[0].Element.Bounds(), parts[len(parts)-1].Element.Bounds()
			s.noteAt.Set(ui.Point{
				X: min(max(s.notePointer.X, first.X), first.X+first.W),
				Y: min(max(s.notePointer.Y, first.Y+min(first.H, noteLineHeight)), last.Y+last.H),
			})
		}
		s.noteBarOpen.Set(ok)
	})
	ui.AfterFrame(func() {
		if s.noteBarOpen.Peek() && (!s.noteSel.el.Valid() || s.noteSel.el.Bounds().Y != s.noteSel.top) {
			s.noteBarOpen.Set(false)
		}
	})
}

func (s *State) finishNote(send bool) {
	mark := s.noteSel.mark
	s.cancelNote()
	if mark.quote != "" && s.OnNote != nil {
		s.OnNote(mark.entryID, mark.quote, s.noteText.Peek(), send)
	}
}

func (s *State) cancelNote() {
	s.noteSel = noteSelection{}
	s.quoteMark.Set(quoteMark{})
}

type SideTarget struct {
	ID    string
	Title string
}

type pendingQuote struct {
	sessionID string
	entryID   string
	quote     string
}

func (s *State) requestQuote(sessionID, entryID, quote string) {
	if s.OnOpenQuote != nil {
		s.OnOpenQuote(sessionID, entryID, quote)
		return
	}
	s.OpenQuote(sessionID, entryID, quote)
}

func (s *State) QueueQuote(sessionID, entryID, quote string) {
	s.pendingQuote = pendingQuote{sessionID, entryID, quote}
}

func (s *State) applyPendingQuote(p *SessionPane) {
	q := s.pendingQuote
	if q.sessionID == "" || s.hub == nil || s.hub.ActiveSessionID != q.sessionID || p.ID != q.sessionID || !p.hydrated || len(p.slots) == 0 || s.hub.LoadingSession {
		return
	}
	s.pendingQuote = pendingQuote{}
	s.OpenQuote(q.sessionID, q.entryID, q.quote)
}

func (s *State) askSide(target string) {
	mark := s.noteSel.mark
	s.noteBarOpen.Set(false)
	s.cancelNote()
	if mark.quote != "" && s.OnAskSide != nil {
		s.OnAskSide(mark.entryID, mark.quote, target)
	}
}

func viewAskSideButtons(st *State) {
	if st.OnAskSide == nil {
		return
	}
	ask := kit.SmallGhostButton("").Key("note-side").Label(locales.SideChat())
	ask.Children(func() {
		theme.StaticIconFor(ask, "messages-square", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
		ui.Text(locales.SideChat())
	})
	ask.OnClick(func() { st.askSide("") })
	var targets []SideTarget
	if st.SideTargets != nil {
		targets = st.SideTargets()
	}
	if len(targets) < 2 {
		return
	}
	more := theme.SmallStaticIconButton("chevron-down", locales.SideChatPick()).Key("note-side-more")
	more.Menu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		for _, target := range targets {
			kit.MenuItem(m, target.Title, "message-square", func() { st.askSide(target.ID) })
		}
		kit.MenuItem(m, locales.SideChatNew(), "list-plus", func() { st.askSide(session.NewSideChatTarget) })
	})
}

func (s *State) OpenQuote(sessionID, entryID, quote string) {
	if s.hub != nil && sessionID != "" && sessionID != s.hub.ActiveSessionID {
		s.hub.SelectSession(sessionID)
		return
	}
	mark := quoteMark{entryID: entryID, quote: quote}
	p := s.activePane
	i := slices.IndexFunc(p.slots, func(sl *RowSlot) bool {
		item := sl.Row.Peek().Item
		if sl.Role != "assistant" || item == nil || item.ID != entryID {
			return false
		}
		_, ok := locateQuote(sl.Text.Peek(), mark)
		return ok
	})
	if i < 0 || p.listEl == nil {
		if !s.ScrollToRowID(entryID) && s.uiCtx != nil {
			s.uiCtx.AddToast(ui.Toast{Title: locales.QuoteNotFound(), Type: "warning"})
		}
		return
	}
	slot := p.slots[i]
	s.quoteMark.Set(mark)
	s.glideTo(i, style.Center)
	if s.uiCtx == nil {
		return
	}
	s.uiCtx.After(scrollGlide.Duration+50*time.Millisecond, func() {
		if s.activePane == p && s.quoteMark.Peek() == mark && slot.body != nil && slot.body.Valid() && slot.body.Bounds().H > p.listEl.Size().Peek().Height {
			slot.body.ScrollToAnchor(quoteAnchor)
		}
	})
	s.uiCtx.After(quoteMarkHold, func() {
		if s.quoteMark.Peek() == mark {
			s.quoteMark.Set(quoteMark{})
		}
	})
}

func viewNoteLayer(ts *theme.ThemeState, st *State, root ui.Element) {
	anchor := kit.PointAnchor(root, st.noteAt.Get)
	place := ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: theme.Space3}

	ui.PopoverBase(anchor, st.noteBarOpen, func(panel ui.Element) {
		panel.Key("note-bar").Style(style.Direction(style.Horizontal), style.Align(style.Center), theme.PopoverSurface(), style.Radius(theme.RadiusMD), style.Padding(theme.SpaceHalf), kit.PopoverMotion(ui.SideBottom))
		panel.Children(func() {
			btn := kit.SmallGhostButton("").Key("note-add").Label(locales.NoteAdd())
			btn.Children(func() {
				theme.StaticIconFor(btn, "quote", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
				ui.Text(locales.NoteAdd())
			})
			btn.OnClick(func() {
				st.noteText.Set("")
				st.noteEditing.Set(true)
				st.noteBarOpen.Set(false)
				st.quoteMark.Set(st.noteSel.mark)
			})
			viewAskSideButtons(st)
		})
	}, place)

	kit.NoteEditor(ts, anchor, kit.NoteEditorSpec{
		Open:   st.noteEditing,
		Text:   st.noteText,
		Place:  place,
		Fits:   session.ReplyCommentFits,
		Save:   st.finishNote,
		Cancel: st.cancelNote,
		Dismiss: func() {
			if strings.TrimSpace(st.noteText.Peek()) == "" {
				st.cancelNote()
			} else {
				st.finishNote(false)
			}
		},
	})
}
