package boardpanel

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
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

	camera   *ui.Signal[camera]
	picked   *ui.Signal[*selection]
	shown    *ui.Signal[*page]
	client   gateway.JSONPort
	createMu sync.Mutex
	loadMu   sync.Mutex
	drawMu   sync.Mutex
	drawn    string
	edits    int

	mu             sync.Mutex
	win            *mygo.Window
	newPage        func() (*page, error)
	page           *page
	users          int
	open           bool
	editing        bool
	darkMode       bool
	pageBackground string
	session        string
	loaded         string
	selection      *selection
}

type selection struct {
	sessionID string
	ids       []string
}

func NewState() *State {
	s := &State{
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
		shown:        ui.NewSignal[*page](nil),
	}
	s.newPage = s.newWebPage
	serve(s)
	return s
}

func (s *State) SetWindow(win *mygo.Window) {
	s.mu.Lock()
	s.win = win
	s.mu.Unlock()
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
	s.stopEditing()
}

func (s *State) ToggleEditing() {
	if s.Editing.Peek() {
		s.Done()
		return
	}
	s.Edit()
}

func (s *State) Edit() {
	if s.Editing.Peek() || !s.Open.Peek() || s.Session.Peek() == "" {
		return
	}
	s.edits++
	s.Editing.Set(true)
	s.mu.Lock()
	s.editing = true
	s.users++
	s.mu.Unlock()
	s.Phase.Set(Loading)
	s.present()
}

func (s *State) Done() {
	if !s.Editing.Peek() {
		return
	}
	sessionID, edit := s.Session.Peek(), s.edits
	go func() {
		if err := s.flush(sessionID); err != nil {
			s.report(err, func(text string) string { return text })
			return
		}
		s.draw(sessionID, edit)
	}()
}

func (s *State) stopEditing() {
	if !s.Editing.Peek() {
		return
	}
	s.Editing.Set(false)
	s.mu.Lock()
	s.editing = false
	s.mu.Unlock()
	s.release()
}

func (s *State) editingNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.editing
}

func (s *State) SyncSession(sessionID string) {
	client, _ := s.port()
	changed := sessionID != s.Session.Peek()
	if !changed && client == s.client {
		return
	}
	s.client = client
	if changed {
		s.stopEditing()
		s.Session.Set(sessionID)
		s.Drawing.Set(nil)
		s.drawn = ""
		s.camera.Set(camera{})
		s.Count.Set(0)
		s.Selected.Set(0)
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
		ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
		defer cancel()
		summary, err := gateway.BoardSummaryOf(ctx, client, sessionID)
		if err != nil {
			return
		}
		s.runUI(func() {
			if s.Session.Peek() == sessionID {
				s.Count.Set(summary.ElementCount)
			}
		})
	}()
}

func (s *State) OnBoard(summary gateway.BoardSummary) {
	if summary.SessionID != s.Session.Peek() {
		return
	}
	s.Count.Set(summary.ElementCount)
	s.mu.Lock()
	p := s.page
	open, editing := s.open, s.editing
	live := editing && s.loaded == summary.SessionID
	s.mu.Unlock()
	if open && !editing {
		go s.draw(summary.SessionID, 0)
	}
	if live && p != nil {
		go func() {
			_ = s.background(func(ctx context.Context) error { return p.call(ctx, nil, "refresh", summary.Rev) })
		}()
	}
}

func (s *State) SetAppearance(dark bool, background string) {
	s.mu.Lock()
	switched := s.darkMode != dark
	repainted := s.pageBackground != background
	s.darkMode, s.pageBackground = dark, background
	p, awake := s.page, s.users > 0
	s.mu.Unlock()
	if p == nil {
		return
	}
	if repainted && p.paint != nil {
		p.paint(background)
	}
	if switched && awake {
		go func() {
			_ = s.background(func(ctx context.Context) error { return p.call(ctx, nil, "setTheme", s.theme()) })
		}()
	}
}

func (s *State) dark() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.darkMode
}

func (s *State) theme() string {
	if s.dark() {
		return "dark"
	}
	return "light"
}

func (s *State) background(work func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), requestLimit)
	defer cancel()
	return work(ctx)
}

func (s *State) present() {
	sessionID := s.Session.Peek()
	if sessionID == "" {
		return
	}
	if s.Editing.Peek() {
		s.mu.Lock()
		ready := s.loaded == sessionID
		s.mu.Unlock()
		if !ready || s.Phase.Peek() == Failed {
			s.Phase.Set(Loading)
		}
		go s.load(sessionID)
		return
	}
	if s.drawn != sessionID || s.Phase.Peek() == Failed {
		s.Phase.Set(Loading)
	}
	go s.draw(sessionID, 0)
}

func (s *State) draw(sessionID string, finished int) {
	s.drawMu.Lock()
	defer s.drawMu.Unlock()
	s.mu.Lock()
	wanted := s.open && s.session == sessionID && s.editing == (finished > 0)
	s.mu.Unlock()
	if !wanted {
		return
	}
	var board *boarddraw.Board
	client, err := s.port()
	if err == nil {
		err = s.background(func(ctx context.Context) error {
			var err error
			board, err = s.drawing(ctx, client, sessionID)
			return err
		})
	}
	if errors.Is(err, boarddraw.ErrEmpty) {
		board, err = nil, nil
	}
	s.runUI(func() {
		if s.Session.Peek() != sessionID || s.Editing.Peek() && finished != s.edits {
			return
		}
		s.stopEditing()
		if err != nil {
			s.ErrText.Set(err.Error())
			s.Phase.Set(Failed)
			return
		}
		if board == nil {
			s.camera.Set(camera{})
		}
		s.drawn = sessionID
		s.Drawing.Set(board)
		s.keepSelected(sessionID, board)
		s.Phase.Set(Ready)
	})
}

func (s *State) keepSelected(sessionID string, board *boarddraw.Board) {
	ids := s.selectedIDs(sessionID)
	kept := slices.DeleteFunc(slices.Clone(ids), func(id string) bool {
		if board == nil {
			return true
		}
		_, ok := board.ElementBox(id)
		return !ok
	})
	if len(kept) != len(ids) {
		s.setSelection(sessionID, kept)
	}
}

func (s *State) load(sessionID string) {
	s.loadMu.Lock()
	defer s.loadMu.Unlock()
	s.mu.Lock()
	wanted := s.editing && s.session == sessionID
	s.mu.Unlock()
	if !wanted {
		return
	}
	err := s.background(func(ctx context.Context) error {
		return s.with(ctx, func(p *page) error {
			if err := p.call(ctx, nil, "loadScene", sessionID, s.theme(), s.selectedIDs(sessionID)); err != nil {
				return err
			}
			s.mu.Lock()
			s.loaded = sessionID
			s.mu.Unlock()
			return nil
		})
	})
	s.runUI(func() {
		if s.Session.Peek() != sessionID || !s.Editing.Peek() {
			return
		}
		if err != nil {
			s.ErrText.Set(err.Error())
			s.Phase.Set(Failed)
			return
		}
		s.Phase.Set(Ready)
	})
}

func (s *State) setSelection(sessionID string, ids []string) {
	s.mu.Lock()
	picked := &selection{sessionID: sessionID, ids: ids}
	s.selection = picked
	s.mu.Unlock()
	s.runUI(func() {
		if s.Session.Peek() == sessionID {
			s.picked.Set(picked)
			s.Selected.Set(len(ids))
		}
	})
}

func (s *State) selectedIDs(sessionID string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selection == nil || s.selection.sessionID != sessionID {
		return []string{}
	}
	return append([]string{}, s.selection.ids...)
}
