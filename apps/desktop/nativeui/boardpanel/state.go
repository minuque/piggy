package boardpanel

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

const requestLimit = 25 * time.Second

var errOffline = errors.New("gateway is not connected")

type Phase int

const (
	Loading Phase = iota
	Ready
	Failed
)

type Actions struct {
	RunUI        func(func())
	Client       func() gateway.JSONPort
	OpenExternal func(url string)
	SaveFile     func(defaultName, filterName, ext string, data []byte) error
	FileName     func(sessionID string) string
	Cite         func(sessionID, label, text string, dest kit.CiteDest)
	Side         kit.SideCite
	Drags        *kit.CiteDrags
	Notify       func(kind, text string)
	CanAttach    func() bool
	Annotate     func(picture ui.ImageSource)
	ReadText     func() string
	ReadImage    func() []byte
	WriteText    func(text string)
}

type State struct {
	Open         *ui.Signal[bool]
	ClearConfirm *ui.Signal[bool]
	Session      *ui.Signal[string]
	Count        *ui.Signal[int]
	Selected     *ui.Signal[int]
	Phase        *ui.Signal[Phase]
	ErrText      *ui.Signal[string]
	Editing      *ui.Signal[bool]
	Drawing      *ui.Signal[*boarddraw.Board]
	Actions      Actions

	camera  *ui.Signal[camera]
	picked  *ui.Signal[*selection]
	tool    *ui.Signal[string]
	history *ui.Signal[int]
	look    *ui.Signal[look]
	client  gateway.JSONPort
	loading int
	settle  func()

	mu        sync.Mutex
	open      bool
	darkMode  bool
	session   string
	selection *selection
	books     map[string]*book
}

type selection struct {
	sessionID string
	ids       []string
}

func NewState() *State {
	return &State{
		Open:         ui.NewSignal(false),
		ClearConfirm: ui.NewSignal(false),
		Session:      ui.NewSignal(""),
		Count:        ui.NewSignal(0),
		Selected:     ui.NewSignal(0),
		Phase:        ui.NewSignal(Loading),
		ErrText:      ui.NewSignal(""),
		Editing:      ui.NewSignal(false),
		Drawing:      ui.NewSignal[*boarddraw.Board](nil),
		camera:       ui.NewSignal(camera{}),
		picked:       ui.NewSignal[*selection](nil),
		tool:         ui.NewSignal(toolSelect),
		history:      ui.NewSignal(0),
		look:         ui.NewSignal(defaultLook),
		books:        map[string]*book{},
	}
}

func (s *State) runUI(fn func()) {
	if s.Actions.RunUI != nil {
		s.Actions.RunUI(fn)
		return
	}
	fn()
}

func (s *State) port() (gateway.JSONPort, error) {
	if s.Actions.Client != nil {
		if c := s.Actions.Client(); c != nil {
			return c, nil
		}
	}
	return nil, errOffline
}

func (s *State) background(work func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
	defer cancel()
	return work(ctx)
}

func (s *State) book(sessionID string) *book {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.books[sessionID]
}

func (s *State) current() *book { return s.book(s.Session.Peek()) }

func (s *State) Toggle() {
	if s.Open.Peek() {
		s.Close()
		return
	}
	s.Show()
}

func (s *State) Show() {
	if s.Open.Peek() {
		return
	}
	s.Open.Set(true)
	s.mu.Lock()
	s.open = true
	s.mu.Unlock()
	s.present()
}

func (s *State) Close() {
	if !s.Open.Peek() {
		return
	}
	s.Open.Set(false)
	s.ClearConfirm.Set(false)
	s.mu.Lock()
	s.open = false
	s.mu.Unlock()
	s.leave()
}

func (s *State) ToggleEditing() {
	if s.Editing.Peek() {
		s.leave()
		return
	}
	s.Edit()
}

