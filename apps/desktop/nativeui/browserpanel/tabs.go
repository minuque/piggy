package browserpanel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

func (s *State) OpenTab(sessionID, rawURL string, byAgent, reveal bool) (*Tab, <-chan error, error) {
	id := fmt.Sprintf("tab-%d", s.seq.Add(1))
	target := normalizeURL(rawURL)
	tab := &Tab{
		ID:           id,
		SessionID:    sessionID,
		URL:          target,
		Title:        tabFallbackTitle(target),
		ByAgent:      byAgent,
		HumanControl: !byAgent,
		Epoch:        1,
	}

	loadCh, err := s.createView(tab)
	if err != nil && !errors.Is(err, errNoWindow) {
		return nil, nil, err
	}
	s.touch(tab)

	s.mu.Lock()
	s.tabs[sessionID] = append(s.tabs[sessionID], tab)
	s.activeBySes[sessionID] = id
	s.mu.Unlock()

	s.runUI(func() {
		if s.ActiveSession.Peek() == sessionID || s.ActiveSession.Peek() == "" {
			s.ActiveSession.Set(sessionID)
			s.ActiveTabID.Set(id)
			s.AddressDraft.Set(displayAddress(target))
			if reveal {
				s.Open.Set(true)
			}
		}
		s.Rev.Update(func(v uint64) uint64 { return v + 1 })
		s.trim()
	})
	return tab, loadCh, nil
}

func (s *State) attachPageEvents(tab *Tab) {
	view := tab.View
	page := view.Page()
	page.OnDidNavigate(func(u string) {
		s.mu.Lock()
		tab.URL = u
		tab.ErrText = ""
		tab.ErrorCount = 0
		tab.CanGoBack = page.CanGoBack()
		tab.CanGoForward = page.CanGoForward()
		tab.Loading = page.IsLoading()
		if tab.Title == "" || tab.Title == "New Tab" {
			tab.Title = tabFallbackTitle(u)
		}
		needFallback := !tab.painted && displayAddress(u) != ""
		active := s.activeBySes[tab.SessionID] == tab.ID && s.ActiveSession.Peek() == tab.SessionID
		s.mu.Unlock()
		if needFallback {
			time.AfterFunc(time.Second, func() {
				s.mu.Lock()
				if tab.View != view || tab.painted || displayAddress(tab.URL) == "" {
					s.mu.Unlock()
					return
				}
				tab.painted = true
				s.mu.Unlock()
				s.bump()
			})
		}
		s.runUI(func() {
			if active {
				s.AddressDraft.Set(displayAddress(u))
			}
			s.Rev.Update(func(v uint64) uint64 { return v + 1 })
		})
	})
	page.OnPageTitleUpdated(func(ev *mygo.TitleEvent) {
		s.mu.Lock()
		if ev != nil && strings.TrimSpace(ev.Title) != "" {
			tab.Title = strings.TrimSpace(ev.Title)
		}
		if u := page.URL(); u != "" {
			tab.URL = u
		}
		tab.CanGoBack = page.CanGoBack()
		tab.CanGoForward = page.CanGoForward()
		s.mu.Unlock()
		s.bump()
	})
	page.OnDOMReady(func() {
		s.mu.Lock()
		first := !tab.painted && displayAddress(page.URL()) != ""
		tab.painted = tab.painted || first
		s.mu.Unlock()
		if first {
			s.bump()
		}
	})
	page.OnDidFinishLoad(func() {
		s.mu.Lock()
		tab.Loading = false
		if u := page.URL(); u != "" {
			tab.URL = u
			tab.painted = tab.painted || displayAddress(u) != ""
		}
		tab.CanGoBack = page.CanGoBack()
		tab.CanGoForward = page.CanGoForward()
		tab.finishLoadsLocked(nil)
		s.mu.Unlock()
		s.bump()
	})
	page.OnDidFailLoad(func(err *mygo.LoadError) {
		s.mu.Lock()
		tab.Loading = false
		tab.CanGoBack = page.CanGoBack()
		tab.CanGoForward = page.CanGoForward()
		if err != nil && err.Code != -999 && err.Description != "" {
			tab.ErrText = err.Description
			tab.painted = true
			tab.finishLoadsLocked(errors.New(err.Description))
		}
		s.mu.Unlock()
		s.bump()
	})
	page.OnRenderProcessGone(func(string) {
		page.Reload()
	})
}

func (s *State) NavigateTab(tab *Tab, rawURL string) <-chan error {
	if tab == nil {
		return nil
	}
	target := normalizeURL(rawURL)
	s.mu.Lock()
	tab.URL = target
	tab.ErrText = ""
	tab.ErrorCount = 0
	tab.Epoch++
	var ch <-chan error
	view := tab.View
	if view != nil {
		tab.Loading = true
		ch = tab.nextLoadLocked()
	}
	active := s.activeBySes[tab.SessionID] == tab.ID && s.ActiveSession.Peek() == tab.SessionID
	s.mu.Unlock()
	if view != nil {
		s.touch(tab)
		_ = view.Page().LoadURL(target)
	} else {
		ch, _ = s.ensureView(tab)
	}
	s.runUI(func() {
		if active {
			s.AddressDraft.Set(displayAddress(target))
		}
		s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	})
	return ch
}

