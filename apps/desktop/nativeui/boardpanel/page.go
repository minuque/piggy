package boardpanel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	flushLimit = 5 * time.Second
	sleepTries = 20
	sleepRetry = 100 * time.Millisecond
)

var errNoWindow = errors.New("the board window is not attached")

type engine interface {
	EvalContext(ctx context.Context, code string) (any, error)
	SetMemoryTarget(mygo.MemoryTarget)
	Suspend(done func(error))
	Resume()
}

type page struct {
	engine
	native  ui.NativeWebView
	paint   func(string)
	destroy func()
	ready   chan struct{}
	arrived sync.Once
}

func (p *page) markReady() { p.arrived.Do(func() { close(p.ready) }) }

func (p *page) call(ctx context.Context, out any, method string, args ...any) error {
	select {
	case <-p.ready:
	case <-ctx.Done():
		return fmt.Errorf("the board page did not start: %w", ctx.Err())
	}
	params := make([]string, len(args))
	for i, arg := range args {
		raw, err := json.Marshal(arg)
		if err != nil {
			return err
		}
		params[i] = string(raw)
	}
	value, err := p.EvalContext(ctx, "window.piggyBoard."+method+"("+strings.Join(params, ",")+")")
	if err != nil {
		return errors.New(strings.TrimPrefix(err.Error(), "mygo: javascript error: "))
	}
	if out == nil {
		return nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func (s *State) newWebPage() (*page, error) {
	s.mu.Lock()
	win, background := s.win, s.pageBackground
	s.mu.Unlock()
	if win == nil {
		return nil, errNoWindow
	}
	lang, scheme := "en", s.theme()
	if strings.HasPrefix(i18n.Locale(), "zh") {
		lang = "zh-CN"
	}
	if background == "" {
		background = theme.DiagramBackground(theme.SchemeFor(scheme == "dark", ""))
	}
	view, err := win.NewWebView(mygo.WebViewOptions{
		URL:             origin + "/?" + url.Values{"lang": {lang}, "theme": {scheme}}.Encode(),
		BackgroundColor: background,
	})
	if err != nil {
		return nil, err
	}
	p := &page{engine: view.Page(), native: view, destroy: view.Destroy, paint: func(color string) { _ = view.SetBackgroundColor(color) }, ready: make(chan struct{})}
	view.Page().OnWillNavigate(func(e *mygo.NavigateEvent) { e.PreventDefault() })
	view.Page().OnRenderProcessGone(func(string) { go s.recreate(p) })
	return p, nil
}

func (s *State) currentPage() (*page, error) {
	s.createMu.Lock()
	defer s.createMu.Unlock()
	s.mu.Lock()
	p := s.page
	s.mu.Unlock()
	if p != nil {
		return p, nil
	}
	p, err := s.newPage()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.page = p
	s.mu.Unlock()
	s.runUI(func() { s.shown.Set(p) })
	return p, nil
}

func (s *State) with(ctx context.Context, work func(*page) error) error {
	s.mu.Lock()
	s.users++
	s.mu.Unlock()
	defer s.release()
	p, err := s.currentPage()
	if err != nil {
		return err
	}
	p.Resume()
	p.SetMemoryTarget(mygo.MemoryNormal)
	select {
	case <-p.ready:
	case <-ctx.Done():
		return fmt.Errorf("the board page did not start: %w", ctx.Err())
	}
	return work(p)
}

func (s *State) release() {
	s.mu.Lock()
	s.users--
	p, idle := s.page, s.users == 0
	s.mu.Unlock()
	if idle && p != nil {
		go s.sleep(p)
	}
}

func (s *State) idle(p *page) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.page == p && s.users == 0
}

func (s *State) sleep(p *page) {
	ctx, cancel := context.WithTimeout(context.Background(), flushLimit)
	defer cancel()
	_ = p.call(ctx, nil, "flush")
	for range sleepTries {
		if !s.idle(p) {
			return
		}
		p.SetMemoryTarget(mygo.MemoryLow)
		done := make(chan error, 1)
		p.Suspend(func(err error) { done <- err })
		err := <-done
		if !s.idle(p) {
			p.Resume()
			p.SetMemoryTarget(mygo.MemoryNormal)
			return
		}
		if err == nil || errors.Is(err, errors.ErrUnsupported) {
			return
		}
		time.Sleep(sleepRetry)
	}
}

func (s *State) flush(sessionID string) error {
	s.mu.Lock()
	p, live := s.page, s.loaded == sessionID && s.users > 0
	s.mu.Unlock()
	if p == nil || !live {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), flushLimit)
	defer cancel()
	return p.call(ctx, nil, "flush")
}

func (s *State) recreate(old *page) {
	s.mu.Lock()
	if old == nil || s.page != old {
		s.mu.Unlock()
		return
	}
	s.page, s.loaded = nil, ""
	s.mu.Unlock()
	s.runUI(func() {
		s.shown.Set(nil)
		if s.Editing.Peek() {
			s.present()
		}
	})
	if old.destroy != nil {
		old.destroy()
	}
}

func (s *State) SyncLocale() {
	s.mu.Lock()
	p := s.page
	s.mu.Unlock()
	if p == nil {
		return
	}
	go func() {
		_ = s.background(func(ctx context.Context) error {
			return s.with(ctx, func(p *page) error { return p.call(ctx, nil, "flush") })
		})
		s.recreate(p)
	}()
}

func (s *State) FlushSync() {
	s.mu.Lock()
	sessionID := s.loaded
	s.mu.Unlock()
	if sessionID != "" {
		_ = s.flush(sessionID)
	}
}