func (s *State) Edit() {
	if s.Open.Peek() && s.current() != nil && s.Phase.Peek() == Ready {
		s.tool.Set(toolSelect)
		s.Editing.Set(true)
	}
}

func (s *State) Settle() {
	if s.settle != nil {
		s.settle()
	}
}

func (s *State) leave() {
	s.Settle()
	s.Editing.Set(false)
	s.tool.Set(toolSelect)
	if b := s.current(); b != nil {
		go s.save(b)
	}
}

func (s *State) SyncSession(sessionID string) {
	client, _ := s.port()
	changed := sessionID != s.Session.Peek()
	if !changed && client == s.client {
		return
	}
	s.client = client
	if changed {
		s.leave()
		s.Session.Set(sessionID)
		s.Drawing.Set(nil)
		s.camera.Set(camera{})
		s.Count.Set(0)
		s.Selected.Set(0)
		s.picked.Set(nil)
		s.ClearConfirm.Set(false)
	}
	s.mu.Lock()
	s.session = sessionID
	s.mu.Unlock()
	s.refreshCount(sessionID)
	if s.Open.Peek() {
		s.present()
	}
}

func (s *State) refreshCount(sessionID string) {
	client, err := s.port()
	if sessionID == "" || err != nil {
		return
	}
	go func() {
		_ = s.background(func(ctx context.Context) error {
			summary, err := gateway.BoardSummaryOf(ctx, client, sessionID)
			if err == nil {
				s.runUI(func() {
					if s.Session.Peek() == sessionID && s.Drawing.Peek() == nil {
						s.Count.Set(summary.ElementCount)
					}
				})
			}
			return err
		})
	}()
}

func (s *State) OnBoard(summary gateway.BoardSummary) {
	if summary.SessionID != s.Session.Peek() {
		return
	}
	b := s.current()
	if b == nil {
		s.Count.Set(summary.ElementCount)
		return
	}
	b.mu.Lock()
	known := b.rev == summary.Rev
	b.mu.Unlock()
	if !known {
		go s.pull(b)
	}
}

func (s *State) SetAppearance(dark bool) {
	s.mu.Lock()
	s.darkMode = dark
	s.mu.Unlock()
}

func (s *State) dark() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.darkMode
}

func (s *State) present() {
	sessionID := s.Session.Peek()
	if sessionID == "" {
		return
	}
	if b := s.current(); b != nil {
		s.redraw(b)
		go s.pull(b)
		return
	}
	s.Phase.Set(Loading)
	s.loading++
	turn := s.loading
	client, err := s.port()
	go func() {
		var b *book
		var board *boarddraw.Board
		if err == nil {
			err = s.background(func(ctx context.Context) error {
				read, err := gateway.BoardRead(ctx, client, sessionID)
				if err != nil {
					return err
				}
				read.SessionID = sessionID
				if b, err = newBook(read); err != nil {
					return err
				}
				board, err = boarddraw.Compose(b.content(b.doc()), fonts(), nil)
				return err
			})
		}
		s.runUI(func() {
			if s.Session.Peek() != sessionID || s.loading != turn {
				return
			}
			if err != nil {
				s.fail(err)
				return
			}
			s.mu.Lock()
			s.books[sessionID] = b
			s.mu.Unlock()
			s.show(b, board)
		})
	}()
}

func (s *State) fail(err error) {
	s.Editing.Set(false)
	s.ErrText.Set(err.Error())
	s.Phase.Set(Failed)
}

func (s *State) redraw(b *book) {
	if s.current() != b {
		return
	}
	board, err := boarddraw.Compose(b.content(b.doc()), fonts(), s.Drawing.Peek())
	if err != nil {
		s.fail(err)
		return
	}
	s.show(b, board)
}

