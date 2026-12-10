package terminalpanel

import (
	"regexp"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func tailLines(raw string, maxLines int) string {
	if maxLines <= 0 {
		maxLines = 80
	}
	norm := strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(norm, "\n")
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.Join(lines, "\n")
}

func matchesPattern(text, pattern string) bool {
	if pattern == "" {
		return false
	}
	if re, err := regexp.Compile(pattern); err == nil {
		return re.MatchString(text)
	}
	return strings.Contains(text, pattern)
}

func (s *State) findPane(sessionID, termID string) *Pane {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.panes[sessionID] {
		if p.ID == termID {
			return p
		}
	}
	for _, list := range s.panes {
		for _, p := range list {
			if p.ID == termID {
				return p
			}
		}
	}
	return nil
}

func (s *State) HandleHostRequest(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	switch call.Op {
	case "terminal.list":
		s.mu.Lock()
		list := s.panes[call.SessionID]
		out := make([]gateway.TerminalSummary, 0, len(list))
		for _, p := range list {
			out = append(out, p.summaryLocked())
		}
		s.mu.Unlock()
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{
			Op:        call.Op,
			Terminals: out,
		})

	case "terminal.open":
		reveal := false
		if call.Reveal != nil {
			reveal = *call.Reveal
		}
		pane, err := s.OpenTab(call.SessionID, call.Cwd, call.Title, call.Command, true, reveal)
		if err != nil {
			return gateway.HostResultErr(req.ID, "internal_error", err.Error())
		}
		s.mu.Lock()
		sum := pane.summaryLocked()
		s.mu.Unlock()
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{
			Op:       call.Op,
			Terminal: &sum,
		})

	case "terminal.send":
		pane := s.findPane(call.SessionID, call.TerminalID)
		if pane == nil || pane.Term == nil {
			return gateway.HostResultErr(req.ID, "not_found", "Terminal not found: "+call.TerminalID)
		}
		payload := call.Data
		if call.Enter {
			payload += "\r"
		}
		pane.Term.Send([]byte(payload))
		s.mu.Lock()
		sum := pane.summaryLocked()
		s.mu.Unlock()
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{
			Op:       call.Op,
			Terminal: &sum,
		})

	case "terminal.read":
		pane := s.findPane(call.SessionID, call.TerminalID)
		if pane == nil || pane.Term == nil {
			return gateway.HostResultErr(req.ID, "not_found", "Terminal not found: "+call.TerminalID)
		}
		out := tailLines(pane.Term.Text(), call.Lines)
		s.mu.Lock()
		sum := pane.summaryLocked()
		s.mu.Unlock()
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{
			Op:       call.Op,
			Terminal: &sum,
			Output:   out,
		})

	case "terminal.wait":
		return s.handleWait(req)

	case "terminal.close":
		closed := s.CloseTab(call.SessionID, call.TerminalID)
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{
			Op:     call.Op,
			Closed: &closed,
		})

	default:
		return gateway.HostResultErr(req.ID, "unsupported", "Unsupported host operation: "+call.Op)
	}
}

func (s *State) handleWait(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	pane := s.findPane(call.SessionID, call.TerminalID)
	if pane == nil || pane.Term == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Terminal not found: "+call.TerminalID)
	}
	timeout := time.Duration(call.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(80 * time.Millisecond)
	defer tick.Stop()

	check := func() (matched, exited bool, text string) {
		text = tailLines(pane.Term.Text(), 120)
		select {
		case <-pane.Term.Done():
			exited = true
		default:
		}
		if call.Pattern != "" && matchesPattern(text, call.Pattern) {
			matched = true
		}
		return matched, exited, text
	}

	for {
		matched, exited, text := check()
		if matched || (call.ForExit && exited) || (call.Pattern == "" && exited) {
			s.mu.Lock()
			sum := pane.summaryLocked()
			s.mu.Unlock()
			return gateway.HostResultOK(req.ID, gateway.HostCallResult{
				Op:       call.Op,
				Terminal: &sum,
				Matched:  matched,
				Exited:   exited,
				Output:   text,
			})
		}
		select {
		case <-pane.Term.Done():
			continue
		case <-tick.C:
			continue
		case <-deadline.C:
			matched, exited, text := check()
			s.mu.Lock()
			sum := pane.summaryLocked()
			s.mu.Unlock()
			return gateway.HostResultOK(req.ID, gateway.HostCallResult{
				Op:       call.Op,
				Terminal: &sum,
				Matched:  matched,
				Exited:   exited,
				Output:   text,
			})
		}
	}
}
