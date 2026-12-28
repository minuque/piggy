package terminalpanel

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

const (
	portScanTick = 2 * time.Second
)

type Pane struct {
	ID          string
	SessionID   string
	Title       string
	ProgramPath string
	Cwd         string
	Command     string
	ByAgent     bool
	Term        *terminal.Terminal
	WantFocus   bool
	Status      string
	ExitCode    *int
	Ports       []int
	LastCopied  string
	cursor      readCursor
	autoTitle   string
	program     string
	numbered    string
	renamed     bool
	closed      bool
	stopScan    chan struct{}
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
	OnCiteTerminal func(sessionID, termID, title, text string, dest kit.CiteDest)
	Side           kit.SideCite
	Drags          *kit.CiteDrags
}

type State struct {
	Open          *ui.Signal[bool]
	ActiveSession *ui.Signal[string]
	ActivePaneID  *ui.Signal[string]
	Rev           *ui.Signal[uint64]
	Synced        *ui.Signal[uint64]
	Actions       Actions

	renamingID  *ui.Signal[string]
	renameDraft *ui.Signal[string]
	openMu      sync.Mutex
	mu          sync.Mutex
	panes       map[string][]*Pane
	activeBySes map[string]string
	retained    retainedStore
	defaultCwd  string
	runID       string
	light       *terminal.Theme
	dark        *terminal.Theme
	seq         atomic.Int64
}

func NewState() *State {
	st := &State{
		Open:          ui.NewSignal(false),
		ActiveSession: ui.NewSignal(""),
		ActivePaneID:  ui.NewSignal(""),
		Rev:           ui.NewSignal(uint64(0)),
		Synced:        ui.NewSignal(uint64(0)),
		renamingID:    ui.NewSignal(""),
		renameDraft:   ui.NewSignal(""),
		panes:         make(map[string][]*Pane),
		activeBySes:   make(map[string]string),
		runID:         strconv.FormatInt(time.Now().Unix(), 36),
	}
	return st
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
	s.Synced.Update(func(v uint64) uint64 { return v + 1 })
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
	return strings.Join(fields[:min(2, len(fields))], " ")
}

func (s *State) OpenTab(sessionID, cwd, title, command string, byAgent, reveal bool) (*Pane, error) {
	idNum := s.seq.Add(1)
	id := fmt.Sprintf("term-%s-%d", s.runID, idNum)
	s.mu.Lock()
	if strings.TrimSpace(cwd) == "" {
		cwd = s.defaultCwd
	}
	s.mu.Unlock()
	if strings.TrimSpace(title) == "" {
		title = defaultTabTitle(command, idNum)
	}
	light, dark := s.themes()
	pane := &Pane{
		ID:        id,
		SessionID: sessionID,
		Title:     title,
		autoTitle: title,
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
		OnTitle:          func(next string) { s.setProgramTitle(pane, next) },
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
		ContextMenu: func(m *ui.Menu) {
			if s.Actions.OnCiteTerminal == nil {
				return
			}
			m.Separator()
			kit.MenuItem(m, locales.TerminalCite(), "", func() { s.citePane(pane, kit.CiteDest{}) })
		},
		OnExit: func(code int) {
			s.handlePaneExit(pane, code)
		},
	}
	if err := letChildrenInterrupt(); err != nil {
		return nil, err
	}
	term, err := terminal.New(opts)
	if err != nil {
		return nil, err
	}
	pane.Term = term

	s.mu.Lock()
	s.panes[sessionID] = append(s.panes[sessionID], pane)
	if reveal || s.activeBySes[sessionID] == "" {
		s.activeBySes[sessionID] = id
	}
	activeID := s.activeBySes[sessionID]
	s.mu.Unlock()

	go s.watchPorts(pane)

	s.runUI(func() {
		if s.ActiveSession.Peek() == sessionID || s.ActiveSession.Peek() == "" {
			s.ActiveSession.Set(sessionID)
			s.ActivePaneID.Set(activeID)
			if reveal {
				s.Open.Set(true)
			}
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
	raw := ""
	s.mu.Lock()
	if pane.closed && pane.Status == "stopped" {
		s.closeScanLocked(pane)
		s.mu.Unlock()
		return
	}
	term := pane.Term
	s.mu.Unlock()
	if term != nil {
		raw = term.Text()
		tail = tailLines(raw, 40)
	}
	s.mu.Lock()
	if pane.closed && pane.Status == "stopped" {
		s.closeScanLocked(pane)
		s.mu.Unlock()
		return
	}
	closed := pane.closed
	c := code
	pane.Status = "exited"
	pane.ExitCode = &c
	pane.Ports = nil
	s.saveRetainedLocked(pane, raw, closed)
	s.closeScanLocked(pane)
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
	if !closed && s.Actions.OnHostEvent != nil {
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
			s.refreshPorts(pane, extractCandidatePorts(pane.Term.Text()))
		}
	}
}

func (s *State) refreshPorts(pane *Pane, candidates []int) {
	live := probeListeningPorts(candidates)
	s.mu.Lock()
	if pane.Status != "running" || slices.Equal(pane.Ports, live) {
		s.mu.Unlock()
		return
	}
	pane.Ports = live
	ev := gateway.HostEvent{
		Type:       "terminal_ports",
		SessionID:  pane.SessionID,
		TerminalID: pane.ID,
		Ports:      slices.Clone(live),
	}
	s.mu.Unlock()
	s.bump()
	if s.Actions.OnHostEvent != nil {
		s.Actions.OnHostEvent(ev)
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

func (s *State) MoveTab(sessionID string, from, to int) {
	s.mu.Lock()
	s.panes[sessionID] = ui.MoveItems(s.panes[sessionID], []int{from}, to)
	s.mu.Unlock()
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
	beginPaneCloseLocked(target)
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
	s.mu.Unlock()

	s.retainAndClosePane(target)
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
		for _, p := range list {
			beginPaneCloseLocked(p)
		}
		all = append(all, list...)
		delete(s.panes, sid)
	}
	clear(s.activeBySes)
	s.mu.Unlock()
	for _, p := range all {
		s.retainAndClosePane(p)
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

func (s *State) HasPane(sessionID, id string) bool {
	_ = s.Rev.Get()
	return s.findPane(sessionID, id) != nil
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

func (s *State) CiteActive(dest kit.CiteDest) {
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
	s.mu.Unlock()
	s.citePane(target, dest)
}

func (s *State) citePane(target *Pane, dest kit.CiteDest) {
	if s.Actions.OnCiteTerminal == nil || target == nil {
		return
	}
	s.mu.Lock()
	title := target.Title
	text := strings.TrimSpace(target.LastCopied)
	target.LastCopied = ""
	if text == "" && target.Term != nil {
		text = tailLines(target.Term.Text(), 30)
	}
	s.mu.Unlock()
	if strings.TrimSpace(text) == "" {
		return
	}
	s.Actions.OnCiteTerminal(target.SessionID, target.ID, title, text, dest)
}