func (s *State) show(b *book, board *boarddraw.Board) {
	doc := b.doc()
	s.Drawing.Set(board)
	s.Count.Set(len(doc.Roots()))
	if doc.Len() == 0 && !s.Editing.Peek() {
		s.camera.Set(camera{})
	}
	ids := s.selectedIDs(b.sessionID)
	kept := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !doc.Has(id) })
	if len(kept) != len(ids) {
		s.setSelection(b.sessionID, kept)
	}
	s.history.Set(s.history.Peek() + 1)
	s.Phase.Set(Ready)
}

func (s *State) change(work func(*boardedit.Edit)) {
	b := s.current()
	if b == nil {
		return
	}
	next := b.doc().Edit(work)
	board, err := boarddraw.Compose(b.content(next), fonts(), s.Drawing.Peek())
	if err != nil {
		s.report(err, func(text string) string { return locales.ErrBoardPaste(text) })
		return
	}
	b.mu.Lock()
	changed := b.sheet.Commit(next)
	b.mu.Unlock()
	if changed {
		s.show(b, board)
		s.saveLater(b)
	}
}

func (s *State) saveLater(b *book) { b.later(saveDelay, func() { s.save(b) }) }

func (s *State) Undo() { s.step((*boardedit.Sheet).Undo) }
func (s *State) Redo() { s.step((*boardedit.Sheet).Redo) }

func (s *State) step(move func(*boardedit.Sheet) bool) {
	b := s.current()
	if b == nil {
		return
	}
	s.Settle()
	b.mu.Lock()
	changed := move(b.sheet)
	b.mu.Unlock()
	if changed {
		s.redraw(b)
		s.saveLater(b)
	}
}

func (s *State) can(ask func(*boardedit.Sheet) bool) bool {
	s.history.Get()
	b := s.current()
	if b == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return ask(b.sheet)
}

func (s *State) save(b *book) {
	err := s.push(b, requestLimit)
	b.mu.Lock()
	told := b.failed
	b.failed = err != nil
	b.mu.Unlock()
	if err == nil {
		s.forget(b)
		return
	}
	if !told {
		s.report(err, func(text string) string { return locales.ErrBoardSave(text) })
	}
	b.later(retryDelay, func() { s.save(b) })
}

func (s *State) push(b *book, limit time.Duration) error {
	if !b.dirty() {
		return nil
	}
	client, err := s.port()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	merged, err := b.save(ctx, client)
	if merged {
		s.runUI(func() { s.redraw(b) })
	}
	return err
}

func (s *State) forget(b *book) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b.sessionID != s.session && s.books[b.sessionID] == b {
		delete(s.books, b.sessionID)
	}
}

func (s *State) pull(b *book) {
	client, err := s.port()
	if err != nil {
		return
	}
	_ = s.background(func(ctx context.Context) error {
		changed, err := b.pull(ctx, client)
		if changed && err == nil {
			s.runUI(func() { s.redraw(b) })
			if b.dirty() {
				s.saveLater(b)
			}
		}
		return err
	})
}

func (s *State) flush(sessionID string) error {
	if b := s.book(sessionID); b != nil {
		return s.push(b, flushLimit)
	}
	return nil
}

func (s *State) FlushSync() {
	s.mu.Lock()
	books := make([]*book, 0, len(s.books))
	for _, b := range s.books {
		books = append(books, b)
	}
	s.mu.Unlock()
	var wait sync.WaitGroup
	for _, b := range books {
		wait.Go(func() { _ = s.push(b, flushLimit) })
	}
	wait.Wait()
}

func (s *State) setSelection(sessionID string, ids []string) {
	picked := &selection{sessionID: sessionID, ids: ids}
	s.mu.Lock()
	s.selection = picked
	s.mu.Unlock()
	if s.Session.Peek() == sessionID {
		s.picked.Set(picked)
		s.Selected.Set(len(ids))
	}
}

func (s *State) selectedIDs(sessionID string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selection == nil || s.selection.sessionID != sessionID {
		return []string{}
	}
	return append([]string{}, s.selection.ids...)
}
