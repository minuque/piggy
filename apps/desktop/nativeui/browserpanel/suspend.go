package browserpanel

import (
	"errors"
	"slices"
	"time"

	"github.com/egoist/mygo"
)

const maxLiveViews = 4

var errSuspended = errors.New("tab suspended")
var errNoWindow = errors.New("browser window is not attached")

func (s *State) createView(tab *Tab) (<-chan error, error) {
	s.mu.Lock()
	win := s.win
	s.mu.Unlock()
	if win == nil {
		return nil, errNoWindow
	}
	v, err := win.NewWebView(mygo.WebViewOptions{
		Page: mygo.PageOptions{
			PreloadScript: preloadErrorScript,
			DevTools:      mygo.DevToolsEnabled,
			UserAgent:     browserUA(),
		},
	})
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	if tab.View != nil {
		s.mu.Unlock()
		v.Destroy()
		return nil, nil
	}
	tab.View = v
	tab.painted = false
	target := tab.URL
	var ch <-chan error
	if target != BlankURL {
		tab.Loading = true
		ch = tab.nextLoadLocked()
	}
	s.mu.Unlock()
	s.attachPageEvents(tab)
	if target != BlankURL {
		_ = v.Page().LoadURL(target)
	}
	return ch, nil
}

func (s *State) touch(tab *Tab) {
	tab.lastUsed.Store(s.useSeq.Add(1))
}

func (s *State) ensureView(tab *Tab) (<-chan error, error) {
	s.touch(tab)
	s.mu.Lock()
	live := tab.View != nil
	s.mu.Unlock()
	if live {
		return nil, nil
	}
	ch, err := s.createView(tab)
	if err != nil {
		return nil, err
	}
	s.runUI(s.trim)
	s.bump()
	return ch, nil
}

func (s *State) resume(tab *Tab, timeout time.Duration) error {
	ch, err := s.ensureView(tab)
	if err != nil {
		return err
	}
	if ch != nil {
		_ = settleLoad(tab.View.Page(), ch, timeout)
	}
	return nil
}

func (s *State) trim() {
	active := s.ActiveSession.Peek()
	s.mu.Lock()
	var live, spare []*Tab
	for sid, list := range s.tabs {
		keep := sid == active || (s.Actions.IsBusy != nil && s.Actions.IsBusy(sid))
		for _, t := range list {
			if t.View == nil {
				continue
			}
			live = append(live, t)
			if !keep && !t.Staged {
				spare = append(spare, t)
			}
		}
	}
	slices.SortFunc(spare, func(a, b *Tab) int { return int(a.lastUsed.Load() - b.lastUsed.Load()) })
	var gone []*mygo.WebView
	for over := len(live) - maxLiveViews; over > 0 && len(spare) > 0; over-- {
		t := spare[0]
		spare = spare[1:]
		gone = append(gone, t.View)
		t.View = nil
		t.Loading = false
		t.CanGoBack = false
		t.CanGoForward = false
		t.finishLoadsLocked(errSuspended)
	}
	s.mu.Unlock()
	for _, v := range gone {
		v.Destroy()
	}
	if len(gone) > 0 {
		s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	}
}
