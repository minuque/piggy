package terminalpanel

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	DefaultHeight float32 = 260
	MinHeight     float32 = 140
	MaxHeight     float32 = 560
	portScanTick          = 2 * time.Second
)

type Pane struct {
	ID         string
	SessionID  string
	Title      string
	Cwd        string
	Command    string
	ByAgent    bool
	Term       *terminal.Terminal
	WantFocus  bool
	Status     string
	ExitCode   *int
	Ports      []int
	LastCopied string
	stopScan   chan struct{}
}

func (p *Pane) summaryLocked() gateway.TerminalSummary {
	var code *int
	if p.ExitCode != nil {
		v := *p.ExitCode
		code = &v
	}
	return gateway.TerminalSummary{
		ID:        p.ID,
		SessionID: p.SessionID,
		Title:     p.Title,
		Cwd:       p.Cwd,
		Status:    p.Status,
		ExitCode:  code,
		Command:   p.Command,
		ByAgent:   p.ByAgent,
		Ports:     slices.Clone(p.Ports),
	}
}

type Actions struct {
	RunUI          func(func())
	OnHostEvent    func(gateway.HostEvent)
	OnOpenFile     func(path string)
	OnOpenURL      func(url string)
	OnCiteTerminal func(sessionID, termID, title, text string)
}

type State struct {
	Open          *ui.Signal[bool]
	Height        *ui.Signal[float32]
	ActiveSession *ui.Signal[string]
	ActivePaneID  *ui.Signal[string]
	Rev           *ui.Signal[uint64]
	Actions       Actions

	mu          sync.Mutex
	panes       map[string][]*Pane
	activeBySes map[string]string
	defaultCwd  string
	seq         atomic.Int64
	saveTimer   *time.Timer
}

type persistedTerminal struct {
	Height float32 `json:"height,omitempty"`
}

func NewState() *State {
	st := &State{
		Open:          ui.NewSignal(false),
		Height:        ui.NewSignal(DefaultHeight),
		ActiveSession: ui.NewSignal(""),
		ActivePaneID:  ui.NewSignal(""),
		Rev:           ui.NewSignal(uint64(0)),
		panes:         make(map[string][]*Pane),
		activeBySes:   make(map[string]string),
	}
	st.LoadPersisted()
	return st
}

func (s *State) LoadPersisted() {
	p := theme.StateFilePath("native-terminal.json")
	if p == "" {
		return
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var st persistedTerminal
	if json.Unmarshal(raw, &st) != nil {
		return
	}
	if st.Height >= MinHeight && st.Height <= MaxHeight {
		s.Height.Set(st.Height)
	}
}

func (s *State) SavePersisted() {
	p := theme.StateFilePath("native-terminal.json")
	if p == "" {
		return
	}
	raw, err := json.Marshal(persistedTerminal{Height: s.Height.Peek()})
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

func (s *State) ResizeBy(dy float32) {
	next := s.Height.Peek() - dy
	if next < MinHeight {
		next = MinHeight
	}
	if next > MaxHeight {
		next = MaxHeight
	}
	s.Height.Set(next)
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

func (s *State) SyncSession(sessionID, cwd string) {
	s.mu.Lock()
	s.defaultCwd = cwd
	active := s.activeBySes[sessionID]
	if active == "" && len(s.panes[sessionID]) > 0 {
		active = s.panes[sessionID][0].ID
		s.activeBySes[sessionID] = active
	}
	s.mu.Unlock()
	s.ActiveSession.Set(sessionID)
	s.ActivePaneID.Set(active)
	s.Rev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) Toggle(sessionID, cwd string) {
	if s.Open.Peek() {
		s.Open.Set(false)
		return
	}
	s.EnsureOpen(sessionID, cwd)
}

func (s *State) EnsureOpen(sessionID, cwd string) {
	s.SyncSession(sessionID, cwd)
	s.mu.Lock()
	has := len(s.panes[sessionID]) > 0
	s.mu.Unlock()
	s.Open.Set(true)
	if !has {
		_, _ = s.OpenTab(sessionID, cwd, "", "", false, true)
	}
}

func shellCommandArgs(command string) []string {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return nil
	}
	if runtime.GOOS == "windows" {
		return []string{"powershell.exe", "-NoLogo", "-NoProfile", "-Command", cmd}
	}
	shell := os.Getenv("SHELL")
	if strings.TrimSpace(shell) == "" {
		shell = "/bin/sh"
	}
	return []string{shell, "-lc", cmd}
}

func defaultTabTitle(command string, n int64) string {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return fmt.Sprintf("shell %d", n)
	}
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return fmt.Sprintf("shell %d", n)
	}
	title := strings.Join(fields[:min(2, len(fields))], " ")
	if len(title) > 24 {
		return title[:23] + "…"
	}
	return title
}

