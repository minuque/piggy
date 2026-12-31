package boardpanel

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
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
	Actions      Actions

	shown    *ui.Signal[*page]
	client   gateway.JSONPort
	createMu sync.Mutex
	loadMu   sync.Mutex

	mu             sync.Mutex
	win            *mygo.Window
	newPage        func() (*page, error)
	page           *page
	users          int
	open           bool
	darkMode       bool
	pageBackground string
	session        string
	loaded         string
	selection      selection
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
	s.users++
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
	s.release()
}

func (s *State) SyncSession(sessionID string) {
	client, _ := s.port()
	changed := sessionID != s.Session.Peek()
	if !changed && client == s.client {
		return
	}
	s.client = client
	if changed {
		s.Session.Set(sessionID)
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
	live := s.open && s.loaded == summary.SessionID
	s.mu.Unlock()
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
	s.mu.Lock()
	ready := s.loaded == sessionID
	s.mu.Unlock()
	if !ready || s.Phase.Peek() == Failed {
		s.Phase.Set(Loading)
	}
	go s.load(sessionID)
}

func (s *State) load(sessionID string) {
	s.loadMu.Lock()
	defer s.loadMu.Unlock()
	s.mu.Lock()
	wanted := s.open && s.session == sessionID
	s.mu.Unlock()
	if !wanted {
		return
	}
	err := s.background(func(ctx context.Context) error {
		return s.with(ctx, func(p *page) error {
			if err := p.call(ctx, nil, "loadScene", sessionID, s.theme()); err != nil {
				return err
			}
			s.mu.Lock()
			s.loaded = sessionID
			s.mu.Unlock()
			return nil
		})
	})
	s.runUI(func() {
		if s.Session.Peek() != sessionID {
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
	s.selection = selection{sessionID: sessionID, ids: ids}
	s.mu.Unlock()
	s.runUI(func() {
		if s.Session.Peek() == sessionID {
			s.Selected.Set(len(ids))
		}
	})
}

func (s *State) selectedIDs(sessionID string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selection.sessionID != sessionID {
		return []string{}
	}
	return append([]string{}, s.selection.ids...)
}
