package browserpanel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	DefaultWidth float32 = 480
	MinWidth     float32 = 320
	MaxWidth     float32 = 960
	BlankURL             = "about:blank"
)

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
	loads        []chan error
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
	OnCiteElement  func(sessionID, tabID, url, selector, summary string)
}

type State struct {
	Open          *ui.Signal[bool]
	Width         *ui.Signal[float32]
	ActiveSession *ui.Signal[string]
	ActiveTabID   *ui.Signal[string]
	AddressDraft  *ui.Signal[string]
	Picking       *ui.Signal[bool]
	Rev           *ui.Signal[uint64]
	Actions       Actions

	mu          sync.Mutex
	win         *mygo.Window
	tabs        map[string][]*Tab
	activeBySes map[string]string
	seq         atomic.Int64
	saveTimer   *time.Timer
}

type persistedBrowser struct {
	Width float32 `json:"width,omitempty"`
}

func NewState() *State {
	st := &State{
		Open:          ui.NewSignal(false),
		Width:         ui.NewSignal(DefaultWidth),
		ActiveSession: ui.NewSignal(""),
		ActiveTabID:   ui.NewSignal(""),
		AddressDraft:  ui.NewSignal(""),
		Picking:       ui.NewSignal(false),
		Rev:           ui.NewSignal(uint64(0)),
		tabs:          make(map[string][]*Tab),
		activeBySes:   make(map[string]string),
	}
	st.LoadPersisted()
	return st
}

func (s *State) SetWindow(win *mygo.Window) {
	s.mu.Lock()
	s.win = win
	s.mu.Unlock()
}

func (s *State) LoadPersisted() {
	p := theme.StateFilePath("native-browser.json")
	if p == "" {
		return
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var st persistedBrowser
	if json.Unmarshal(raw, &st) != nil {
		return
	}
	if st.Width >= MinWidth && st.Width <= MaxWidth {
		s.Width.Set(st.Width)
	}
}

func (s *State) SavePersisted() {
	p := theme.StateFilePath("native-browser.json")
	if p == "" {
		return
	}
	raw, err := json.Marshal(persistedBrowser{Width: s.Width.Peek()})
	if err != nil {
		return
	}
	s.mu.Lock()
	if s.saveTimer != nil {
		s.saveTimer.Stop()
	}
	s.saveTimer = time.AfterFunc(250*time.Millisecond, func() {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, raw, 0o644)
	})
	s.mu.Unlock()
}

func (s *State) ResizeBy(dx float32) {
	next := s.Width.Peek() - dx
	if next < MinWidth {
		next = MinWidth
	}
	if next > MaxWidth {
		next = MaxWidth
	}
	s.Width.Set(next)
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
	s := strings.TrimPrefix(raw, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimSuffix(s, "/")
	if len(s) > 28 {
		return s[:27] + "…"
	}
	return s
}

func (s *State) SyncSession(sessionID string) {
	s.mu.Lock()
	active := s.activeBySes[sessionID]
	var addr string
	if active == "" && len(s.tabs[sessionID]) > 0 {
		active = s.tabs[sessionID][0].ID
		s.activeBySes[sessionID] = active
	}
	for _, t := range s.tabs[sessionID] {
		if t.ID == active {
			addr = displayAddress(t.URL)
			break
		}
	}
	s.mu.Unlock()
	s.ActiveSession.Set(sessionID)
	s.ActiveTabID.Set(active)
	s.AddressDraft.Set(addr)
	s.Picking.Set(false)
	s.Rev.Update(func(v uint64) uint64 { return v + 1 })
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