func (s *State) OpenTab(sessionID, cwd, title, command string, byAgent, reveal bool) (*Pane, error) {
	idNum := s.seq.Add(1)
	id := fmt.Sprintf("term-%d", idNum)
	s.mu.Lock()
	if strings.TrimSpace(cwd) == "" {
		cwd = s.defaultCwd
	}
	s.mu.Unlock()
	if strings.TrimSpace(title) == "" {
		title = defaultTabTitle(command, idNum)
	}
	light, dark := buildThemes()
	pane := &Pane{
		ID:        id,
		SessionID: sessionID,
		Title:     title,
		Cwd:       cwd,
		Command:   strings.TrimSpace(command),
		ByAgent:   byAgent,
		WantFocus: reveal,
		Status:    "running",
		stopScan:  make(chan struct{}),
	}
	opts := terminal.Options{
		Command:          shellCommandArgs(command),
		Dir:              cwd,
		ShellIntegration: command == "",
		Theme:            light,
		DarkTheme:        dark,
		Padding:          terminal.Padding{X: 10, Y: 6},
		PaddingColor:     terminal.PaddingBackground,
		OnTitle: func(next string) {
			trimmed := strings.TrimSpace(next)
			if trimmed == "" || pane.ByAgent {
				return
			}
			s.mu.Lock()
			if pane.Title == trimmed {
				s.mu.Unlock()
				return
			}
			pane.Title = trimmed
			s.mu.Unlock()
			s.bump()
		},
		OnCopy: func(copied string, _ terminal.CopySource) {
			if strings.TrimSpace(copied) == "" {
				return
			}
			s.mu.Lock()
			pane.LastCopied = copied
			s.mu.Unlock()
		},
		OpenLink: func(link string) bool {
			return s.handleLink(pane, link)
		},
		OnExit: func(code int) {
			s.handlePaneExit(pane, code)
		},
	}
	term, err := terminal.New(opts)
	if err != nil {
		return nil, err
	}
	pane.Term = term

	s.mu.Lock()
	s.panes[sessionID] = append(s.panes[sessionID], pane)
	s.activeBySes[sessionID] = id
	s.mu.Unlock()

	go s.watchPorts(pane)

	s.runUI(func() {
		if reveal {
			s.Open.Set(true)
		}
		if s.ActiveSession.Peek() == sessionID || s.ActiveSession.Peek() == "" {
			s.ActiveSession.Set(sessionID)
			s.ActivePaneID.Set(id)
		}
		s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	})
	return pane, nil
}

func (s *State) handleLink(pane *Pane, link string) bool {
	if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
		if s.Actions.OnOpenURL != nil {
			s.Actions.OnOpenURL(link)
			return true
		}
		return false
	}
	if s.Actions.OnOpenFile == nil {
		return false
	}
	p := link
	if !filepath.IsAbs(p) && pane.Cwd != "" {
		p = filepath.Join(pane.Cwd, p)
	}
	s.Actions.OnOpenFile(p)
	return true
}

func (s *State) handlePaneExit(pane *Pane, code int) {
	tail := ""
	if pane.Term != nil {
		tail = tailLines(pane.Term.Text(), 40)
	}
	s.mu.Lock()
	c := code
	pane.Status = "exited"
	pane.ExitCode = &c
	pane.Ports = nil
	select {
	case <-pane.stopScan:
	default:
		close(pane.stopScan)
	}
	ev := gateway.HostEvent{
		Type:       "terminal_exited",
		SessionID:  pane.SessionID,
		TerminalID: pane.ID,
		Title:      pane.Title,
		ExitCode:   &c,
		ByAgent:    pane.ByAgent,
		Tail:       tail,
	}
	s.mu.Unlock()
	s.bump()
	if s.Actions.OnHostEvent != nil {
		s.Actions.OnHostEvent(ev)
	}
}

