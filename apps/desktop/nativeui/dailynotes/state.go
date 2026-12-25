package dailynotes

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const (
	saveDelay    = 600 * time.Millisecond
	retryDelay   = 5 * time.Second
	savingShown  = 400 * time.Millisecond
	requestLimit = 15 * time.Second
	flushLimit   = 3 * time.Second
)

type Phase int

const (
	Quiet Phase = iota
	Saving
	SaveFailed
	Conflicted
)

type LoadPhase int

const (
	Loading LoadPhase = iota
	Ready
	LoadFailed
)

type Actions struct {
	RunUI        func(func())
	OpenSession  func(id string)
	OpenExternal func(url string)
}

type note struct {
	date      string
	doc       *richtext.Document
	base      revision
	source    string
	rev       string
	updatedAt int64
	mine      map[string]bool

	load     *ui.Signal[LoadPhase]
	phase    *ui.Signal[Phase]
	comments *ui.Signal[[]gateway.DailyComment]
	looks    *ui.Signal[int]

	dirty     bool
	composing bool
	settled   []func()
	lookKey   string
	scan      *scan
	quoted    []textRange
	quotedAt  uint64
	pending   *gateway.DailyNote
	saving    chan outcome
	timer     *time.Timer
}

type outcome struct {
	content string
	version uint64
	noop    bool
	res     gateway.DailySaveResult
	saved   revision
	err     error
}

type State struct {
	Open         *ui.Signal[bool]
	CommentsOpen *ui.Signal[bool]
	Actions      Actions

	hub       *session.Hub
	current   *ui.Signal[*note]
	notes     map[string]*note
	connected bool
	focus     focusReport
	history   historyState
	remark    remarkState
	link      linkState
	sending   *ui.Signal[bool]
}

func NewState(hub *session.Hub, act Actions) *State {
	return &State{
		Open:         ui.NewSignal(false),
		CommentsOpen: ui.NewSignal(false),
		Actions:      act,
		hub:          hub,
		current:      ui.NewSignal[*note](nil),
		notes:        map[string]*note{},
		history:      newHistoryState(),
		remark:       newRemarkState(),
		link:         newLinkState(),
		sending:      ui.NewSignal(false),
	}
}

func newNote(date string) *note {
	return &note{
		date:     date,
		doc:      richtext.NewDocument(richtext.Text{}),
		mine:     map[string]bool{},
		load:     ui.NewSignal(Loading),
		phase:    ui.NewSignal(Quiet),
		comments: ui.NewSignalFunc([]gateway.DailyComment(nil), nil),
		looks:    ui.NewSignal(0),
	}
}

func (s *State) Date() string {
	if n := s.current.Get(); n != nil {
		return n.date
	}
	return ""
}

func (s *State) Show(date string) {
	if date == "" {
		date = session.Today()
	}
	prev := s.current.Peek()
	if prev == nil || prev.date != date {
		if prev != nil {
			s.leave(prev)
		}
		n := s.notes[date]
		if n == nil {
			n = newNote(date)
			s.notes[date] = n
		}
		s.current.Set(n)
		s.fetch(n)
	}
	s.Open.Set(true)
}

func (s *State) Toggle() {
	if s.Open.Peek() {
		s.Close()
		return
	}
	s.Show("")
}

func (s *State) Close() {
	if !s.Open.Peek() {
		return
	}
	s.Open.Set(false)
	if n := s.current.Peek(); n != nil {
		s.leave(n)
	}
}

func (s *State) leave(n *note) {
	s.settleRemark()
	s.link.open.Set(false)
	s.compose(n, false)
	s.clearFocus()
	s.applyPending(n)
	s.save(n)
}

func (s *State) Step(days int) {
	n := s.current.Peek()
	if n == nil {
		return
	}
	if at, err := time.ParseInLocation(session.DailyDateLayout, n.date, time.Local); err == nil {
		s.Show(at.AddDate(0, 0, days).Format(session.DailyDateLayout))
	}
}

func (s *State) SyncHub() {
	connected := s.hub.Connected && s.hub.Client != nil
	was := s.connected
	s.connected = connected
	if connected && !was {
		for _, n := range s.notes {
			if n.dirty || n == s.current.Peek() {
				s.fetch(n)
			}
		}
	}
	if n := s.current.Peek(); n != nil && s.Open.Peek() {
		s.syncLooks(n)
	}
}

func (s *State) fetch(n *note) {
	client := s.hub.Client
	if client == nil {
		if n.load.Peek() == Loading {
			n.load.Set(LoadFailed)
		}
		return
	}
	if n.load.Peek() == LoadFailed {
		n.load.Set(Loading)
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
		defer cancel()
		got, comments, err := gateway.DailyRead(ctx, client, n.date)
		saved := newRevision(parse(got.Content))
		s.Actions.RunUI(func() {
			if err != nil {
				if n.load.Peek() != Ready {
					n.load.Set(LoadFailed)
				}
				return
			}
			n.setComments(comments)
			if n.load.Peek() == Ready {
				s.receive(n, got)
				if n.dirty {
					s.save(n)
				}
				return
			}
			n.adopt(got, saved)
			n.doc.SetText(n.base.text)
			n.load.Set(Ready)
		})
	}()
}

func (n *note) adopt(got gateway.DailyNote, saved revision) {
	n.source, n.rev, n.updatedAt = got.Content, got.Rev, got.UpdatedAt
	n.base = saved
}

func (s *State) OnNote(got gateway.DailyNote) {
	if n := s.notes[got.Date]; n != nil && n.load.Peek() == Ready {
		s.receive(n, got)
	}
	s.refreshHistory()
}

