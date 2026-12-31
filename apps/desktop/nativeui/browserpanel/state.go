package browserpanel

import (
	"net/url"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

const BlankURL = "about:blank"

type Tab struct {
	ID           string
	SessionID    string
	View         *mygo.WebView
	URL          string
	Title        string
	Loading      bool
	CanGoBack    bool
	CanGoForward bool
	ErrText      string
	ByAgent      bool
	HumanControl bool
	Epoch        int64
	ErrorCount   int
	Staged       bool
	painted      bool
	loads        []chan error
	lastUsed     atomic.Int64
}

func (t *Tab) summaryLocked() gateway.BrowserTabSummary {
	return gateway.BrowserTabSummary{
		ID:           t.ID,
		SessionID:    t.SessionID,
		URL:          t.URL,
		Title:        t.Title,
		Loading:      t.Loading,
		CanGoBack:    t.CanGoBack,
		CanGoForward: t.CanGoForward,
		ByAgent:      t.ByAgent,
		HumanControl: t.HumanControl,
		Epoch:        t.Epoch,
		ErrorCount:   t.ErrorCount,
	}
}

func (t *Tab) nextLoadLocked() <-chan error {
	ch := make(chan error, 1)
	t.loads = append(t.loads, ch)
	return ch
}

func (t *Tab) finishLoadsLocked(err error) {
	for _, ch := range t.loads {
		ch <- err
	}
	t.loads = nil
}

type Actions struct {
	RunUI          func(func())
	OnHostEvent    func(gateway.HostEvent)
	OnOpenExternal func(url string)
	OnCiteElement  func(sessionID, tabID, url, selector, summary string, dest kit.CiteDest)
	Side           kit.SideCite
	Drags          *kit.CiteDrags
	OnCitePage     func(sessionID, tabID, url, title string)
	IsBusy         func(sessionID string) bool
	CanAttach      func() bool
	OnAnnotate     func(title string, picture ui.ImageSource)
	Notify         func(kind, text string)
}

type State struct {
	Open          *ui.Signal[bool]
	ActiveSession *ui.Signal[string]
	ActiveTabID   *ui.Signal[string]
	AddressDraft  *ui.Signal[string]
	Picking       *ui.Signal[bool]
	Rev           *ui.Signal[uint64]
	Actions       Actions

	capturing   *ui.Signal[bool]
	mu          sync.Mutex
	win         *mygo.Window
	tabs        map[string][]*Tab
	activeBySes map[string]string
	seq         atomic.Int64
	useSeq      atomic.Int64
}

func NewState() *State {
	return &State{
		Open:          ui.NewSignal(false),
		ActiveSession: ui.NewSignal(""),
		ActiveTabID:   ui.NewSignal(""),
		AddressDraft:  ui.NewSignal(""),
		Picking:       ui.NewSignal(false),
		Rev:           ui.NewSignal(uint64(0)),
		capturing:     ui.NewSignal(false),
		tabs:          make(map[string][]*Tab),
		activeBySes:   make(map[string]string),
	}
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

func (s *State) bump() {
	s.runUI(func() {
		s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	})
}

func normalizeURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" || u == BlankURL {
		return BlankURL
	}
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "about:") {
		return u
	}
	if len(u) >= 7 && strings.EqualFold(u[:7], "file://") {
		if parsed, err := url.Parse(u); err == nil && (parsed.Host == "" || strings.EqualFold(parsed.Host, "localhost")) && parsed.Path != "" && !strings.HasPrefix(parsed.Path, "//") {
			return (&url.URL{Scheme: "file", Path: parsed.Path, RawQuery: parsed.RawQuery, Fragment: parsed.Fragment}).String()
		}
		return BlankURL
	}
	if strings.HasPrefix(u, "localhost") || strings.HasPrefix(u, "127.0.0.1") || strings.HasPrefix(u, "[::1]") || strings.HasPrefix(u, ":") {
		if strings.HasPrefix(u, ":") {
			return "http://localhost" + u
		}
		return "http://" + u
	}
	return "https://" + u
}