func (s *State) watchPorts(pane *Pane) {
	ticker := time.NewTicker(portScanTick)
	defer ticker.Stop()
	for {
		select {
		case <-pane.stopScan:
			return
		case <-ticker.C:
			if pane.Term == nil {
				return
			}
			candidates := extractCandidatePorts(pane.Term.Text())
			live := probeListeningPorts(candidates)
			s.mu.Lock()
			if pane.Status != "running" {
				s.mu.Unlock()
				return
			}
			changed := !slices.Equal(pane.Ports, live)
			if changed {
				pane.Ports = live
			}
			ev := gateway.HostEvent{
				Type:       "terminal_ports",
				SessionID:  pane.SessionID,
				TerminalID: pane.ID,
				Ports:      slices.Clone(live),
			}
			s.mu.Unlock()
			if changed {
				s.bump()
				if s.Actions.OnHostEvent != nil {
					s.Actions.OnHostEvent(ev)
				}
			}
		}
	}
}

func (s *State) SelectTab(sessionID, id string) {
	s.mu.Lock()
	var chosen *Pane
	for _, p := range s.panes[sessionID] {
		if p.ID == id {
			chosen = p
			break
		}
	}
	if chosen != nil {
		s.activeBySes[sessionID] = id
		chosen.WantFocus = true
	}
	s.mu.Unlock()
	if chosen == nil {
		return
	}
	s.ActivePaneID.Set(id)
	s.Rev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) CloseTab(sessionID, id string) bool {
	s.mu.Lock()
	list := s.panes[sessionID]
	idx := -1
	for i, p := range list {
		if p.ID == id {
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
		delete(s.panes, sessionID)
		delete(s.activeBySes, sessionID)
	} else {
		s.panes[sessionID] = next
		if s.activeBySes[sessionID] == id {
			pick := min(idx, len(next)-1)
			s.activeBySes[sessionID] = next[pick].ID
		}
	}
	nextActive := s.activeBySes[sessionID]
	select {
	case <-target.stopScan:
	default:
		close(target.stopScan)
	}
	s.mu.Unlock()

	if target.Term != nil {
		_ = target.Term.Close()
	}
	s.runUI(func() {
		if s.ActiveSession.Peek() == sessionID {
			s.ActivePaneID.Set(nextActive)
			if nextActive == "" {
				s.Open.Set(false)
			}
		}
		s.Rev.Update(func(v uint64) uint64 { return v + 1 })
	})
	return true
}

func (s *State) CloseAll() {
	s.mu.Lock()
	var all []*Pane
	for sid, list := range s.panes {
		all = append(all, list...)
		delete(s.panes, sid)
	}
	clear(s.activeBySes)
	s.mu.Unlock()
	for _, p := range all {
		select {
		case <-p.stopScan:
		default:
			close(p.stopScan)
		}
		if p.Term != nil {
			_ = p.Term.Close()
		}
	}
}

func (s *State) ActivePanes() []*Pane {
	sid := s.ActiveSession.Get()
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.panes[sid])
}

func (s *State) ActivePane() *Pane {
	sid := s.ActiveSession.Get()
	id := s.ActivePaneID.Get()
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.panes[sid] {
		if p.ID == id {
			return p
		}
	}
	if len(s.panes[sid]) > 0 {
		return s.panes[sid][0]
	}
	return nil
}

type PaneRef struct {
	ID    string
	Title string
}

func (s *State) PanesOf(sessionID string) []PaneRef {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]PaneRef, 0, len(s.panes[sessionID]))
	for _, p := range s.panes[sessionID] {
		out = append(out, PaneRef{ID: p.ID, Title: p.Title})
	}
	return out
}

func (s *State) RunningCount(sessionID string) int {
	_ = s.Rev.Get()
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, p := range s.panes[sessionID] {
		if p.Status == "running" {
			n++
		}
	}
	return n
}

func (s *State) CiteActive() {
	if s.Actions.OnCiteTerminal == nil {
		return
	}
	sid := s.ActiveSession.Peek()
	id := s.ActivePaneID.Peek()
	s.mu.Lock()
	var target *Pane
	for _, p := range s.panes[sid] {
		if p.ID == id {
			target = p
			break
		}
	}
	if target == nil && len(s.panes[sid]) > 0 {
		target = s.panes[sid][0]
	}
	var title, text string
	if target != nil {
		title = target.Title
		text = strings.TrimSpace(target.LastCopied)
		target.LastCopied = ""
		if text == "" && target.Term != nil {
			text = tailLines(target.Term.Text(), 30)
		}
	}
	s.mu.Unlock()
	if target == nil || strings.TrimSpace(text) == "" {
		return
	}
	s.Actions.OnCiteTerminal(target.SessionID, target.ID, title, text)
}
