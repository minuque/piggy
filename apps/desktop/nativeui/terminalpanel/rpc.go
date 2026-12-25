package terminalpanel

import (
	"fmt"
	"os"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const agentPaneMax = 8

func (s *State) findPane(sessionID, termID string) *Pane {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.panes[sessionID] {
		if p.ID == termID {
			return p
		}
	}
	return nil
}

func (s *State) HandleHostRequest(req gateway.HostRequest) gateway.HostResponse {
	switch req.Call.Op {
	case "terminal.list":
		return s.handleList(req)
	case "terminal.open":
		return s.handleOpen(req)
	case "terminal.send":
		return s.withPane(req, s.handleSend)
	case "terminal.read":
		return s.withPane(req, s.handleRead)
	case "terminal.capture":
		return s.withPane(req, s.handleCapture)
	case "terminal.close":
		return s.handleClose(req)
	default:
		return gateway.HostResultErr(req.ID, "unsupported", "Unsupported host operation: "+req.Call.Op)
	}
}

func (s *State) withPane(req gateway.HostRequest, handle func(gateway.HostRequest, *Pane) gateway.HostResponse) gateway.HostResponse {
	pane := s.findPane(req.Call.SessionID, req.Call.TerminalID)
	if pane == nil || pane.Term == nil {
		return gateway.HostResultErr(req.ID, "not_found", "Terminal not found: "+req.Call.TerminalID)
	}
	return handle(req, pane)
}

func (s *State) summary(pane *Pane) *gateway.TerminalSummary {
	s.mu.Lock()
	defer s.mu.Unlock()
	sum := pane.summaryLocked()
	return &sum
}

func (s *State) handleList(req gateway.HostRequest) gateway.HostResponse {
	s.mu.Lock()
	list := s.panes[req.Call.SessionID]
	out := make([]gateway.TerminalSummary, 0, len(list))
	for _, p := range list {
		out = append(out, p.summaryLocked())
	}
	s.mu.Unlock()
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{Op: req.Call.Op, Terminals: out})
}

func (s *State) handleOpen(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	spec, err := parseWait(call, waitQuiet, openTimeout, openGrace)
	if err != nil {
		return gateway.HostResultErr(req.ID, "invalid_request", err.Error())
	}
	if call.Cwd != "" {
		if info, err := os.Stat(call.Cwd); err != nil || !info.IsDir() {
			return gateway.HostResultErr(req.ID, "invalid_request", "Working directory does not exist: "+call.Cwd)
		}
	}
	pane, err := s.openAgentPane(call)
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", err.Error())
	}
	if pane == nil {
		return gateway.HostResultErr(req.ID, "invalid_request", fmt.Sprintf(
			"This session already has %d running terminals opened by the agent. Reuse one or close one first.", agentPaneMax))
	}
	return s.respond(req, pane, spec, observation{}, readCursor{})
}

func (s *State) openAgentPane(call gateway.HostCall) (*Pane, error) {
	s.openMu.Lock()
	defer s.openMu.Unlock()
	if s.agentRunning(call.SessionID) >= agentPaneMax {
		return nil, nil
	}
	return s.OpenTab(call.SessionID, call.Cwd, call.Title, call.Command, true, call.Reveal != nil && *call.Reveal)
}

func (s *State) agentRunning(sessionID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, p := range s.panes[sessionID] {
		if p.ByAgent && p.Status == "running" {
			n++
		}
	}
	return n
}

func (s *State) handleSend(req gateway.HostRequest, pane *Pane) gateway.HostResponse {
	call := req.Call
	spec, err := parseWait(call, waitQuiet, sendTimeout, sendGrace)
	if err != nil {
		return gateway.HostResultErr(req.ID, "invalid_request", err.Error())
	}
	input, err := encodeInput(call.Data, call.Keys, call.Enter)
	if err != nil {
		return gateway.HostResultErr(req.ID, "invalid_request", err.Error())
	}
	if input == "" {
		return gateway.HostResultErr(req.ID, "invalid_request", "Nothing to send: pass text, keys or enter")
	}
	base := s.observe(pane)
	if base.exited {
		return gateway.HostResultErr(req.ID, "invalid_request", "Terminal has already exited: "+pane.ID)
	}
	from := s.cursorOf(pane)
	if !base.alt {
		from = cursorAt(base.text)
	}
	pane.Term.Send([]byte(input))
	return s.respond(req, pane, spec, base, from)
}

func (s *State) handleRead(req gateway.HostRequest, pane *Pane) gateway.HostResponse {
	spec, err := parseWait(req.Call, waitNone, readTimeout, quietWindow)
	if err != nil {
		return gateway.HostResultErr(req.ID, "invalid_request", err.Error())
	}
	return s.respond(req, pane, spec, observation{}, s.cursorOf(pane))
}

func (s *State) handleCapture(req gateway.HostRequest, pane *Pane) gateway.HostResponse {
	scrollback := captureDefault
	if req.Call.Scrollback != nil {
		scrollback = min(max(*req.Call.Scrollback, 0), captureMax)
	}
	lines := pane.Term.Viewport().Rows + scrollback
	output, skipped := capOutput(tailLines(pane.Term.Text(), lines))
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:       req.Call.Op,
		Terminal: s.summary(pane),
		Output:   new(output),
		Skipped:  new(skipped),
	})
}

func (s *State) handleClose(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	res := gateway.HostCallResult{Op: call.Op}
	if pane := s.findPane(call.SessionID, call.TerminalID); pane != nil {
		res.Terminal = s.summary(pane)
	}
	closed := s.CloseTab(call.SessionID, call.TerminalID)
	res.Closed = &closed
	return gateway.HostResultOK(req.ID, res)
}

func (s *State) cursorOf(pane *Pane) readCursor {
	s.mu.Lock()
	defer s.mu.Unlock()
	return pane.cursor
}

func (s *State) observe(pane *Pane) observation {
	s.mu.Lock()
	o := observation{exited: pane.Status == "exited", closed: pane.closed}
	s.mu.Unlock()
	o.alt = pane.Term.Viewport().Alt
	o.text = normalizeOutput(pane.Term.Text())
	return o
}

func (s *State) respond(req gateway.HostRequest, pane *Pane, spec waitSpec, base observation, from readCursor) gateway.HostResponse {
	seen, waited := spec.run(base, from, func() observation { return s.observe(pane) })
	if seen.closed {
		return gateway.HostResultErr(req.ID, "not_found", "Terminal was closed: "+pane.ID)
	}
	if !seen.exited {
		s.refreshPorts(pane, extractCandidatePorts(seen.text))
	}
	output, skipped := capOutput(s.takeUnread(pane, seen))
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op:       req.Call.Op,
		Terminal: s.summary(pane),
		Output:   new(output),
		Skipped:  new(skipped),
		Waited:   waited,
	})
}

func (s *State) takeUnread(pane *Pane, seen observation) string {
	if seen.alt {
		return seen.text
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	unread := pane.cursor.since(seen.text)
	pane.cursor = cursorAt(seen.text)
	return unread
}