func urlFromPort(port int) string {
	if port <= 0 || port > 65535 {
		return BlankURL
	}
	return "http://127.0.0.1:" + strconv.Itoa(port)
}

func browserUA() string {
	if runtime.GOOS == "darwin" {
		return "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15"
	}
	return ""
}

func displayAddress(raw string) string {
	if raw == "" || raw == BlankURL {
		return ""
	}
	return raw
}

func tabFallbackTitle(raw string) string {
	if raw == "" || raw == BlankURL {
		return "New Tab"
	}
	if len(raw) >= 7 && strings.EqualFold(raw[:7], "file://") {
		if parsed, err := url.Parse(raw); err == nil {
			if base := path.Base(parsed.Path); base != "" && base != "/" && base != "." {
				return base
			}
		}
	}
	s := strings.TrimPrefix(raw, "https://")
	s = strings.TrimPrefix(s, "http://")
	return strings.TrimSuffix(s, "/")
}

func (s *State) SyncSession(sessionID string) {
	s.mu.Lock()
	active := s.activeBySes[sessionID]
	var addr string
	if active == "" && len(s.tabs[sessionID]) > 0 {
		active = s.tabs[sessionID][0].ID
		s.activeBySes[sessionID] = active
	}
	var chosen *Tab
	for _, t := range s.tabs[sessionID] {
		if t.ID == active {
			addr = displayAddress(t.URL)
			chosen = t
			break
		}
	}
	s.mu.Unlock()
	s.ActiveSession.Set(sessionID)
	s.ActiveTabID.Set(active)
	s.AddressDraft.Set(addr)
	s.Picking.Set(false)
	s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	if chosen != nil {
		_, _ = s.ensureView(chosen)
	}
	s.trim()
}

func (s *State) Toggle(sessionID string) {
	if s.Open.Peek() {
		s.Open.Set(false)
		return
	}
	s.EnsureOpen(sessionID)
}

func (s *State) EnsureOpen(sessionID string) {
	s.SyncSession(sessionID)
	s.mu.Lock()
	has := len(s.tabs[sessionID]) > 0
	s.mu.Unlock()
	s.Open.Set(true)
	if !has {
		_, _, _ = s.OpenTab(sessionID, BlankURL, false, true)
	}
}

func (s *State) OpenURL(sessionID, rawURL string) {
	target := normalizeURL(rawURL)
	s.SyncSession(sessionID)
	s.mu.Lock()
	var existing *Tab
	for _, t := range s.tabs[sessionID] {
		if t.URL == target {
			existing = t
			break
		}
	}
	s.mu.Unlock()
	if existing != nil {
		s.SelectTab(sessionID, existing.ID)
		s.Open.Set(true)
		return
	}
	_, _, _ = s.OpenTab(sessionID, target, false, true)
}

func (s *State) ActiveTabs() []*Tab {
	sid := s.ActiveSession.Get()
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.tabs[sid])
}

func (s *State) ActiveTab() *Tab {
	sid := s.ActiveSession.Get()
	id := s.ActiveTabID.Get()
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tabs[sid] {
		if t.ID == id {
			return t
		}
	}
	if len(s.tabs[sid]) > 0 {
		return s.tabs[sid][0]
	}
	return nil
}

func (s *State) covered(tab *Tab) bool {
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	return !tab.painted || displayAddress(tab.URL) == ""
}

type TabRef struct {
	ID    string
	Title string
}

func (s *State) TabsOf(sessionID string) []TabRef {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]TabRef, 0, len(s.tabs[sessionID]))
	for _, t := range s.tabs[sessionID] {
		if t.Staged {
			continue
		}
		title := t.Title
		if title == "" {
			title = displayAddress(t.URL)
		}
		out = append(out, TabRef{ID: t.ID, Title: title})
	}
	return out
}

func (s *State) TabCount(sessionID string) int {
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.tabs[sessionID])
}

func (s *State) StagedTabs() []*Tab {
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*Tab
	for _, list := range s.tabs {
		for _, t := range list {
			if t.Staged && t.View != nil {
				out = append(out, t)
			}
		}
	}
	return out
}