func (s *State) OnComments(date string, comments []gateway.DailyComment) {
	if n := s.notes[date]; n != nil {
		n.setComments(comments)
	}
}

func (n *note) setComments(comments []gateway.DailyComment) {
	n.quoted = nil
	n.comments.Set(comments)
	n.repaint()
}

func (s *State) receive(n *note, got gateway.DailyNote) {
	if n.saving != nil || n.composing {
		n.pending = &got
		return
	}
	if got.Rev == n.rev || n.mine[got.Rev] && got.UpdatedAt <= n.updatedAt {
		return
	}
	theirs := newRevision(parse(got.Content))
	conflict := mergeInto(n.doc, n.base, theirs)
	n.adopt(got, theirs)
	if conflict {
		n.phase.Set(Conflicted)
	}
	if n.dirty {
		s.scheduleSave(n, saveDelay)
	}
}

func (s *State) applyPending(n *note) {
	if got := n.pending; got != nil && n.saving == nil && !n.composing {
		n.pending = nil
		s.receive(n, *got)
	}
}

func (s *State) edited(n *note) {
	n.dirty = true
	if n.phase.Peek() == Conflicted {
		n.phase.Set(Quiet)
	}
	s.scheduleSave(n, saveDelay)
	s.reportFocus(n)
}

func (s *State) compose(n *note, composing bool) {
	if n.composing == composing {
		return
	}
	n.composing = composing
	if !composing {
		s.applyPending(n)
		for _, fn := range n.settled {
			fn()
		}
		n.settled = nil
		if n.dirty {
			s.scheduleSave(n, saveDelay)
		}
	}
}

func (s *State) whenSettled(n *note, fn func()) {
	if n.composing {
		n.settled = append(n.settled, fn)
		return
	}
	fn()
}

func (s *State) scheduleSave(n *note, delay time.Duration) {
	if n.timer != nil {
		n.timer.Stop()
	}
	n.timer = time.AfterFunc(delay, func() {
		s.Actions.RunUI(func() { s.save(n) })
	})
}

func (s *State) save(n *note) {
	client := s.hub.Client
	if !n.dirty || n.saving != nil || n.composing || n.load.Peek() != Ready {
		return
	}
	if n.timer != nil {
		n.timer.Stop()
	}
	if client == nil {
		n.phase.Set(SaveFailed)
		return
	}
	done := make(chan outcome, 1)
	n.saving = done
	n.doc.BreakUndoCoalescing()
	doc, version, source, rev := n.doc.Text(), n.doc.Version(), n.source, n.rev
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
		defer cancel()
		done <- write(ctx, client, n.date, source, rev, doc, version)
		s.Actions.RunUI(func() { s.settle(n, done) })
	}()
	time.AfterFunc(savingShown, func() {
		s.Actions.RunUI(func() {
			if n.saving == done && n.phase.Peek() == Quiet {
				n.phase.Set(Saving)
			}
		})
	})
}

func write(ctx context.Context, client gateway.JSONPort, date, source, rev string, doc richtext.Text, version uint64) outcome {
	out := outcome{version: version, content: compose(source, doc)}
	if out.content == source {
		out.noop = true
		return out
	}
	out.res, out.err = gateway.DailySave(ctx, client, date, out.content, rev)
	if out.err == nil {
		out.saved = newRevision(parse(out.res.Note.Content))
	}
	return out
}

func (s *State) settle(n *note, done chan outcome) {
	if n.saving != done {
		return
	}
	select {
	case out := <-done:
		s.finish(n, out)
	default:
	}
}

func (s *State) finish(n *note, out outcome) {
	n.saving = nil
	switch {
	case out.err != nil:
		n.phase.Set(SaveFailed)
		s.applyPending(n)
		s.scheduleSave(n, retryDelay)
		return
	case !out.noop && out.res.Conflict():
		n.pending = nil
		s.receive(n, out.res.Note)
		if n.phase.Peek() == Saving {
			n.phase.Set(Quiet)
		}
		s.save(n)
		return
	case !out.noop:
		n.adopt(out.res.Note, out.saved)
		n.mine[n.rev] = true
	}
	if n.phase.Peek() != Conflicted {
		n.phase.Set(Quiet)
	}
	n.dirty = n.doc.Version() != out.version
	s.applyPending(n)
	if n.dirty {
		s.scheduleSave(n, saveDelay)
	}
}

func (s *State) FlushSync() {
	deadline := time.Now().Add(flushLimit)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	client := s.hub.Client
	for _, n := range s.notes {
		n.composing = false
		if n.timer != nil {
			n.timer.Stop()
		}
		for range 3 {
			if n.saving == nil {
				if !n.dirty || client == nil || n.load.Peek() != Ready {
					break
				}
				n.saving = make(chan outcome, 1)
				n.saving <- write(ctx, client, n.date, n.source, n.rev, n.doc.Text(), n.doc.Version())
			}
			select {
			case out := <-n.saving:
				n.saving = nil
				s.settleFlush(n, out)
			case <-ctx.Done():
				return
			}
		}
	}
}

func (s *State) settleFlush(n *note, out outcome) {
	switch {
	case out.err != nil:
	case !out.noop && out.res.Conflict():
		mergeInto(n.doc, n.base, out.saved)
		n.adopt(out.res.Note, out.saved)
	default:
		if !out.noop {
			n.adopt(out.res.Note, out.saved)
			n.mine[n.rev] = true
		}
		n.dirty = n.doc.Version() != out.version
	}
}