func (s *State) TakeControl(sessionID, tabID string) bool {
	return s.setHumanControl(sessionID, tabID, true)
}

func (s *State) ReleaseControl(sessionID, tabID string) bool {
	return s.setHumanControl(sessionID, tabID, false)
}

func (s *State) setHumanControl(sessionID, tabID string, human bool) bool {
	s.mu.Lock()
	var target *Tab
	for _, t := range s.tabs[sessionID] {
		if t.ID == tabID {
			target = t
			break
		}
	}
	if target == nil || target.HumanControl == human {
		s.mu.Unlock()
		return false
	}
	target.HumanControl = human
	target.Epoch++
	ev := gateway.HostEvent{
		Type:         "browser_control_changed",
		SessionID:    target.SessionID,
		TabID:        target.ID,
		HumanControl: human,
		Epoch:        target.Epoch,
	}
	s.mu.Unlock()
	s.bump()
	if s.Actions.OnHostEvent != nil {
		s.Actions.OnHostEvent(ev)
	}
	return true
}

func (s *State) SelectTab(sessionID, id string) {
	s.mu.Lock()
	var chosen *Tab
	for _, t := range s.tabs[sessionID] {
		if t.ID == id {
			chosen = t
			break
		}
	}
	if chosen != nil {
		s.activeBySes[sessionID] = id
	}
	s.mu.Unlock()
	if chosen == nil {
		return
	}
	s.ActiveTabID.Set(id)
	s.AddressDraft.Set(displayAddress(chosen.URL))
	s.Picking.Set(false)
	s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	_, _ = s.ensureView(chosen)
}

func (s *State) MoveTab(sessionID string, from, to int) {
	s.mu.Lock()
	s.tabs[sessionID] = ui.MoveItems(s.tabs[sessionID], []int{from}, to)
	s.mu.Unlock()
	s.Rev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) CloseTab(sessionID, id string) bool {
	s.mu.Lock()
	list := s.tabs[sessionID]
	idx := -1
	for i, t := range list {
		if t.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		s.mu.Unlock()
		return false
	}
	target := list[idx]
	next := slices.Delete(list, idx, idx+1)
	if len(next) == 0 {
		delete(s.tabs, sessionID)
		delete(s.activeBySes, sessionID)
	} else {
		s.tabs[sessionID] = next
		if s.activeBySes[sessionID] == id {
			pick := min(idx, len(next)-1)
			s.activeBySes[sessionID] = next[pick].ID
		}
	}
	nextActive := s.activeBySes[sessionID]
	var nextAddr string
	var nextTab *Tab
	for _, t := range s.tabs[sessionID] {
		if t.ID == nextActive {
			nextAddr = displayAddress(t.URL)
			nextTab = t
			break
		}
	}
	target.finishLoadsLocked(errors.New("tab closed"))
	s.mu.Unlock()

	if target.View != nil {
		target.View.Destroy()
	}
	s.runUI(func() {
		if s.ActiveSession.Peek() == sessionID {
			s.ActiveTabID.Set(nextActive)
			s.AddressDraft.Set(nextAddr)
			s.Picking.Set(false)
			if nextActive == "" {
				s.Open.Set(false)
			}
			if nextTab != nil {
				_, _ = s.ensureView(nextTab)
			}
		}
		s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	})
	return true
}

func (s *State) CloseAll() {
	s.mu.Lock()
	var all []*Tab
	for sid, list := range s.tabs {
		all = append(all, list...)
		delete(s.tabs, sid)
	}
	clear(s.activeBySes)
	s.mu.Unlock()
	for _, t := range all {
		t.finishLoadsLocked(errors.New("browser closed"))
		if t.View != nil {
			t.View.Destroy()
		}
	}
}

func (s *State) StartPick(dest kit.CiteDest) {
	tab := s.ActiveTab()
	if tab == nil || tab.View == nil {
		return
	}
	if s.Picking.Peek() {
		s.Picking.Set(false)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_, _ = tab.View.Page().EvalContext(ctx, "window.__piggyCancelPick && window.__piggyCancelPick()")
		}()
		return
	}
	s.Picking.Set(true)
	page := tab.View.Page()
	sid := tab.SessionID
	tid := tab.ID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		v, err := page.EvalContext(ctx, elementPickerScript)
		s.runUI(func() {
			s.Picking.Set(false)
		})
		if err != nil || v == nil {
			return
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return
		}
		var picked struct {
			Selector string `json:"selector"`
			Summary  string `json:"summary"`
			URL      string `json:"url"`
		}
		if json.Unmarshal(raw, &picked) != nil || strings.TrimSpace(picked.Selector) == "" {
			return
		}
		if s.Actions.OnCiteElement != nil {
			s.runUI(func() {
				s.Actions.OnCiteElement(sid, tid, picked.URL, picked.Selector, picked.Summary, dest)
			})
		}
	}()
}
